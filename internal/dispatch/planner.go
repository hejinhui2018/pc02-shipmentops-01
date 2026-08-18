package dispatch

import (
	"fmt"
	"sort"

	"github.com/hejinhui2018/pc02-shipmentops-01/internal/domain"
)

type Plan struct {
	ShipmentID     string
	RouteID        string
	PackageIDs     []string
	Warnings       []string
	TotalWeightGr  int
	DestinationSet []string
}

func BuildPlan(shipment domain.Shipment, request domain.DispatchRequest) (Plan, error) {
	if request.ShipmentID != shipment.ID {
		return Plan{}, fmt.Errorf("request shipment does not match loaded shipment")
	}
	if request.RouteID == "" {
		return Plan{}, fmt.Errorf("route is required")
	}
	known := make(map[string]domain.Package, len(shipment.Packages))
	for _, pkg := range shipment.Packages {
		known[pkg.ID] = pkg
	}
	selected := request.PackageIDs
	if len(selected) == 0 {
		selected = make([]string, 0, len(shipment.Packages))
		for _, pkg := range shipment.Packages {
			selected = append(selected, pkg.ID)
		}
	}
	plan := Plan{ShipmentID: shipment.ID, RouteID: request.RouteID}
	destinations := make(map[string]bool)
	seen := make(map[string]bool)
	for _, packageID := range selected {
		if seen[packageID] {
			plan.Warnings = append(plan.Warnings, "duplicate package ignored: "+packageID)
			continue
		}
		seen[packageID] = true
		pkg, ok := known[packageID]
		if !ok {
			plan.Warnings = append(plan.Warnings, "unknown package: "+packageID)
			continue
		}
		if pkg.Status == domain.PackageLoaded {
			plan.Warnings = append(plan.Warnings, "already loaded: "+packageID)
			continue
		}
		if pkg.Status == domain.PackageMissing {
			plan.Warnings = append(plan.Warnings, "missing package: "+packageID)
			continue
		}
		// BUG: expected packages that were never scanned are still considered loadable.
		// The operation policy requires PackageScanned before loading.
		plan.PackageIDs = append(plan.PackageIDs, packageID)
		plan.TotalWeightGr += pkg.WeightGrams
		destinations[pkg.Zone] = true
	}
	for zone := range destinations {
		plan.DestinationSet = append(plan.DestinationSet, zone)
	}
	sort.Strings(plan.DestinationSet)
	if len(plan.PackageIDs) == 0 {
		return plan, fmt.Errorf("plan has no loadable packages")
	}
	return plan, nil
}
