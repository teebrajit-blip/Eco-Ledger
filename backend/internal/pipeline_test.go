package internal_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"ecoledger/backend/internal/allocation"
	"ecoledger/backend/internal/analytics"
	"ecoledger/backend/internal/footprint"
	"ecoledger/backend/internal/ingest"
	"ecoledger/backend/internal/ledger"
	"ecoledger/backend/internal/scheduler"
	"ecoledger/backend/internal/validate"
)

type labelsDoc struct {
	InjectedAnomalies []struct {
		BatchCode string `json:"batch_code"`
		Kind      string `json:"kind"`
	} `json:"injected_anomalies"`
}

func TestGoldenPipelineAndDetectionAccuracy(t *testing.T) {
	sampleDir := filepath.Join("..", "..", "data", "sample")
	bf, err := os.Open(filepath.Join(sampleDir, "batches.csv"))
	if err != nil {
		t.Skipf("sample batches.csv not found: %v", err)
	}
	defer bf.Close()
	rawBatches, err := ingest.ParseBatchesCSV(bf)
	if err != nil {
		t.Fatalf("parse batches: %v", err)
	}

	rf, err := os.Open(filepath.Join(sampleDir, "readings.csv"))
	if err != nil {
		t.Fatalf("open readings.csv: %v", err)
	}
	defer rf.Close()
	rawReadings, err := ingest.ParseReadingsCSV(rf)
	if err != nil {
		t.Fatalf("parse readings: %v", err)
	}

	lbBytes, err := os.ReadFile(filepath.Join(sampleDir, "labels.json"))
	if err != nil {
		t.Fatalf("read labels.json: %v", err)
	}
	var labels labelsDoc
	if err := json.Unmarshal(lbBytes, &labels); err != nil {
		t.Fatalf("unmarshal labels.json: %v", err)
	}

	valMachines := map[string]validate.MachineInfo{
		"M1": {ID: 1, Code: "M1", RatedKW: 30},
		"M2": {ID: 2, Code: "M2", RatedKW: 45},
		"M3": {ID: 3, Code: "M3", RatedKW: 12},
	}
	products := map[string]int{"WIDGET-A": 1, "WIDGET-B": 2, "GASKET-C": 3, "HOUSING-D": 4}

	cleanBatches, bFlags, bRej := validate.ValidateBatches(1, rawBatches, products, valMachines)
	cleanReadings, rFlags, rRej := validate.ValidateReadings(1, rawReadings, valMachines)
	if bRej != 0 {
		t.Fatalf("unexpected batch rejections: %d", bRej)
	}
	if rRej == 0 || len(rFlags) == 0 {
		t.Fatalf("expected injected quality flags/rejections in sample readings")
	}
	t.Logf("Validation: %d batches (%d flags), %d readings (%d flags, %d rejected)",
		len(cleanBatches), len(bFlags), len(cleanReadings), len(rFlags), rRej)

	// Build allocation inputs
	allocMachines := map[int]allocation.Machine{
		1: {ID: 1, Code: "M1", RatedKW: 30, HasEnergyMeter: true},
		2: {ID: 2, Code: "M2", RatedKW: 45, HasEnergyMeter: true},
		3: {ID: 3, Code: "M3", RatedKW: 12, HasEnergyMeter: false},
	}
	batchIDMap := map[string]int{}
	var metas []footprint.BatchMeta
	var usages []allocation.Usage
	batchCodeByID := map[int]string{}
	type bInfo struct {
		code, prod string
		qty        float64
		start, end time.Time
		flex       bool
		ws, we     *time.Time
		machID     int
	}
	bInfos := map[int]bInfo{}
	for _, b := range cleanBatches {
		id, ok := batchIDMap[b.BatchCode]
		if !ok {
			id = len(batchIDMap) + 1
			batchIDMap[b.BatchCode] = id
			batchCodeByID[id] = b.BatchCode
			metas = append(metas, footprint.BatchMeta{ID: id, Quantity: b.Quantity})
			bInfos[id] = bInfo{
				code: b.BatchCode, prod: b.ProductCode, qty: b.Quantity,
				start: b.Start, end: b.End, flex: b.Flexible, ws: b.WindowStart, we: b.WindowEnd, machID: b.MachineID,
			}
		}
		usages = append(usages, allocation.Usage{
			BatchID: id, MachineID: b.MachineID, Start: b.Start, End: b.End, Weight: b.Weight,
		})
	}

	readingsMap := map[allocation.ReadingKey]float64{}
	for _, r := range cleanReadings {
		mID := 0
		if r.MachineID != nil {
			mID = *r.MachineID
		}
		readingsMap[allocation.ReadingKey{MachineID: mID, Resource: r.Resource, TS: r.TS}] = r.Value
	}

	rStart := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	rEnd := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	allocOut := allocation.Run(rStart, rEnd, allocMachines, usages, readingsMap, 0.7)
	if !allocOut.Conservation.Passed {
		t.Fatalf("conservation failed on sample data: maxDiff=%g", allocOut.Conservation.MaxDiff)
	}
	t.Logf("Conservation passed across %d slice-resource checks (maxDiff=%.2e)",
		allocOut.Conservation.SlicesChecked, allocOut.Conservation.MaxDiff)

	factors := []footprint.EmissionFactor{
		{ID: 1, Resource: "electricity", Region: "IN-SOUTH", Value: 0.70},
		{ID: 2, Resource: "gas", Region: "IN-SOUTH", Value: 2.00},
	}
	mults := map[int]float64{
		0: 1.05, 1: 1.05, 2: 1.05, 3: 1.05, 4: 1.05, 5: 1.05,
		6: 1.10, 7: 1.10, 8: 1.10, 9: 1.10,
		10: 0.80, 11: 0.80, 12: 0.80, 13: 0.80, 14: 0.80,
		15: 0.85, 16: 0.85, 17: 0.85,
		18: 1.20, 19: 1.20, 20: 1.20, 21: 1.20,
		22: 1.05, 23: 1.05,
	}

	fps := footprint.Compute(metas, allocOut.Slices, factors, "IN-SOUTH", mults)
	if len(fps) != len(metas) {
		t.Fatalf("expected %d footprints, got %d", len(metas), len(fps))
	}

	fpMap := map[int]footprint.BatchFootprint{}
	for _, f := range fps {
		fpMap[f.BatchID] = f
	}

	var samples []analytics.BatchSample
	for id, bi := range bInfos {
		f := fpMap[id]
		dur := bi.end.Sub(bi.start).Hours()
		samples = append(samples, analytics.BatchSample{
			BatchID: id, BatchCode: bi.code, ProductCode: bi.prod,
			Quantity: bi.qty, RuntimeHours: dur,
			EnergyKWh: f.EnergyKWh, WaterL: f.WaterL,
			AvgPowerKW: f.EnergyKWh / dur, StartHourMult: mults[bi.start.UTC().Hour()],
		})
	}
	ana := analytics.Analyze(samples)

	injected := map[string]bool{}
	for _, l := range labels.InjectedAnomalies {
		injected[l.BatchCode] = true
	}
	detected := map[string]bool{}
	for _, a := range ana.Anomalies {
		detected[batchCodeByID[a.BatchID]] = true
	}
	var tp, fpCnt, fn int
	for code := range detected {
		if injected[code] {
			tp++
		} else {
			fpCnt++
		}
	}
	for code := range injected {
		if !detected[code] {
			fn++
		}
	}
	precision := 0.0
	if tp+fpCnt > 0 {
		precision = float64(tp) / float64(tp+fpCnt)
	}
	recall := 0.0
	if tp+fn > 0 {
		recall = float64(tp) / float64(tp+fn)
	}
	t.Logf("Anomaly Detection Accuracy: TP=%d FP=%d FN=%d Precision=%.2f Recall=%.2f",
		tp, fpCnt, fn, precision, recall)
	if recall < 0.5 {
		t.Fatalf("recall too low: %.2f (detected=%v injected=%v)", recall, detected, injected)
	}

	// Scheduler & hash chain check
	var flex []scheduler.FlexibleBatch
	var bookings []scheduler.Booking
	for id, bi := range bInfos {
		bookings = append(bookings, scheduler.Booking{BatchID: id, MachineID: bi.machID, Start: bi.start, End: bi.end})
		if bi.flex && bi.ws != nil && bi.we != nil {
			f := fpMap[id]
			flex = append(flex, scheduler.FlexibleBatch{
				BatchID: id, BatchCode: bi.code, MachineID: bi.machID,
				CurrentStart: bi.start, CurrentEnd: bi.end, WindowStart: *bi.ws, WindowEnd: *bi.we,
				EnergyKWh: f.EnergyKWh, CurrentCO2e: f.CO2eKG,
			})
		}
	}
	recs := scheduler.Recommend(flex, bookings, 0.70, mults)
	t.Logf("Generated %d low-carbon shift recommendations", len(recs))

	h1 := ledger.ComputeRunHash("GENESIS", "v1.0.0", rStart, rEnd, true, fps)
	h2 := ledger.ComputeRunHash("GENESIS", "v1.0.0", rStart, rEnd, true, fps)
	if h1 != h2 {
		t.Fatalf("hash chain is not deterministic")
	}
}
