package domain

import "time"

func NewShipment(id, customer, hub string, packages []Package, now time.Time) Shipment {
	if now.IsZero() {
		now = time.Now().UTC()
	}
	return Shipment{
		ID:              id,
		Customer:        customer,
		ServiceLevel:    "standard",
		Hub:             hub,
		DestinationZone: "CN-EAST",
		Priority:        50,
		Status:          StatusQueued,
		Packages:        append([]Package(nil), packages...),
		Attributes:      map[string]string{},
		CreatedAt:       now.UTC(),
		UpdatedAt:       now.UTC(),
		Version:         1,
	}
}

func NewPackage(id string, weightGrams int, zone string) Package {
	return Package{
		ID:          id,
		WeightGrams: weightGrams,
		Zone:        zone,
		Status:      PackageExpected,
	}
}

func ScannedPackage(id string, weightGrams int, zone string, now time.Time) Package {
	pkg := NewPackage(id, weightGrams, zone)
	now = now.UTC()
	pkg.Status = PackageScanned
	pkg.ScannedAt = &now
	return pkg
}
