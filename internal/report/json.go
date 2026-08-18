package report

import (
	"encoding/json"
	"io"

	"github.com/hejinhui2018/pc02-shipmentops-01/internal/domain"
)

type Snapshot struct {
	Summary   domain.DailySummary    `json:"summary"`
	Metrics   domain.ShipmentMetrics `json:"metrics"`
	Shipments []domain.Shipment      `json:"shipments"`
}

func WriteJSON(w io.Writer, snapshot Snapshot) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(snapshot)
}
