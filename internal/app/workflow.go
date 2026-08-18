package app

import (
	"fmt"

	"github.com/hejinhui2018/pc02-shipmentops-01/internal/domain"
)

type WaveResult struct {
	RouteID      string                  `json:"route_id"`
	Dispatched   []domain.DispatchResult `json:"dispatched"`
	Failed       []string                `json:"failed"`
	TotalLoaded  int                     `json:"total_loaded"`
	WarningCount int                     `json:"warning_count"`
}

func (s *Service) DispatchWave(routeID, operator string, shipmentIDs []string) WaveResult {
	result := WaveResult{RouteID: routeID}
	for _, shipmentID := range shipmentIDs {
		shipment, err := s.store.GetShipment(shipmentID)
		if err != nil {
			result.Failed = append(result.Failed, fmt.Sprintf("%s: %v", shipmentID, err))
			continue
		}
		packageIDs := scannedPackageIDs(shipment)
		if len(packageIDs) == 0 {
			result.Failed = append(result.Failed, fmt.Sprintf("%s: no scanned packages", shipmentID))
			continue
		}
		dispatchResult, err := s.Dispatch(DispatchInput{
			ShipmentID: shipmentID,
			PackageIDs: packageIDs,
			RouteID:    routeID,
			Operator:   operator,
		})
		if err != nil {
			result.Failed = append(result.Failed, fmt.Sprintf("%s: %v", shipmentID, err))
			continue
		}
		result.TotalLoaded += len(dispatchResult.Loaded)
		result.WarningCount += len(dispatchResult.Warnings)
		result.Dispatched = append(result.Dispatched, dispatchResult)
	}
	return result
}

func scannedPackageIDs(shipment domain.Shipment) []string {
	out := make([]string, 0, len(shipment.Packages))
	for _, pkg := range shipment.Packages {
		if pkg.Status == domain.PackageScanned {
			out = append(out, pkg.ID)
		}
	}
	return out
}
