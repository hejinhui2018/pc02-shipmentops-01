package api

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/hejinhui2018/pc02-shipmentops-01/internal/app"
	"github.com/hejinhui2018/pc02-shipmentops-01/internal/clock"
	"github.com/hejinhui2018/pc02-shipmentops-01/internal/config"
	"github.com/hejinhui2018/pc02-shipmentops-01/internal/store"
)

func TestHealthAndCreateShipmentHandlers(t *testing.T) {
	repo, err := store.Open(t.TempDir() + "/shipmentops.json")
	if err != nil {
		t.Fatal(err)
	}
	service := app.New(app.Options{
		Store: repo,
		Clock: clock.FixedClock{Value: time.Date(2026, 8, 18, 10, 0, 0, 0, time.UTC)},
	})
	server := NewServer(config.Defaults(), service)
	health := httptest.NewRecorder()
	server.mux.ServeHTTP(health, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if health.Code != http.StatusOK {
		t.Fatalf("health status = %d", health.Code)
	}
	body := bytes.NewBufferString(`{"id":"SHP-API-001","customer":"客户","service_level":"standard","hub":"SHA-HUB","destination_zone":"CN-EAST","priority":50,"packages":[{"id":"PKG-1","weight_grams":1200,"zone":"CN-EAST","status":"expected"}],"operator":"api-test"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/shipments", body)
	res := httptest.NewRecorder()
	server.mux.ServeHTTP(res, req)
	if res.Code != http.StatusCreated {
		t.Fatalf("create status = %d body=%s", res.Code, res.Body.String())
	}
}
