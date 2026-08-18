package store

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"sort"
	"time"

	"github.com/hejinhui2018/pc02-shipmentops-01/internal/domain"
)

type Store struct {
	path string
	lock lockSet
	data snapshot
}

func Open(path string) (*Store, error) {
	data, err := readSnapshot(path)
	if err != nil {
		return nil, err
	}
	return &Store{path: filepath.Clean(path), data: data}, nil
}

func (s *Store) saveLocked() error {
	return writeSnapshot(s.path, s.data)
}

func (s *Store) PutShipment(shipment domain.Shipment) error {
	if err := shipment.Validate(); err != nil {
		return err
	}
	var err error
	s.lock.write(func() {
		data, marshalErr := json.Marshal(shipment)
		if marshalErr != nil {
			err = marshalErr
			return
		}
		s.data.Shipments[shipment.ID] = shipmentRecord{Data: data}
		err = s.saveLocked()
	})
	return err
}

func (s *Store) GetShipment(id string) (domain.Shipment, error) {
	var out domain.Shipment
	var err error
	s.lock.read(func() {
		record, ok := s.data.Shipments[id]
		if !ok {
			err = fmt.Errorf("shipment %s not found", id)
			return
		}
		err = json.Unmarshal(record.Data, &out)
	})
	return out, err
}

func (s *Store) ListShipments() ([]domain.Shipment, error) {
	var out []domain.Shipment
	var err error
	s.lock.read(func() {
		out = make([]domain.Shipment, 0, len(s.data.Shipments))
		for _, record := range s.data.Shipments {
			var shipment domain.Shipment
			if unmarshalErr := json.Unmarshal(record.Data, &shipment); unmarshalErr != nil {
				err = unmarshalErr
				return
			}
			out = append(out, shipment)
		}
	})
	sort.Slice(out, func(i, j int) bool {
		return out[i].ID < out[j].ID
	})
	return out, err
}

func (s *Store) PutEvent(event domain.Event) error {
	if err := event.Validate(); err != nil {
		return err
	}
	var err error
	s.lock.write(func() {
		data, marshalErr := json.Marshal(event)
		if marshalErr != nil {
			err = marshalErr
			return
		}
		s.data.Events[event.ID] = eventRecord{Data: data}
		err = s.saveLocked()
	})
	return err
}

func (s *Store) EventsForShipment(shipmentID string) ([]domain.Event, error) {
	var out []domain.Event
	var err error
	s.lock.read(func() {
		for _, record := range s.data.Events {
			var event domain.Event
			if unmarshalErr := json.Unmarshal(record.Data, &event); unmarshalErr != nil {
				err = unmarshalErr
				return
			}
			if event.ShipmentID == shipmentID {
				out = append(out, event)
			}
		}
	})
	sort.Slice(out, func(i, j int) bool {
		return out[i].Cursor < out[j].Cursor
	})
	return out, err
}

func (s *Store) SaveCheckpoint(checkpoint domain.Checkpoint) error {
	if checkpoint.Stream == "" {
		return fmt.Errorf("checkpoint stream is required")
	}
	if checkpoint.Cursor < 0 || checkpoint.Count < 0 {
		return fmt.Errorf("checkpoint values cannot be negative")
	}
	var err error
	s.lock.write(func() {
		checkpoint.SavedAt = time.Now().UTC()
		data, marshalErr := json.Marshal(checkpoint)
		if marshalErr != nil {
			err = marshalErr
			return
		}
		currentRecord, exists := s.data.Checkpoints[checkpoint.Stream]
		if exists {
			var current domain.Checkpoint
			if unmarshalErr := json.Unmarshal(currentRecord.Data, &current); unmarshalErr != nil {
				err = unmarshalErr
				return
			}
			if checkpoint.Cursor < current.Cursor || (checkpoint.Cursor == current.Cursor && checkpoint.Count < current.Count) {
				return
			}
		}
		s.data.Checkpoints[checkpoint.Stream] = checkpointRecord{Data: data}
		err = s.saveLocked()
	})
	return err
}

func (s *Store) GetCheckpoint(stream string) (domain.Checkpoint, error) {
	var out domain.Checkpoint
	var err error
	s.lock.read(func() {
		record, ok := s.data.Checkpoints[stream]
		if !ok {
			err = fmt.Errorf("checkpoint %s not found", stream)
			return
		}
		err = json.Unmarshal(record.Data, &out)
	})
	return out, err
}

func (s *Store) Path() string {
	return s.path
}
