package domain

import "fmt"

func CanTransition(from, to ShipmentStatus) bool {
	allowed := map[ShipmentStatus][]ShipmentStatus{
		StatusQueued:     {StatusProcessing, StatusException, StatusCancelled},
		StatusProcessing: {StatusPartially, StatusDispatched, StatusException, StatusCancelled},
		StatusPartially:  {StatusProcessing, StatusDispatched, StatusException, StatusCancelled},
		StatusDispatched: {StatusDelivered, StatusException},
		StatusException:  {StatusProcessing, StatusCancelled},
		StatusDelivered:  {},
		StatusCancelled:  {},
	}
	for _, candidate := range allowed[from] {
		if candidate == to {
			return true
		}
	}
	return false
}

func RequireTransition(from, to ShipmentStatus) error {
	if from == to {
		return nil
	}
	if !CanTransition(from, to) {
		return fmt.Errorf("invalid shipment transition %s -> %s", from, to)
	}
	return nil
}

func StatusForPackages(packages []Package) ShipmentStatus {
	if len(packages) == 0 {
		return StatusException
	}
	loaded := 0
	missing := 0
	for _, pkg := range packages {
		switch pkg.Status {
		case PackageLoaded:
			loaded++
		case PackageMissing:
			missing++
		}
	}
	if missing > 0 {
		return StatusException
	}
	if loaded == len(packages) {
		return StatusDispatched
	}
	if loaded > 0 {
		return StatusPartially
	}
	return StatusProcessing
}

func PackageStatusCounts(packages []Package) map[PackageStatus]int {
	counts := map[PackageStatus]int{
		PackageExpected: 0,
		PackageScanned:  0,
		PackageLoaded:   0,
		PackageMissing:  0,
	}
	for _, pkg := range packages {
		counts[pkg.Status]++
	}
	return counts
}

func ShipmentOpen(shipment Shipment) bool {
	switch shipment.Status {
	case StatusDelivered, StatusCancelled:
		return false
	default:
		return true
	}
}

func CopyShipment(shipment Shipment) Shipment {
	out := shipment
	out.Packages = append([]Package(nil), shipment.Packages...)
	out.Tags = append([]string(nil), shipment.Tags...)
	if shipment.Attributes != nil {
		out.Attributes = make(map[string]string, len(shipment.Attributes))
		for key, value := range shipment.Attributes {
			out.Attributes[key] = value
		}
	}
	out.Risk.Reasons = append([]string(nil), shipment.Risk.Reasons...)
	return out
}
