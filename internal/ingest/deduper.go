package ingest

import (
	"sync"

	"github.com/hejinhui2018/pc02-shipmentops-01/internal/domain"
)

type Deduper struct {
	mu   sync.Mutex
	seen map[string]domain.Event
}

func NewDeduper() *Deduper { return &Deduper{seen: make(map[string]domain.Event)} }

func (d *Deduper) Accept(event domain.Event) (domain.Event, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if old, ok := d.seen[event.ID]; ok {
		return old, false
	}
	d.seen[event.ID] = event
	return event, true
}

func (d *Deduper) Size() int { d.mu.Lock(); defer d.mu.Unlock(); return len(d.seen) }
