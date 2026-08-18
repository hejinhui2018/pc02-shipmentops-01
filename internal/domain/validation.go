package domain

import (
	"fmt"
	"strings"
)

func (s Shipment) Validate() error {
	if s.ID == "" {
		return fmt.Errorf("shipment id is required")
	}
	if strings.TrimSpace(s.Customer) == "" {
		return fmt.Errorf("customer is required")
	}
	if strings.TrimSpace(s.Hub) == "" {
		return fmt.Errorf("hub is required")
	}
	if s.Status == "" {
		return fmt.Errorf("shipment status is required")
	}
	if s.Priority < 0 || s.Priority > 100 {
		return fmt.Errorf("shipment priority must be between 0 and 100")
	}
	seen := make(map[string]bool, len(s.Packages))
	for _, pkg := range s.Packages {
		if strings.TrimSpace(pkg.ID) == "" {
			return fmt.Errorf("package id is required")
		}
		if seen[pkg.ID] {
			return fmt.Errorf("duplicate package %s", pkg.ID)
		}
		seen[pkg.ID] = true
		if pkg.WeightGrams <= 0 {
			return fmt.Errorf("package %s has invalid weight", pkg.ID)
		}
		if strings.TrimSpace(pkg.Zone) == "" {
			return fmt.Errorf("package %s has empty zone", pkg.ID)
		}
	}
	return nil
}

func (e Event) Validate() error {
	if e.ID == "" || e.ShipmentID == "" || e.Kind == "" {
		return fmt.Errorf("event id, shipment id, and kind are required")
	}
	if e.Cursor <= 0 {
		return fmt.Errorf("event cursor must be positive")
	}
	if e.OccurredAt.IsZero() {
		return fmt.Errorf("event time is required")
	}
	return nil
}

func (m Manifest) Validate() error {
	if m.ID == "" {
		return fmt.Errorf("manifest id is required")
	}
	if m.ShipmentID == "" {
		return fmt.Errorf("manifest shipment id is required")
	}
	if m.RouteID == "" {
		return fmt.Errorf("manifest route id is required")
	}
	if len(m.PackageIDs) == 0 {
		return fmt.Errorf("manifest must contain packages")
	}
	if m.TotalWeightGr <= 0 {
		return fmt.Errorf("manifest total weight must be positive")
	}
	if m.CreatedAt.IsZero() {
		return fmt.Errorf("manifest creation time is required")
	}
	return nil
}
