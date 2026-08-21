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
