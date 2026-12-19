package footprint

import (
	"time"

	"ecoledger/backend/internal/allocation"
)

type BatchMeta struct {
	ID       int
	Quantity float64
}

type EmissionFactor struct {
	ID        int        `json:"id"`
	Resource  string     `json:"resource"`
	Scope     int        `json:"scope"`
	Region    string     `json:"region"`
	Value     float64    `json:"value"`
	Unit      string     `json:"unit"`
	Source    string     `json:"source"`
	Version   string     `json:"version"`
	ValidFrom *time.Time `json:"valid_from"`
	ValidTo   *time.Time `json:"valid_to"`
}

type BatchFootprint struct {
	BatchID          int
	EnergyKWh        float64
	WaterL           float64
	GasM3            float64
	CO2eKG           float64
	EnergyPerUnit    float64
	WaterPerUnit     float64
	CO2ePerUnit      float64
	MeasuredShare    float64
	EmissionFactorID *int
}

// Compute aggregates allocation slices per batch and calculates energy, water, gas,
// CO2e (with hourly grid intensity multipliers), per-unit intensities, and measured share.
func Compute(
	batches []BatchMeta,
	slices []allocation.Slice,
	factors []EmissionFactor,
	region string,
	hourlyMultipliers map[int]float64,
) []BatchFootprint {
	qtyMap := map[int]float64{}
	for _, b := range batches {
		qtyMap[b.ID] = b.Quantity
	}

	type acc struct {
		energyKWh   float64
		measuredKWh float64
		waterL      float64
		gasM3       float64
		co2eElec    float64
		co2eGas     float64
		elecEFID    *int
	}
	byBatch := map[int]*acc{}
	for _, b := range batches {
		byBatch[b.ID] = &acc{}
	}

	for _, s := range slices {
		if s.Category != "batch" || s.BatchID == nil {
			continue
		}
		a, ok := byBatch[*s.BatchID]
		if !ok {
			continue
		}
		switch s.Resource {
		case "electricity":
			a.energyKWh += s.Amount
			if s.Level == "measured" {
				a.measuredKWh += s.Amount
			}
			ef := lookupFactor(factors, "electricity", region, s.SliceEnd)
			efVal := 0.70
			if ef != nil {
				efVal = ef.Value
				if a.elecEFID == nil {
					id := ef.ID
					a.elecEFID = &id
				}
			}
			mult := 1.0
			if m, ok := hourlyMultipliers[s.SliceEnd.UTC().Hour()]; ok {
				mult = m
			}
			a.co2eElec += s.Amount * efVal * mult
		case "water":
			a.waterL += s.Amount
		case "gas":
			a.gasM3 += s.Amount
			ef := lookupFactor(factors, "gas", region, s.SliceEnd)
			efVal := 2.0
			if ef != nil {
				efVal = ef.Value
			}
			a.co2eGas += s.Amount * efVal
		}
	}

	out := make([]BatchFootprint, 0, len(batches))
	for _, b := range batches {
		a := byBatch[b.ID]
		co2e := a.co2eElec + a.co2eGas
		qty := b.Quantity
		if qty <= 0 {
			qty = 1
		}
		measuredShare := 0.0
		if a.energyKWh > 0 {
			measuredShare = a.measuredKWh / a.energyKWh
		}
		out = append(out, BatchFootprint{
			BatchID:          b.ID,
			EnergyKWh:        a.energyKWh,
			WaterL:           a.waterL,
			GasM3:            a.gasM3,
			CO2eKG:           co2e,
			EnergyPerUnit:    a.energyKWh / qty,
			WaterPerUnit:     a.waterL / qty,
			CO2ePerUnit:      co2e / qty,
			MeasuredShare:    measuredShare,
			EmissionFactorID: a.elecEFID,
		})
	}
	return out
}

func lookupFactor(factors []EmissionFactor, resource, region string, at time.Time) *EmissionFactor {
	for i := range factors {
		f := &factors[i]
		if f.Resource != resource {
			continue
		}
		if region != "" && f.Region != region {
			continue
		}
		if f.ValidFrom != nil && at.Before(*f.ValidFrom) {
			continue
		}
		if f.ValidTo != nil && at.After(f.ValidTo.Add(24*time.Hour)) {
			continue
		}
		return f
	}
	for i := range factors {
		if factors[i].Resource == resource {
			return &factors[i]
		}
	}
	return nil
}
