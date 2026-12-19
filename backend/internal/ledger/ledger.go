package ledger

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"time"

	"ecoledger/backend/internal/footprint"
)

// ComputeRunHash produces a deterministic SHA-256 hash chained from prevHash
// over the run parameters, conservation status, and sorted batch footprints.
func ComputeRunHash(
	prevHash string,
	methodVersion string,
	rangeStart, rangeEnd time.Time,
	conservationPassed bool,
	footprints []footprint.BatchFootprint,
) string {
	sorted := make([]footprint.BatchFootprint, len(footprints))
	copy(sorted, footprints)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].BatchID < sorted[j].BatchID
	})

	h := sha256.New()
	_, _ = fmt.Fprintf(h, "prev=%s|ver=%s|start=%s|end=%s|conserved=%t|",
		prevHash, methodVersion, rangeStart.UTC().Format(time.RFC3339), rangeEnd.UTC().Format(time.RFC3339), conservationPassed)
	for _, f := range sorted {
		_, _ = fmt.Fprintf(h, "%d:%.4f:%.4f:%.4f:%.4f;", f.BatchID, f.EnergyKWh, f.WaterL, f.GasM3, f.CO2eKG)
	}
	return hex.EncodeToString(h.Sum(nil))
}
