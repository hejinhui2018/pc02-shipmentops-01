package store

import (
	"encoding/json"
	"fmt"
	"sort"

	"github.com/hejinhui2018/pc02-shipmentops-01/internal/domain"
)

func (s *Store) PutManifest(manifest domain.Manifest) error {
	if err := manifest.Validate(); err != nil {
		return err
	}
	var err error
	s.lock.write(func() {
		data, marshalErr := json.Marshal(manifest)
		if marshalErr != nil {
			err = marshalErr
			return
		}
		s.data.Manifests[manifest.ID] = manifestRecord{Data: data}
		err = s.saveLocked()
	})
	return err
}

func (s *Store) ListManifests() ([]domain.Manifest, error) {
	var out []domain.Manifest
	var err error
	s.lock.read(func() {
		out = make([]domain.Manifest, 0, len(s.data.Manifests))
		for _, record := range s.data.Manifests {
			var manifest domain.Manifest
			if unmarshalErr := json.Unmarshal(record.Data, &manifest); unmarshalErr != nil {
				err = unmarshalErr
				return
			}
			out = append(out, manifest)
		}
	})
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	return out, err
}

func (s *Store) Manifest(id string) (domain.Manifest, error) {
	var out domain.Manifest
	var err error
	s.lock.read(func() {
		record, ok := s.data.Manifests[id]
		if !ok {
			err = fmt.Errorf("manifest %s not found", id)
			return
		}
		err = json.Unmarshal(record.Data, &out)
	})
	return out, err
}
