package report

import (
	"encoding/csv"
	"fmt"
	"io"
)

type BatchReportRow struct {
	BatchCode     string
	ProductCode   string
	Quantity      float64
	StartTS       string
	EndTS         string
	EnergyKWh     float64
	WaterL        float64
	GasM3         float64
	CO2eKG        float64
	EnergyPerUnit float64
	WaterPerUnit  float64
	CO2ePerUnit   float64
	MeasuredShare float64
	RunID         int
	RunHash       string
}

// WriteBatchesCSV writes one or more batch footprints as CSV.
func WriteBatchesCSV(w io.Writer, rows []BatchReportRow) error {
	cw := csv.NewWriter(w)
	if err := cw.Write([]string{
		"batch_code", "product_code", "quantity", "start_ts", "end_ts",
		"energy_kwh", "water_l", "gas_m3", "co2e_kg",
		"energy_per_unit", "water_per_unit", "co2e_per_unit",
		"measured_share", "run_id", "run_hash",
	}); err != nil {
		return err
	}
	for _, r := range rows {
		if err := cw.Write([]string{
			r.BatchCode,
			r.ProductCode,
			fmt.Sprintf("%.2f", r.Quantity),
			r.StartTS,
			r.EndTS,
			fmt.Sprintf("%.4f", r.EnergyKWh),
			fmt.Sprintf("%.4f", r.WaterL),
			fmt.Sprintf("%.4f", r.GasM3),
			fmt.Sprintf("%.4f", r.CO2eKG),
			fmt.Sprintf("%.4f", r.EnergyPerUnit),
			fmt.Sprintf("%.4f", r.WaterPerUnit),
			fmt.Sprintf("%.4f", r.CO2ePerUnit),
			fmt.Sprintf("%.4f", r.MeasuredShare),
			fmt.Sprintf("%d", r.RunID),
			r.RunHash,
		}); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}
