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
func (s *MemoryStore) List(ctx context.Context) ([]domain.Artifact, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return lockedRead(&s.gate, func() []domain.Artifact {
		result := make([]domain.Artifact, 0, len(s.values))
		for _, value := range s.values {
			select {
			case <-ctx.Done():
				// 客户端取消时中断遍历并返回错误，避免已撤销的请求继续整理档案。
				return nil
			default:
			}
			result = append(result, cloneArtifact(value))
		}
		return result
	}), ctx.Err()
}
func (s *MemoryStore) Get(ctx context.Context, id string) (domain.Artifact, error) {
	if err := ctx.Err(); err != nil {
		return domain.Artifact{}, err
	}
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
