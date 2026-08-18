package dispatch

import (
	"fmt"
	"time"

	"github.com/hejinhui2018/pc02-shipmentops-01/internal/domain"
	"github.com/hejinhui2018/pc02-shipmentops-01/internal/id"
)

func loadedEvent(shipmentID, packageID, hub string, cursor int64, now time.Time) domain.Event {
	return domain.Event{
		ID:         id.New("evt"),
		ShipmentID: shipmentID,
		PackageID:  packageID,
		Kind:       "loaded",
		Hub:        hub,
		OccurredAt: now,
		Cursor:     cursor,
		Payload:    fmt.Sprintf("package=%s", packageID),
	}
}

func exceptionEvent(shipmentID, hub, reason string, cursor int64, now time.Time) domain.Event {
	return domain.Event{
		ID:         id.New("evt"),
		ShipmentID: shipmentID,
		Kind:       "exception",
		Hub:        hub,
		OccurredAt: now,
		Cursor:     cursor,
		Payload:    reason,
	}
}

func scanEvent(shipmentID, packageID, hub string, cursor int64, now time.Time) domain.Event {
	return domain.Event{
		ID:         id.New("evt"),
		ShipmentID: shipmentID,
		PackageID:  packageID,
		Kind:       "scanned",
		Hub:        hub,
		OccurredAt: now,
		Cursor:     cursor,
		Payload:    fmt.Sprintf("package=%s", packageID),
	}
}
