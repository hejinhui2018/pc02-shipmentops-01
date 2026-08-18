package store

import (
	"encoding/json"
	"sort"

	"github.com/hejinhui2018/pc02-shipmentops-01/internal/domain"
)

func (s *Store) AppendAudit(audit domain.OperationAudit) error {
	var err error
	s.lock.write(func() {
		data, marshalErr := json.Marshal(audit)
		if marshalErr != nil {
			err = marshalErr
			return
		}
		s.data.Audits[audit.ID] = auditRecord{Data: data}
		err = s.saveLocked()
	})
	return err
}

func (s *Store) AuditsForShipment(shipmentID string) ([]domain.OperationAudit, error) {
	var out []domain.OperationAudit
	var err error
	s.lock.read(func() {
		for _, record := range s.data.Audits {
			var audit domain.OperationAudit
			if unmarshalErr := json.Unmarshal(record.Data, &audit); unmarshalErr != nil {
				err = unmarshalErr
				return
			}
			if audit.ShipmentID == shipmentID {
				out = append(out, audit)
			}
		}
	})
	sort.Slice(out, func(i, j int) bool {
		return out[i].OccurredAt.Before(out[j].OccurredAt)
	})
	return out, err
}
