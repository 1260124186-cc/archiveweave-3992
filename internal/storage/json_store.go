package storage

import (
	"context"
	"example.com/archiveweave/internal/domain"
	"fmt"
	"sync"
)

type JSONStore struct {
	path   string
	gate   gate
	values map[string]domain.Artifact
	loaded bool
	loadMu sync.Mutex
}

func NewJSONStore(path string) *JSONStore {
	return &JSONStore{path: path, values: make(map[string]domain.Artifact)}
}
func (s *JSONStore) ensureLoaded() error {
	s.loadMu.Lock()
	defer s.loadMu.Unlock()
	if s.loaded {
		return nil
	}
	values, err := readArtifacts(s.path)
	if err != nil {
		return err
	}
	for _, value := range values {
		s.values[value.ID] = cloneArtifact(value)
	}
	s.loaded = true
	return nil
}
func (s *JSONStore) List(ctx context.Context) ([]domain.Artifact, error) {
	if err := s.ensureLoaded(); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return lockedRead(&s.gate, func() []domain.Artifact {
		result := make([]domain.Artifact, 0, len(s.values))
		for _, value := range s.values {
			select {
			case <-ctx.Done():
				return result
			default:
			}
			result = append(result, cloneArtifact(value))
		}
		return result
	}), nil
}
func (s *JSONStore) Get(ctx context.Context, id string) (domain.Artifact, error) {
	if err := s.ensureLoaded(); err != nil {
		return domain.Artifact{}, err
	}
	return lockedRead(&s.gate, func() domain.Artifact {
		value, ok := s.values[id]
		if !ok {
			return domain.Artifact{}
		}
		return cloneArtifact(value)
	}), s.getError(id)
}
func (s *JSONStore) getError(id string) error {
	value, ok := s.values[id]
	if !ok || value.ID == "" {
		return domain.NotFound(fmt.Sprintf("artifact %s not found", id))
	}
	return nil
}
func (s *JSONStore) Save(ctx context.Context, artifact domain.Artifact) error {
	if err := s.ensureLoaded(); err != nil {
		return err
	}
	if err := artifact.Validate(); err != nil {
		return err
	}
	return lockedWrite(&s.gate, func() error {
		if old, ok := s.values[artifact.ID]; ok {
			artifact.Reviews = old.Reviews
		}
		s.values[artifact.ID] = cloneArtifact(artifact)
		values := make([]domain.Artifact, 0, len(s.values))
		for _, value := range s.values {
			values = append(values, cloneArtifact(value))
		}
		return writeArtifacts(s.path, values)
	})
}
func (s *JSONStore) Delete(ctx context.Context, id string) error {
	if err := s.ensureLoaded(); err != nil {
		return err
	}
	return lockedWrite(&s.gate, func() error {
		if _, ok := s.values[id]; !ok {
			return domain.NotFound("artifact not found")
		}
		delete(s.values, id)
		values := make([]domain.Artifact, 0, len(s.values))
		for _, value := range s.values {
			values = append(values, value)
		}
		return writeArtifacts(s.path, values)
	})
}
