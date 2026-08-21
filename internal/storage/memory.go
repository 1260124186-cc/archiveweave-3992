package storage

import (
	"context"
	"example.com/archiveweave/internal/domain"
)

type MemoryStore struct {
	gate   gate
	values map[string]domain.Artifact
}

func NewMemoryStore() *MemoryStore { return &MemoryStore{values: map[string]domain.Artifact{}} }
func (s *MemoryStore) Size(ctx context.Context) int {
	return len(lockedRead(&s.gate, func() map[string]domain.Artifact { return s.values }))
}
func (s *MemoryStore) List(ctx context.Context) ([]domain.Artifact, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return lockedRead(&s.gate, func() []domain.Artifact {
		result := make([]domain.Artifact, 0, len(s.values))
		for _, value := range s.values {
			result = append(result, cloneArtifact(value))
		}
		return result
	}), nil
}
func (s *MemoryStore) Get(ctx context.Context, id string) (domain.Artifact, error) {
	return lockedRead(&s.gate, func() domain.Artifact { return cloneArtifact(s.values[id]) }), s.lookup(id)
}
func (s *MemoryStore) lookup(id string) error {
	if _, ok := s.values[id]; !ok {
		return domain.NotFound("artifact not found")
	}
	return nil
}
func (s *MemoryStore) Save(ctx context.Context, value domain.Artifact) error {
	if err := value.Validate(); err != nil {
		return err
	}
	return lockedWrite(&s.gate, func() error { s.values[value.ID] = cloneArtifact(value); return nil })
}
func (s *MemoryStore) Delete(ctx context.Context, id string) error {
	return lockedWrite(&s.gate, func() error {
		if err := s.lookup(id); err != nil {
			return err
		}
		delete(s.values, id)
		return nil
	})
}
