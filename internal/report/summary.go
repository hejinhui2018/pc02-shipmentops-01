package report

import (
	"time"

	"github.com/hejinhui2018/pc02-shipmentops-01/internal/domain"
)

func Daily(shipments []domain.Shipment, day time.Time) domain.DailySummary {
	out := domain.DailySummary{
		Day:        day.UTC().Format("2006-01-02"),
		RiskByBand: map[string]int{"low": 0, "medium": 0, "high": 0},
	}
	for _, shipment := range shipments {
		if !sameDay(shipment.UpdatedAt, day) && !sameDay(shipment.CreatedAt, day) {
			continue
		}
		out.TotalShipments++
		out.RiskByBand[shipment.Risk.Band]++
		switch shipment.Status {
		case domain.StatusDispatched, domain.StatusDelivered:
			out.DispatchedShipments++
		case domain.StatusException:
			out.ExceptionShipments++
		}
		for _, pkg := range shipment.Packages {
			switch pkg.Status {
			case domain.PackageMissing:
				out.MissingPackages++
			case domain.PackageLoaded:
				out.LoadedPackages++
			default:
				out.OpenPackages++
			}
		}
	}
	return out
}

func sameDay(a, b time.Time) bool {
	ay, am, ad := a.UTC().Date()
	by, bm, bd := b.UTC().Date()
	return ay == by && am == bm && ad == bd
}
