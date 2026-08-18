package dispatch

import (
	"fmt"
	"time"

	"github.com/hejinhui2018/pc02-shipmentops-01/internal/clock"
	"github.com/hejinhui2018/pc02-shipmentops-01/internal/domain"
	"github.com/hejinhui2018/pc02-shipmentops-01/internal/store"
)

type Engine struct {
	store *store.Store
	clock clock.Clock
}

func NewEngine(s *store.Store, c clock.Clock) *Engine {
	return &Engine{store: s, clock: c}
}

func (e *Engine) Dispatch(request domain.DispatchRequest) (domain.DispatchResult, error) {
	shipment, err := e.store.GetShipment(request.ShipmentID)
	if err != nil {
		return domain.DispatchResult{}, err
	}
	if !Retryable(shipment.Status) && shipment.Status != domain.StatusQueued {
		return domain.DispatchResult{}, fmt.Errorf("shipment %s is not dispatchable", shipment.ID)
	}
	plan, err := BuildPlan(shipment, request)
	if err != nil {
		return domain.DispatchResult{}, err
	}
	now := e.clock.Now()
	loaded := make([]string, 0, len(plan.PackageIDs))
	for index := range shipment.Packages {
		for _, packageID := range plan.PackageIDs {
			if shipment.Packages[index].ID != packageID {
				continue
			}
			shipment.Packages[index].Status = domain.PackageLoaded
			shipment.Packages[index].LoadedAt = &now
			loaded = append(loaded, packageID)
		}
	}
	shipment.Status = domain.StatusForPackages(shipment.Packages)
	shipment.UpdatedAt = now
	shipment.Version++
	if err := e.store.PutShipment(shipment); err != nil {
		return domain.DispatchResult{}, err
	}
	for index, packageID := range loaded {
		event := loadedEvent(shipment.ID, packageID, shipment.Hub, shipment.Version*100+int64(index)+1, now)
		if err := e.store.PutEvent(event); err != nil {
			return domain.DispatchResult{}, err
		}
	}
	manifest := BuildManifest(shipment, request, plan, now)
	if err := e.store.PutManifest(manifest); err != nil {
		return domain.DispatchResult{}, err
	}
	return domain.DispatchResult{
		Shipment: shipment,
		Loaded:   loaded,
		Warnings: plan.Warnings,
		Manifest: manifest,
	}, nil
}

func (e *Engine) MarkException(shipmentID, reason string) error {
	shipment, err := e.store.GetShipment(shipmentID)
	if err != nil {
		return err
	}
	if err := domain.RequireTransition(shipment.Status, domain.StatusException); err != nil {
		return err
	}
	now := e.clock.Now()
	shipment.Status = domain.StatusException
	shipment.UpdatedAt = now
	shipment.Version++
	if err := e.store.PutShipment(shipment); err != nil {
		return err
	}
	return e.store.PutEvent(exceptionEvent(shipment.ID, shipment.Hub, reason, shipment.Version*1000, now))
}

func (e *Engine) ReconcileCheckpoint(stream string, cursor, count int64) error {
	return e.store.SaveCheckpoint(domain.Checkpoint{
		Stream:  stream,
		Cursor:  cursor,
		Count:   count,
		SavedAt: time.Time{},
	})
}

func (e *Engine) ScanPackage(shipmentID, packageID string) (domain.Shipment, error) {
	shipment, err := e.store.GetShipment(shipmentID)
	if err != nil {
		return domain.Shipment{}, err
	}
	now := e.clock.Now()
	found := false
	for index := range shipment.Packages {
		if shipment.Packages[index].ID != packageID {
			continue
		}
		if shipment.Packages[index].Status == domain.PackageLoaded {
			return domain.Shipment{}, fmt.Errorf("package %s is already loaded", packageID)
		}
		shipment.Packages[index].Status = domain.PackageScanned
		shipment.Packages[index].ScannedAt = &now
		found = true
	}
	if !found {
		return domain.Shipment{}, fmt.Errorf("package %s not found", packageID)
	}
	if shipment.Status == domain.StatusQueued {
		shipment.Status = domain.StatusProcessing
	}
	shipment.UpdatedAt = now
	shipment.Version++
	if err := e.store.PutShipment(shipment); err != nil {
		return domain.Shipment{}, err
	}
	event := scanEvent(shipment.ID, packageID, shipment.Hub, shipment.Version*1000, now)
	if err := e.store.PutEvent(event); err != nil {
		return domain.Shipment{}, err
	}
	return shipment, nil
}
