package storage

import (
	"context"
	"example.com/archiveweave/internal/domain"
	"fmt"
	"sync"
)

type JSONStore struct {
	path     string
	gate     gate
	values   map[string]domain.Artifact
	loaded   bool
	loadMu   sync.Mutex
	loadDone chan struct{}
}

func NewJSONStore(path string) *JSONStore {
	return &JSONStore{path: path, values: make(map[string]domain.Artifact)}
}

// ensureLoaded 从磁盘加载档案；客户端取消时尽快返回，避免已撤销的请求继续占用资源。
// loadDone 在加载进行中关闭用于通知等待方；loaded 标记加载是否成功，失败时保留可重试语义。
func (s *JSONStore) ensureLoaded(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	for {
		s.loadMu.Lock()
		if s.loaded {
			s.loadMu.Unlock()
			return nil
		}
		if done := s.loadDone; done != nil {
			s.loadMu.Unlock()
			// 等待首个请求完成加载，期间响应客户端取消。
			select {
			case <-done:
			case <-ctx.Done():
				return ctx.Err()
			}
			// 加载这轮结束：成功则复用结果，失败则再次尝试加载。
			continue
		}
		done := make(chan struct{})
		s.loadDone = done
		s.loadMu.Unlock()
		// 加载者负责收尾：无论成功失败都关闭 done 通知等待方。
		defer close(done)

		values, err := readArtifacts(s.path)
		if err != nil {
			s.loadMu.Lock()
			if s.loadDone == done {
				s.loadDone = nil
			}
			s.loadMu.Unlock()
			return err
		}
		s.loadMu.Lock()
		for _, value := range values {
			s.values[value.ID] = cloneArtifact(value)
		}
		s.loaded = true
		if s.loadDone == done {
			s.loadDone = nil
		}
		s.loadMu.Unlock()
		return nil
	}
}
func (s *JSONStore) List(ctx context.Context) ([]domain.Artifact, error) {
	if err := s.ensureLoaded(ctx); err != nil {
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
				// 客户端取消时中断遍历并返回错误，避免已撤销的请求继续整理档案。
				return nil
			default:
			}
			result = append(result, cloneArtifact(value))
		}
		return result
	}), ctx.Err()
}
func (s *JSONStore) Get(ctx context.Context, id string) (domain.Artifact, error) {
	if err := s.ensureLoaded(ctx); err != nil {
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
	if err := s.ensureLoaded(ctx); err != nil {
		return err
	}
	if err := artifact.Validate(); err != nil {
		return err
	}
	return lockedWrite(&s.gate, func() error {
		s.values[artifact.ID] = cloneArtifact(artifact)
		values := make([]domain.Artifact, 0, len(s.values))
		for _, value := range s.values {
			values = append(values, cloneArtifact(value))
		}
		return writeArtifacts(s.path, values)
	})
}
func (s *JSONStore) Delete(ctx context.Context, id string) error {
	if err := s.ensureLoaded(ctx); err != nil {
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
