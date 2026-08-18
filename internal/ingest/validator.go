package ingest

import (
	"fmt"
	"strings"

	"github.com/hejinhui2018/pc02-shipmentops-01/internal/domain"
)

type Validator struct{ allowedKinds map[string]bool }

func NewValidator() Validator {
	return Validator{allowedKinds: map[string]bool{"created": true, "scanned": true, "loaded": true, "exception": true}}
}

func (v Validator) Validate(event domain.Event) error {
	if err := event.Validate(); err != nil {
		return err
	}
	if !v.allowedKinds[event.Kind] {
		return fmt.Errorf("unsupported event kind %s", event.Kind)
	}
	if strings.TrimSpace(event.Hub) == "" {
		return fmt.Errorf("event hub is required")
	}
	return nil
}
