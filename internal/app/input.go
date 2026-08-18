package app

import (
	"fmt"
	"strings"

	"github.com/hejinhui2018/pc02-shipmentops-01/internal/domain"
)

type CreateShipmentInput struct {
	ID              string            `json:"id"`
	Customer        string            `json:"customer"`
	ServiceLevel    string            `json:"service_level"`
	Hub             string            `json:"hub"`
	DestinationZone string            `json:"destination_zone"`
	Priority        int               `json:"priority"`
	Packages        []domain.Package  `json:"packages"`
	Tags            []string          `json:"tags"`
	Attributes      map[string]string `json:"attributes"`
	Operator        string            `json:"operator"`
}

type DispatchInput struct {
	ShipmentID string   `json:"shipment_id"`
	PackageIDs []string `json:"package_ids"`
	RouteID    string   `json:"route_id"`
	Operator   string   `json:"operator"`
}

type ExceptionInput struct {
	ShipmentID string `json:"shipment_id"`
	Reason     string `json:"reason"`
	Operator   string `json:"operator"`
}

type ScanInput struct {
	ShipmentID string `json:"shipment_id"`
	PackageID  string `json:"package_id"`
	Operator   string `json:"operator"`
}

func (i CreateShipmentInput) Validate() error {
	if strings.TrimSpace(i.ID) == "" {
		return fmt.Errorf("shipment id is required")
	}
	if strings.TrimSpace(i.Customer) == "" {
		return fmt.Errorf("customer is required")
	}
	if strings.TrimSpace(i.Hub) == "" {
		return fmt.Errorf("hub is required")
	}
	if i.ServiceLevel == "" {
		return fmt.Errorf("service level is required")
	}
	if i.DestinationZone == "" {
		return fmt.Errorf("destination zone is required")
	}
	if i.Priority < 0 || i.Priority > 100 {
		return fmt.Errorf("priority must be between 0 and 100")
	}
	if len(i.Packages) == 0 {
		return fmt.Errorf("at least one package is required")
	}
	for _, pkg := range i.Packages {
		if pkg.Status == "" {
			return fmt.Errorf("package %s status is required", pkg.ID)
		}
	}
	return nil
}
