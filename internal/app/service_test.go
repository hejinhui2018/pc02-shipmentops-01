package app

import (
	"testing"
	"time"

	"github.com/hejinhui2018/pc02-shipmentops-01/internal/clock"
	"github.com/hejinhui2018/pc02-shipmentops-01/internal/domain"
	"github.com/hejinhui2018/pc02-shipmentops-01/internal/store"
)

func TestServiceCreateScanDispatchAndAudit(t *testing.T) {
	now := time.Date(2026, 8, 18, 10, 0, 0, 0, time.UTC)
	svc := newTestService(t, now)
	shipment, err := svc.CreateShipment(CreateShipmentInput{
		ID:              "SHP-SVC-001",
		Customer:        "客户",
		ServiceLevel:    "express",
		Hub:             "SHA-HUB",
		DestinationZone: "CN-EAST",
		Priority:        90,
		Packages: []domain.Package{
			domain.NewPackage("PKG-1", 1500, "CN-EAST"),
		},
		Operator: "alice",
	})
	if err != nil {
		t.Fatal(err)
	}
	if shipment.Risk.Band == "" {
		t.Fatalf("risk profile was not applied: %#v", shipment.Risk)
	}
	_, err = svc.ScanPackage(shipment.ID, "PKG-1", "alice")
	if err != nil {
		t.Fatal(err)
	}
	result, err := svc.Dispatch(DispatchInput{
		ShipmentID: shipment.ID,
		PackageIDs: []string{"PKG-1"},
		RouteID:    "R-1",
		Operator:   "alice",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Shipment.Status != domain.StatusDispatched {
		t.Fatalf("expected dispatched shipment, got %s", result.Shipment.Status)
	}
	audits, err := svc.Audits(shipment.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(audits) < 3 {
		t.Fatalf("expected create scan dispatch audits, got %#v", audits)
	}
}

func TestDashboardSeparatesOpenAndExceptionShipments(t *testing.T) {
	now := time.Date(2026, 8, 18, 10, 0, 0, 0, time.UTC)
	svc := newTestService(t, now)
	_, err := svc.CreateShipment(CreateShipmentInput{
		ID:              "SHP-DASH-001",
		Customer:        "客户",
		ServiceLevel:    "standard",
		Hub:             "SHA-HUB",
		DestinationZone: "CN-EAST",
		Priority:        50,
		Packages: []domain.Package{
			domain.NewPackage("PKG-1", 1500, "CN-EAST"),
		},
		Operator: "alice",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.MarkException(ExceptionInput{ShipmentID: "SHP-DASH-001", Reason: "破损", Operator: "alice"}); err != nil {
		t.Fatal(err)
	}
	dashboard, err := svc.Dashboard(now)
	if err != nil {
		t.Fatal(err)
	}
	if len(dashboard.Exceptions) != 1 || dashboard.Metrics.TotalShipments != 1 {
		t.Fatalf("unexpected dashboard: %#v", dashboard)
	}
}

func newTestService(t *testing.T, now time.Time) *Service {
	t.Helper()
	repo, err := store.Open(t.TempDir() + "/shipmentops.json")
	if err != nil {
		t.Fatal(err)
	}
	return New(Options{
		Store: repo,
		Clock: clock.FixedClock{Value: now},
	})
}
