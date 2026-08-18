package risk

import "github.com/hejinhui2018/pc02-shipmentops-01/internal/domain"

type Policy struct {
	ExpressThreshold int
	WeightThreshold  int
}

func DefaultPolicy() Policy { return Policy{ExpressThreshold: 40, WeightThreshold: 30000} }

func (p Policy) Evaluate(shipment domain.Shipment) (int, []string) {
	score := 0
	reasons := make([]string, 0, 4)
	if shipment.ServiceLevel == "express" {
		score += p.ExpressThreshold
		reasons = append(reasons, "express service window")
	}
	weight := 0
	for _, pkg := range shipment.Packages {
		weight += pkg.WeightGrams
	}
	if weight >= p.WeightThreshold {
		score += 25
		reasons = append(reasons, "heavy consolidated shipment")
	}
	if shipment.Status == domain.StatusException {
		score += 30
		reasons = append(reasons, "active exception")
	}
	missing := 0
	for _, pkg := range shipment.Packages {
		if pkg.Status == domain.PackageMissing {
			missing++
		}
	}
	if missing > 0 {
		score += 20
		reasons = append(reasons, "missing package")
	}
	if score > 100 {
		score = 100
	}
	return score, reasons
}
