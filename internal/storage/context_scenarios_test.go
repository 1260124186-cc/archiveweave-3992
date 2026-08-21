package storage

import (
	"context"
	"example.com/archiveweave/internal/domain"
	"testing"
)

func TestListHonorsCanceledContext(t *testing.T) {
	store := NewMemoryStore()
	value := domain.Artifact{ID: "one", Title: "One", Summary: "A sufficiently detailed record", Source: "Box", Year: 1931, Tags: []domain.Tag{{Name: "maps"}}, Status: domain.Draft}
	if err := store.Save(context.Background(), value); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := store.List(ctx); err == nil {
		t.Fatal("expected context cancellation")
	}
}

// 单条取用同样要响应取消信号，避免已放弃的查询仍返回数据。
func TestGetHonorsCanceledContext(t *testing.T) {
	value := domain.Artifact{ID: "one", Title: "One", Summary: "A sufficiently detailed record", Source: "Box", Year: 1931, Tags: []domain.Tag{{Name: "maps"}}, Status: domain.Draft}
	stores := []struct {
		name  string
		store Repository
	}{
		{"memory", NewMemoryStore()},
		{"json", NewJSONStore(t.TempDir() + "/archive.json")},
	}
	for _, item := range stores {
		t.Run(item.name, func(t *testing.T) {
			if err := item.store.Save(context.Background(), value); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			if _, err := item.store.Get(ctx, value.ID); err == nil {
				t.Fatalf("%s: expected context cancellation", item.name)
			}
		})
	}
}
