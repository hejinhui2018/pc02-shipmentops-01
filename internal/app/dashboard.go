package app

import (
	"time"

	"github.com/hejinhui2018/pc02-shipmentops-01/internal/domain"
	"github.com/hejinhui2018/pc02-shipmentops-01/internal/report"
)

type Dashboard struct {
	GeneratedAt time.Time              `json:"generated_at"`
	Metrics     domain.ShipmentMetrics `json:"metrics"`
	Today       domain.DailySummary    `json:"today"`
	Open        []domain.Shipment      `json:"open"`
	Exceptions  []domain.Shipment      `json:"exceptions"`
}

func (s *Service) Dashboard(day time.Time) (Dashboard, error) {
	shipments, err := s.store.ListShipments()
	if err != nil {
		return Dashboard{}, err
	}
	open := domain.FilterShipments(shipments, domain.ShipmentFilter{OnlyOpen: true})
	exceptions := domain.FilterShipments(shipments, domain.ShipmentFilter{Status: domain.StatusException})
	return Dashboard{
		GeneratedAt: s.clock.Now().UTC(),
		Metrics:     domain.Metrics(shipments),
		Today:       report.Daily(shipments, day),
		Open:        open,
		Exceptions:  exceptions,
	}, nil
}
