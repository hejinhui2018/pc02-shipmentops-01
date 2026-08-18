package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type snapshot struct {
	Shipments   map[string]shipmentRecord   `json:"shipments"`
	Events      map[string]eventRecord      `json:"events"`
	Checkpoints map[string]checkpointRecord `json:"checkpoints"`
	Manifests   map[string]manifestRecord   `json:"manifests"`
	Audits      map[string]auditRecord      `json:"audits"`
}

type shipmentRecord struct {
	Data []byte `json:"data"`
}

type eventRecord struct {
	Data []byte `json:"data"`
}

type checkpointRecord struct {
	Data []byte `json:"data"`
}

type manifestRecord struct {
	Data []byte `json:"data"`
}

type auditRecord struct {
	Data []byte `json:"data"`
}

func readSnapshot(path string) (snapshot, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return emptySnapshot(), nil
	}
	if err != nil {
		return snapshot{}, fmt.Errorf("read snapshot: %w", err)
	}
	var out snapshot
	if err := json.Unmarshal(data, &out); err != nil {
		return snapshot{}, fmt.Errorf("decode snapshot: %w", err)
	}
	out.ensureMaps()
	return out, nil
}

func writeSnapshot(path string, value snapshot) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return fmt.Errorf("encode snapshot: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".snapshot-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}

func emptySnapshot() snapshot {
	out := snapshot{}
	out.ensureMaps()
	return out
}

func (s *snapshot) ensureMaps() {
	if s.Shipments == nil {
		s.Shipments = map[string]shipmentRecord{}
	}
	if s.Events == nil {
		s.Events = map[string]eventRecord{}
	}
	if s.Checkpoints == nil {
		s.Checkpoints = map[string]checkpointRecord{}
	}
	if s.Manifests == nil {
		s.Manifests = map[string]manifestRecord{}
	}
	if s.Audits == nil {
		s.Audits = map[string]auditRecord{}
	}
}
