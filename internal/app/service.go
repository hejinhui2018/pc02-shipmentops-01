package app

import (
	"fmt"
	"time"

	"github.com/hejinhui2018/pc02-shipmentops-01/internal/clock"
	"github.com/hejinhui2018/pc02-shipmentops-01/internal/dispatch"
	"github.com/hejinhui2018/pc02-shipmentops-01/internal/domain"
	"github.com/hejinhui2018/pc02-shipmentops-01/internal/id"
	"github.com/hejinhui2018/pc02-shipmentops-01/internal/risk"
	"github.com/hejinhui2018/pc02-shipmentops-01/internal/store"
)

type Service struct {
	store    *store.Store
	clock    clock.Clock
	engine   *dispatch.Engine
	scorer   *risk.Scorer
	maxBatch int
}

type Options struct {
	Store    *store.Store
	Clock    clock.Clock
	MaxBatch int
}

func New(options Options) *Service {
	c := options.Clock
	if c == nil {
		c = clock.RealClock{}
	}
	maxBatch := options.MaxBatch
	if maxBatch <= 0 {
		maxBatch = 5000
	}
	return &Service{
		store:    options.Store,
		clock:    c,
		engine:   dispatch.NewEngine(options.Store, c),
		scorer:   risk.NewScorer(risk.DefaultPolicy(), c.Now),
		maxBatch: maxBatch,
	}
}

func (s *Service) CreateShipment(input CreateShipmentInput) (domain.Shipment, error) {
	if err := input.Validate(); err != nil {
		return domain.Shipment{}, err
	}
	now := s.clock.Now()
	shipment := domain.NewShipment(input.ID, input.Customer, input.Hub, input.Packages, now)
	shipment.ServiceLevel = input.ServiceLevel
	shipment.DestinationZone = input.DestinationZone
	shipment.Priority = input.Priority
	shipment.Tags = append([]string(nil), input.Tags...)
	shipment.Attributes = cloneStringMap(input.Attributes)
	s.scorer.Apply(&shipment)
	shipment.CreatedAt = now
	if err := s.store.PutShipment(shipment); err != nil {
		return domain.Shipment{}, err
	}
	audit := s.audit(shipment.ID, input.Operator, "create", "", string(shipment.Status), "created shipment")
	if err := s.store.AppendAudit(audit); err != nil {
		return domain.Shipment{}, err
	}
	return shipment, nil
}

func (s *Service) ScanPackage(shipmentID, packageID, operator string) (domain.Shipment, error) {
	before, err := s.store.GetShipment(shipmentID)
	if err != nil {
		return domain.Shipment{}, err
	}
	after, err := s.engine.ScanPackage(shipmentID, packageID)
	if err != nil {
		return domain.Shipment{}, err
	}
	s.scorer.Apply(&after)
	if err := s.store.PutShipment(after); err != nil {
		return domain.Shipment{}, err
	}
	audit := s.audit(after.ID, operator, "scan", string(before.Status), string(after.Status), "scanned package "+packageID)
	if err := s.store.AppendAudit(audit); err != nil {
		return domain.Shipment{}, err
	}
	return after, nil
}

func (s *Service) Dispatch(input DispatchInput) (domain.DispatchResult, error) {
	before, err := s.store.GetShipment(input.ShipmentID)
	if err != nil {
		return domain.DispatchResult{}, err
	}
	result, err := s.engine.Dispatch(domain.DispatchRequest{
		ShipmentID: input.ShipmentID,
		PackageIDs: input.PackageIDs,
		RouteID:    input.RouteID,
		Operator:   input.Operator,
	})
	if err != nil {
		return domain.DispatchResult{}, err
	}
	shipment := result.Shipment
	s.scorer.Apply(&shipment)
	if err := s.store.PutShipment(shipment); err != nil {
		return domain.DispatchResult{}, err
	}
	result.Shipment = shipment
	audit := s.audit(shipment.ID, input.Operator, "dispatch", string(before.Status), string(shipment.Status), fmt.Sprintf("loaded %d packages", len(result.Loaded)))
	if err := s.store.AppendAudit(audit); err != nil {
		return domain.DispatchResult{}, err
	}
	return result, nil
}

func (s *Service) MarkException(input ExceptionInput) error {
	before, err := s.store.GetShipment(input.ShipmentID)
	if err != nil {
		return err
	}
	if err := s.engine.MarkException(input.ShipmentID, input.Reason); err != nil {
		return err
	}
	after, err := s.store.GetShipment(input.ShipmentID)
	if err != nil {
		return err
	}
	s.scorer.Apply(&after)
	if err := s.store.PutShipment(after); err != nil {
		return err
	}
	audit := s.audit(after.ID, input.Operator, "exception", string(before.Status), string(after.Status), input.Reason)
	return s.store.AppendAudit(audit)
}

func (s *Service) Reconcile(stream string, cursor, count int64) error {
	return s.engine.ReconcileCheckpoint(stream, cursor, count)
}

func (s *Service) Shipment(id string) (domain.Shipment, error) {
	return s.store.GetShipment(id)
}

func (s *Service) List(filter domain.ShipmentFilter) ([]domain.Shipment, error) {
	return s.store.SearchShipments(filter)
}

func (s *Service) Metrics() (domain.ShipmentMetrics, error) {
	return s.store.Metrics()
}

func (s *Service) Events(shipmentID string) ([]domain.Event, error) {
	return s.store.EventsForShipment(shipmentID)
}

func (s *Service) Audits(shipmentID string) ([]domain.OperationAudit, error) {
	return s.store.AuditsForShipment(shipmentID)
}

func (s *Service) Store() *store.Store {
	return s.store
}

func (s *Service) audit(shipmentID, operator, action, before, after, description string) domain.OperationAudit {
	if operator == "" {
		operator = "system"
	}
	return domain.OperationAudit{
		ID:          id.New("audit"),
		ShipmentID:  shipmentID,
		Operator:    operator,
		Action:      action,
		Before:      before,
		After:       after,
		Description: description,
		OccurredAt:  s.clock.Now().UTC(),
	}
}

func cloneStringMap(input map[string]string) map[string]string {
	if input == nil {
		return map[string]string{}
	}
	out := make(map[string]string, len(input))
	for key, value := range input {
		out[key] = value
	}
	return out
}

func normalizeTime(value time.Time) time.Time {
	if value.IsZero() {
		return time.Time{}
	}
	return value.UTC()
}
