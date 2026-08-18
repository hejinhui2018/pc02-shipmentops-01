package dispatch

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/hejinhui2018/pc02-shipmentops-01/internal/clock"
	"github.com/hejinhui2018/pc02-shipmentops-01/internal/domain"
	"github.com/hejinhui2018/pc02-shipmentops-01/internal/store"
)

func TestDispatchRejectsUnscannedPackage(t *testing.T) {
	if os.Getenv("SHIPMENTOPS_BUG_REPRO") != "1" {
		t.Skip("bug reproduction is enabled only for the专项 verify_cmds")
	}
	now := time.Date(2026, 8, 18, 8, 0, 0, 0, time.UTC)
	repo := openDispatchStore(t)
	shipment := domain.NewShipment("SHP-UNSCANNED-001", "门店补货", "SHA-HUB", []domain.Package{
		domain.NewPackage("PKG-EXPECTED-001", 2200, "CN-EAST"),
	}, now)
	if err := repo.PutShipment(shipment); err != nil {
		t.Fatal(err)
	}
	engine := NewEngine(repo, clock.FixedClock{Value: now.Add(time.Hour)})
	result, err := engine.Dispatch(domain.DispatchRequest{
		ShipmentID: shipment.ID,
		PackageIDs: []string{"PKG-EXPECTED-001"},
		RouteID:    "R-SHA-01",
		Operator:   "qa",
	})
	if err == nil {
		t.Fatalf("expected dispatch to reject unscanned package, got loaded=%v status=%s", result.Loaded, result.Shipment.Status)
	}
	if !strings.Contains(err.Error(), "no loadable packages") && !strings.Contains(err.Error(), "not scanned") {
		t.Fatalf("expected actionable scan gate error, got %v", err)
	}
}

func TestDispatchLoadsOnlyScannedPackages(t *testing.T) {
	now := time.Date(2026, 8, 18, 8, 0, 0, 0, time.UTC)
	repo := openDispatchStore(t)
	shipment := domain.NewShipment("SHP-SCANNED-001", "门店补货", "SHA-HUB", []domain.Package{
		domain.ScannedPackage("PKG-SCANNED-001", 2200, "CN-EAST", now),
		domain.NewPackage("PKG-EXPECTED-002", 1800, "CN-EAST"),
	}, now)
	if err := repo.PutShipment(shipment); err != nil {
		t.Fatal(err)
	}
	engine := NewEngine(repo, clock.FixedClock{Value: now.Add(time.Hour)})
	result, err := engine.Dispatch(domain.DispatchRequest{
		ShipmentID: shipment.ID,
		PackageIDs: []string{"PKG-SCANNED-001"},
		RouteID:    "R-SHA-01",
		Operator:   "qa",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Loaded) != 1 || result.Loaded[0] != "PKG-SCANNED-001" {
		t.Fatalf("unexpected loaded packages: %#v", result.Loaded)
	}
	if result.Shipment.Status != domain.StatusPartially {
		t.Fatalf("expected partially dispatched, got %s", result.Shipment.Status)
	}
	if result.Manifest.TotalWeightGr != 2200 {
		t.Fatalf("unexpected manifest weight: %d", result.Manifest.TotalWeightGr)
	}
}

func TestBuildPlanWarnsForDuplicateAndMissingPackages(t *testing.T) {
	now := time.Date(2026, 8, 18, 8, 0, 0, 0, time.UTC)
	shipment := domain.NewShipment("SHP-PLAN-001", "客户A", "SHA-HUB", []domain.Package{
		domain.ScannedPackage("PKG-1", 1000, "CN-EAST", now),
		domain.ScannedPackage("PKG-2", 1000, "CN-EAST", now),
	}, now)
	plan, err := BuildPlan(shipment, domain.DispatchRequest{
		ShipmentID: shipment.ID,
		PackageIDs: []string{"PKG-1", "PKG-1", "PKG-404"},
		RouteID:    "R-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.PackageIDs) != 1 {
		t.Fatalf("expected one loadable package, got %#v", plan.PackageIDs)
	}
	if len(plan.Warnings) != 2 {
		t.Fatalf("expected duplicate and unknown warnings, got %#v", plan.Warnings)
	}
}

func openDispatchStore(t *testing.T) *store.Store {
	t.Helper()
	repo, err := store.Open(t.TempDir() + "/shipmentops.json")
	if err != nil {
		t.Fatal(err)
	}
	return repo
}
