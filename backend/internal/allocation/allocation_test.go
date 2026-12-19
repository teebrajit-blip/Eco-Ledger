package allocation

import (
	"math"
	"math/rand/v2"
	"testing"
	"time"
)

func TestAllocation_HandCheckedEqualLoad(t *testing.T) {
	// 1,000 kWh across 10 hours (5h + 3h + 2h) on an unmetered machine or factory meter -> 500 / 300 / 200 kWh
	t0 := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	tEnd := t0.Add(10 * time.Hour)

	machines := map[int]Machine{
		1: {ID: 1, Code: "M1", RatedKW: 20.0, HasEnergyMeter: false},
	}
	usages := []Usage{
		{BatchID: 1, MachineID: 1, Start: t0, End: t0.Add(5 * time.Hour), Weight: 1},
		{BatchID: 2, MachineID: 1, Start: t0.Add(5 * time.Hour), End: t0.Add(8 * time.Hour), Weight: 1},
		{BatchID: 3, MachineID: 1, Start: t0.Add(8 * time.Hour), End: t0.Add(10 * time.Hour), Weight: 1},
	}
	readings := map[ReadingKey]float64{}
	// 40 slices * 25 kWh = 1000 kWh
	for ts := t0.Add(15 * time.Minute); !ts.After(tEnd); ts = ts.Add(15 * time.Minute) {
		readings[ReadingKey{MachineID: 0, Resource: "electricity", TS: ts}] = 25.0
	}

	out := Run(t0, tEnd, machines, usages, readings, 0.7)
	if !out.Conservation.Passed {
		t.Fatalf("conservation failed: maxDiff=%g", out.Conservation.MaxDiff)
	}

	totals := map[int]float64{}
	for _, s := range out.Slices {
		if s.BatchID != nil && s.Resource == "electricity" {
			totals[*s.BatchID] += s.Amount
		}
	}
	if math.Abs(totals[1]-500) > 1e-6 || math.Abs(totals[2]-300) > 1e-6 || math.Abs(totals[3]-200) > 1e-6 {
		t.Fatalf("expected 500/300/200, got %.4f/%.4f/%.4f", totals[1], totals[2], totals[3])
	}
}

func TestAllocation_PropertyConservation(t *testing.T) {
	rng := rand.New(rand.NewPCG(12345, 67890))
	t0 := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	tEnd := t0.Add(24 * time.Hour)

	machines := map[int]Machine{
		1: {ID: 1, Code: "M1", RatedKW: 30, HasEnergyMeter: true},
		2: {ID: 2, Code: "M2", RatedKW: 45, HasEnergyMeter: true},
		3: {ID: 3, Code: "M3", RatedKW: 12, HasEnergyMeter: false},
	}

	var usages []Usage
	for b := 1; b <= 20; b++ {
		mID := 1 + rng.IntN(3)
		startOff := time.Duration(rng.IntN(80)*15) * time.Minute
		dur := time.Duration((2+rng.IntN(8))*15) * time.Minute
		usages = append(usages, Usage{
			BatchID:   b,
			MachineID: mID,
			Start:     t0.Add(startOff),
			End:       t0.Add(startOff + dur),
			Weight:    0.5 + rng.Float64(),
		})
	}

	readings := map[ReadingKey]float64{}
	for ts := t0.Add(15 * time.Minute); !ts.After(tEnd); ts = ts.Add(15 * time.Minute) {
		m1 := 1.0 + rng.Float64()*8.0
		m2 := 1.0 + rng.Float64()*12.0
		fac := m1 + m2 + 2.0 + rng.Float64()*4.0
		readings[ReadingKey{MachineID: 1, Resource: "electricity", TS: ts}] = m1
		readings[ReadingKey{MachineID: 2, Resource: "electricity", TS: ts}] = m2
		readings[ReadingKey{MachineID: 0, Resource: "electricity", TS: ts}] = fac
		readings[ReadingKey{MachineID: 0, Resource: "water", TS: ts}] = 50 + rng.Float64()*50
		readings[ReadingKey{MachineID: 0, Resource: "gas", TS: ts}] = 0.5 + rng.Float64()*1.5
	}

	out := Run(t0, tEnd, machines, usages, readings, 0.7)
	if !out.Conservation.Passed {
		t.Fatalf("conservation property test failed: maxDiff=%g", out.Conservation.MaxDiff)
	}
	if out.Conservation.SlicesChecked == 0 {
		t.Fatalf("expected slices checked > 0")
	}
}
