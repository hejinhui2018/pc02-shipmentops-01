package store

import "sync"

type lockSet struct {
	mu sync.RWMutex
}

func (l *lockSet) read(fn func()) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	fn()
}

func (l *lockSet) write(fn func()) {
	l.mu.Lock()
	defer l.mu.Unlock()
	fn()
}
