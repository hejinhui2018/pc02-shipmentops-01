package report

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/hejinhui2018/pc02-shipmentops-01/internal/domain"
)

func TestDailyAndCSV(t *testing.T) {
	now := time.Date(2026, 8, 18, 10, 0, 0, 0, time.UTC)
	shipment := domain.NewShipment("SHP-RPT", "客户", "SHA-HUB", []domain.Package{
		domain.ScannedPackage("PKG-1", 1000, "CN-EAST", now),
	}, now)
	shipment.Risk.Band = "medium"
	summary := Daily([]domain.Shipment{shipment}, now)
	if summary.TotalShipments != 1 || summary.OpenPackages != 1 {
		t.Fatalf("unexpected summary: %#v", summary)
	}
	var buf bytes.Buffer
	if err := WriteSummary(&buf, summary); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "total_shipments") {
		t.Fatalf("csv header missing: %s", buf.String())
	}
}

func TestBuildAlerts(t *testing.T) {
	now := time.Date(2026, 8, 18, 10, 0, 0, 0, time.UTC)
	shipment := domain.NewShipment("SHP-ALERT", "客户", "SHA-HUB", []domain.Package{
		domain.NewPackage("PKG-1", 1000, "CN-EAST"),
	}, now)
	shipment.Status = domain.StatusException
	shipment.Risk.Band = "high"
	alerts := BuildAlerts([]domain.Shipment{shipment})
	if len(alerts) != 2 {
		t.Fatalf("expected exception and risk alerts, got %#v", alerts)
	}
}
