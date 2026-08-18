package ingest

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"

	"github.com/hejinhui2018/pc02-shipmentops-01/internal/domain"
)

type Reader struct {
	validator Validator
	deduper   *Deduper
}

func NewReader() *Reader { return &Reader{validator: NewValidator(), deduper: NewDeduper()} }

func (r *Reader) ReadAll(input io.Reader) ([]domain.Event, error) {
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 1024), 1024*1024)
	var events []domain.Event
	line := 0
	for scanner.Scan() {
		line++
		var event domain.Event
		if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		if err := r.validator.Validate(event); err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		if accepted, ok := r.deduper.Accept(event); ok {
			events = append(events, accepted)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return events, nil
}
