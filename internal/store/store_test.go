package store

import (
	"testing"
	"time"

	"github.com/hejinhui2018/pc02-shipmentops-01/internal/domain"
)

func TestStorePersistsShipmentsEventsAndCheckpoints(t *testing.T) {
	path := t.TempDir() + "/shipmentops.json"
	repo, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	shipment := domain.NewShipment("SHP-STORE-001", "客户", "SHA-HUB", []domain.Package{
		domain.ScannedPackage("PKG-1", 1200, "CN-EAST", now),
	}, now)
	if err := repo.PutShipment(shipment); err != nil {
		t.Fatal(err)
	}
	if err := repo.PutEvent(domain.Event{
		ID:         "EVT-1",
		ShipmentID: shipment.ID,
		PackageID:  "PKG-1",
		Kind:       "scanned",
		Hub:        "SHA-HUB",
		OccurredAt: now,
		Cursor:     10,
	}); err != nil {
		t.Fatal(err)
	}
	if err := repo.SaveCheckpoint(domain.Checkpoint{Stream: "scanner-A", Cursor: 10, Count: 1}); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	got, err := reopened.GetShipment(shipment.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != shipment.ID || len(got.Packages) != 1 {
		t.Fatalf("unexpected shipment after reopen: %#v", got)
	}
	checkpoint, err := reopened.GetCheckpoint("scanner-A")
	if err != nil {
		t.Fatal(err)
	}
	if checkpoint.Cursor != 10 || checkpoint.Count != 1 {
		t.Fatalf("unexpected checkpoint: %#v", checkpoint)
	}
}

func TestSearchAndMetrics(t *testing.T) {
	repo, err := Open(t.TempDir() + "/shipmentops.json")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	a := domain.NewShipment("SHP-A", "客户A", "SHA-HUB", []domain.Package{
		domain.ScannedPackage("PKG-A", 1200, "CN-EAST", now),
	}, now)
	a.ServiceLevel = "express"
	b := domain.NewShipment("SHP-B", "客户B", "BJS-HUB", []domain.Package{
		domain.NewPackage("PKG-B", 1200, "CN-NORTH"),
	}, now)
	if err := repo.PutShipment(a); err != nil {
		t.Fatal(err)
	}
	if err := repo.PutShipment(b); err != nil {
		t.Fatal(err)
	}
	results, err := repo.SearchShipments(domain.ShipmentFilter{Hub: "SHA-HUB"})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].ID != "SHP-A" {
		t.Fatalf("unexpected filtered results: %#v", results)
	}
	metrics, err := repo.Metrics()
	if err != nil {
		t.Fatal(err)
	}
	if metrics.TotalShipments != 2 || metrics.TotalPackages != 2 {
		t.Fatalf("unexpected metrics: %#v", metrics)
	}
}
