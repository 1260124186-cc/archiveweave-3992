package catalog

import (
	"context"
	"example.com/archiveweave/internal/domain"
	"example.com/archiveweave/internal/storage"
	"testing"
)

func TestPublicSearchVisibility(t *testing.T) {
	service := NewService(storage.NewMemoryStore())
	draft, err := service.Create(context.Background(), domain.CreateArtifact{Title: "Draft", Summary: "A sufficiently detailed draft", Source: "Box", Year: 1931, Tags: []string{"maps"}})
	if err != nil {
		t.Fatal(err)
	}
	values, err := service.List(context.Background(), Query{})
	if err != nil {
		t.Fatal(err)
	}
	if len(values) != 0 {
		t.Fatalf("draft leaked into public search: %#v", values)
	}
	if _, err := service.Submit(context.Background(), draft.ID); err != nil {
		t.Fatal(err)
	}
}

func TestPersistentReview(t *testing.T) {
	path := t.TempDir() + "/archive.json"
	first := NewService(storage.NewJSONStore(path))
	value, err := first.Create(context.Background(), domain.CreateArtifact{Title: "Letter", Summary: "A sufficiently detailed letter", Source: "Box", Year: 1931, Tags: []string{"letters"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = first.Submit(context.Background(), value.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = first.Review(context.Background(), value.ID, "approve", "reviewer", ""); err != nil {
		t.Fatal(err)
	}
	second := NewService(storage.NewJSONStore(path))
	loaded, err := second.Get(context.Background(), value.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Status != domain.Approved || len(loaded.Reviews) != 1 {
		t.Fatalf("review was not persisted: %#v", loaded)
	}
}
