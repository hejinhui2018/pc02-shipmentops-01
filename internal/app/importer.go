package app

import (
	"strings"

	"github.com/hejinhui2018/pc02-shipmentops-01/internal/domain"
	"github.com/hejinhui2018/pc02-shipmentops-01/internal/ingest"
)

func (s *Service) ImportEvents(raw string) (domain.ImportReceipt, error) {
	reader := ingest.NewReader()
	events, err := reader.ReadAll(strings.NewReader(raw))
	if err != nil {
		return domain.ImportReceipt{}, err
	}
	if len(events) > s.maxBatch {
		return domain.ImportReceipt{}, ErrBatchTooLarge{Count: len(events), Limit: s.maxBatch}
	}
	receipt := domain.ImportReceipt{}
	for _, event := range events {
		if err := s.store.PutEvent(event); err != nil {
			receipt.Rejected++
			receipt.Warnings = append(receipt.Warnings, err.Error())
			continue
		}
		receipt.Accepted++
	}
	return receipt, nil
}

type ErrBatchTooLarge struct {
	Count int
	Limit int
}

func (e ErrBatchTooLarge) Error() string {
	return "event batch exceeds configured limit"
}
