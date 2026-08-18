package report

import (
	"fmt"

	"github.com/hejinhui2018/pc02-shipmentops-01/internal/domain"
)

type Alert struct {
	Severity   string `json:"severity"`
	ShipmentID string `json:"shipment_id"`
	Message    string `json:"message"`
}

func BuildAlerts(shipments []domain.Shipment) []Alert {
	alerts := make([]Alert, 0)
	for _, shipment := range shipments {
		if shipment.Status == domain.StatusException {
			alerts = append(alerts, Alert{
				Severity:   "high",
				ShipmentID: shipment.ID,
				Message:    "shipment is in exception status",
			})
		}
		for _, pkg := range shipment.Packages {
			if pkg.Status == domain.PackageMissing {
				alerts = append(alerts, Alert{
					Severity:   "critical",
					ShipmentID: shipment.ID,
					Message:    fmt.Sprintf("package %s is missing", pkg.ID),
				})
			}
		}
		if shipment.Risk.Band == "high" {
			alerts = append(alerts, Alert{
				Severity:   "medium",
				ShipmentID: shipment.ID,
				Message:    "shipment has high risk score",
			})
		}
	}
	return alerts
}
