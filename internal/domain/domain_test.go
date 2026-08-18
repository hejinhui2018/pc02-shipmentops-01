package domain

import (
	"testing"
	"time"
)

func TestStatusForPackages(t *testing.T) {
	now := time.Date(2026, 8, 18, 10, 0, 0, 0, time.UTC)
	cases := []struct {
		name string
		pkgs []Package
		want ShipmentStatus
	}{
		{name: "empty", pkgs: nil, want: StatusException},
		{name: "expected", pkgs: []Package{NewPackage("P1", 1, "A")}, want: StatusProcessing},
		{name: "partial", pkgs: []Package{ScannedPackage("P1", 1, "A", now), loadedPackage("P2", now)}, want: StatusPartially},
		{name: "loaded", pkgs: []Package{loadedPackage("P1", now)}, want: StatusDispatched},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := StatusForPackages(tc.pkgs); got != tc.want {
				t.Fatalf("StatusForPackages() = %s, want %s", got, tc.want)
			}
		})
	}
}

func TestFilterShipments(t *testing.T) {
	now := time.Date(2026, 8, 18, 10, 0, 0, 0, time.UTC)
	a := NewShipment("A", "客户A", "SHA-HUB", []Package{NewPackage("P1", 1, "CN-EAST")}, now)
	a.Tags = []string{"cold-chain"}
	b := NewShipment("B", "客户B", "BJS-HUB", []Package{NewPackage("P2", 1, "CN-NORTH")}, now)
	got := FilterShipments([]Shipment{a, b}, ShipmentFilter{Hub: "SHA-HUB", Tag: "cold-chain"})
	if len(got) != 1 || got[0].ID != "A" {
		t.Fatalf("unexpected filter result: %#v", got)
	}
}

func loadedPackage(id string, now time.Time) Package {
	pkg := ScannedPackage(id, 1, "A", now)
	pkg.Status = PackageLoaded
	pkg.LoadedAt = &now
	return pkg
}
