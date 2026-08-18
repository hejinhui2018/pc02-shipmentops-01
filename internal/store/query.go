package store

import "github.com/hejinhui2018/pc02-shipmentops-01/internal/domain"

func (s *Store) SearchShipments(filter domain.ShipmentFilter) ([]domain.Shipment, error) {
	shipments, err := s.ListShipments()
	if err != nil {
		return nil, err
	}
	return domain.FilterShipments(shipments, filter), nil
}

func (s *Store) Metrics() (domain.ShipmentMetrics, error) {
	shipments, err := s.ListShipments()
	if err != nil {
		return domain.ShipmentMetrics{}, err
	}
	return domain.Metrics(shipments), nil
}
