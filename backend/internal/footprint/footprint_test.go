package footprint

import (
	"math"
	"testing"
	"time"

	"ecoledger/backend/internal/allocation"
)

func TestCompute_FixedInputWithHourlyMultiplier(t *testing.T) {
	bID := 1
	mID := 1
	// Slice ending at 12:00 UTC (midday solar dip multiplier = 0.80)
	tStart := time.Date(2026, 12, 1, 11, 45, 0, 0, time.UTC)
	tEnd := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

	batches := []BatchMeta{{ID: bID, Quantity: 100}}
	slices := []allocation.Slice{
		{BatchID: &bID, MachineID: &mID, Resource: "electricity", SliceStart: tStart, SliceEnd: tEnd, Amount: 10.0, Category: "batch", Level: "measured"},
		{BatchID: &bID, MachineID: &mID, Resource: "gas", SliceStart: tStart, SliceEnd: tEnd, Amount: 2.0, Category: "batch", Level: "allocated"},
		{BatchID: &bID, MachineID: &mID, Resource: "water", SliceStart: tStart, SliceEnd: tEnd, Amount: 50.0, Category: "batch", Level: "allocated"},
	}
	factors := []EmissionFactor{
		{ID: 1, Resource: "electricity", Region: "IN-SOUTH", Value: 0.70},
		{ID: 2, Resource: "gas", Region: "IN-SOUTH", Value: 2.00},
	}
	mults := map[int]float64{12: 0.80}

	res := Compute(batches, slices, factors, "IN-SOUTH", mults)
	if len(res) != 1 {
		t.Fatalf("expected 1 footprint, got %d", len(res))
	}
	// Expected CO2e = 10.0 * 0.70 * 0.80 + 2.0 * 2.00 = 5.60 + 4.00 = 9.60 kgCO2e
	if math.Abs(res[0].CO2eKG-9.60) > 1e-6 {
		t.Fatalf("expected 9.60 kgCO2e, got %.6f", res[0].CO2eKG)
	}
	if math.Abs(res[0].MeasuredShare-1.0) > 1e-6 {
		t.Fatalf("expected measured_share 1.0, got %.4f", res[0].MeasuredShare)
	}
}
