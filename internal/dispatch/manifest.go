package dispatch

import (
	"time"

	"github.com/hejinhui2018/pc02-shipmentops-01/internal/domain"
	"github.com/hejinhui2018/pc02-shipmentops-01/internal/id"
)

func BuildManifest(shipment domain.Shipment, request domain.DispatchRequest, plan Plan, now time.Time) domain.Manifest {
	operator := request.Operator
	if operator == "" {
		operator = "system"
	}
	return domain.Manifest{
		ID:            id.New("manifest"),
		ShipmentID:    shipment.ID,
		RouteID:       request.RouteID,
		Hub:           shipment.Hub,
		PackageIDs:    append([]string(nil), plan.PackageIDs...),
		TotalWeightGr: plan.TotalWeightGr,
		CreatedBy:     operator,
		CreatedAt:     now.UTC(),
	}
}

func LoadedWeight(shipment domain.Shipment) int {
	total := 0
	for _, pkg := range shipment.Packages {
		if pkg.Status == domain.PackageLoaded {
			total += pkg.WeightGrams
		}
	}
	return total
}
