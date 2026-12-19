package validate

import (
	"testing"
	"time"
)

func TestValidateReadings_AllRules(t *testing.T) {
	machines := map[string]MachineInfo{
		"M1": {ID: 1, Code: "M1", RatedKW: 30.0},
	}
	t0 := time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)

	rows := []RawReading{
		// Normal reading
		{TS: t0, MachineCode: "M1", Resource: "electricity", Value: 5.0, Unit: "kWh"},
		// Duplicate reading (keep latest = 6.0)
		{TS: t0, MachineCode: "M1", Resource: "electricity", Value: 6.0, Unit: "kWh"},
		// Gap at t0+15m -> t0+30m is present
		// Unit mismatch (7000 Wh -> 7.0 kWh)
		{TS: t0.Add(30 * time.Minute), MachineCode: "M1", Resource: "electricity", Value: 7000, Unit: "Wh"},
		// Negative value (rejected)
		{TS: t0.Add(45 * time.Minute), MachineCode: "M1", Resource: "electricity", Value: -2.5, Unit: "kWh"},
		// Unknown machine (rejected)
		{TS: t0, MachineCode: "M99", Resource: "electricity", Value: 1.0, Unit: "kWh"},
		// Above rated power: 1.5 * 30 * 0.25 = 11.25 kWh -> 15.0 kWh flagged suspicious
		{TS: t0.Add(60 * time.Minute), MachineCode: "M1", Resource: "electricity", Value: 15.0, Unit: "kWh"},
	}

	clean, flags, rejected := ValidateReadings(1, rows, machines)
	if rejected != 2 {
		t.Fatalf("expected 2 rejected rows, got %d", rejected)
	}

	// Check flag kinds present
	kinds := map[string]int{}
	for _, f := range flags {
		kinds[f.Kind]++
	}
	for _, want := range []string{"duplicate_reading", "unit_mismatch", "negative_value", "unknown_machine", "above_rated_power", "missing_interval"} {
		if kinds[want] == 0 {
			t.Errorf("expected flag kind %q to be recorded, flags=%v", want, kinds)
		}
	}

	// Check interpolated value at t0+15m is (6.0 + 7.0)/2 = 6.5
	foundInterp := false
	for _, c := range clean {
		if c.TS.Equal(t0.Add(15 * time.Minute)) {
			foundInterp = true
			if c.Quality != "estimated" || c.Value != 6.5 {
				t.Errorf("expected estimated 6.5 at +15m, got quality=%s val=%.4f", c.Quality, c.Value)
			}
		}
	}
	if !foundInterp {
		t.Errorf("expected interpolated reading at +15m")
	}
}

func TestValidateReadings_CumulativeReset(t *testing.T) {
	machines := map[string]MachineInfo{
		"M1": {ID: 1, Code: "M1", RatedKW: 30.0},
	}
	t0 := time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)
	rows := []RawReading{
		{TS: t0, MachineCode: "M1", Resource: "electricity", Value: 100, Unit: "kWh", IsCumulative: true},
		{TS: t0.Add(15 * time.Minute), MachineCode: "M1", Resource: "electricity", Value: 105, Unit: "kWh", IsCumulative: true},
		{TS: t0.Add(30 * time.Minute), MachineCode: "M1", Resource: "electricity", Value: 2, Unit: "kWh", IsCumulative: true}, // reset
		{TS: t0.Add(45 * time.Minute), MachineCode: "M1", Resource: "electricity", Value: 8, Unit: "kWh", IsCumulative: true},
	}
	clean, flags, _ := ValidateReadings(1, rows, machines)
	hasReset := false
	for _, f := range flags {
		if f.Kind == "counter_reset" {
			hasReset = true
		}
	}
	if !hasReset {
		t.Fatalf("expected counter_reset flag")
	}
	if len(clean) == 0 {
		t.Fatalf("expected clean readings")
	}
}

func TestValidateBatches_AllRules(t *testing.T) {
	machines := map[string]MachineInfo{"M1": {ID: 1, Code: "M1", RatedKW: 30}}
	products := map[string]int{"WIDGET-A": 1}
	t0 := time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)

	rows := []RawBatchUsage{
		{BatchCode: "B1", ProductCode: "WIDGET-A", MachineCode: "M1", Start: t0, End: t0.Add(2 * time.Hour), Quantity: 100, Weight: 1},
		{BatchCode: "B2", ProductCode: "WIDGET-A", MachineCode: "M1", Start: t0.Add(time.Hour), End: t0.Add(3 * time.Hour), Quantity: 100, Weight: 1}, // overlaps B1
		{BatchCode: "B3", ProductCode: "BAD-PROD", MachineCode: "M1", Start: t0, End: t0.Add(time.Hour), Quantity: 50},
		{BatchCode: "B4", ProductCode: "WIDGET-A", MachineCode: "M1", Start: t0.Add(time.Hour), End: t0, Quantity: 50}, // end before start
	}

	clean, flags, rejected := ValidateBatches(1, rows, products, machines)
	if len(clean) != 2 || rejected != 2 {
		t.Fatalf("expected 2 clean and 2 rejected, got clean=%d rejected=%d", len(clean), rejected)
	}
	kinds := map[string]int{}
	for _, f := range flags {
		kinds[f.Kind]++
	}
	if kinds["unknown_product"] == 0 || kinds["invalid_batch_window"] == 0 || kinds["batch_overlap_info"] == 0 {
		t.Fatalf("missing expected batch flags: %v", kinds)
	}
}
