package storage

import (
	"context"
	"testing"

	"example.com/archiveweave/internal/domain"
)

func TestIndependentStoresDoNotLoseEachOthersWrites(t *testing.T) {
	path := t.TempDir() + "/archive.json"
	first := NewJSONStore(path)
	second := NewJSONStore(path)
	if _, err := second.List(context.Background()); err != nil {
		t.Fatal(err)
	}
	a := domain.Artifact{ID: "a", Title: "Letter A", Summary: "A sufficiently detailed archival letter", Source: "Box A", Year: 1931, Tags: []domain.Tag{{Name: "history"}}, Status: domain.Draft}
	b := domain.Artifact{ID: "b", Title: "Letter B", Summary: "A sufficiently detailed archival letter", Source: "Box B", Year: 1932, Tags: []domain.Tag{{Name: "history"}}, Status: domain.Draft}
	if err := first.Save(context.Background(), a); err != nil {
		t.Fatal(err)
	}
	if err := second.Save(context.Background(), b); err != nil {
		t.Fatal(err)
	}
	loaded := NewJSONStore(path)
	values, err := loaded.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(values) != 2 {
		t.Fatalf("persisted artifact count = %d, want 2: %#v", len(values), values)
	}
}

func TestSingleStoreStillPersistsItsWrites(t *testing.T) {
	path := t.TempDir() + "/archive.json"
	store := NewJSONStore(path)
	value := domain.Artifact{ID: "one", Title: "Letter", Summary: "A sufficiently detailed archival letter", Source: "Box", Year: 1931, Tags: []domain.Tag{{Name: "history"}}, Status: domain.Draft}
	if err := store.Save(context.Background(), value); err != nil {
		t.Fatal(err)
	}
	loaded := NewJSONStore(path)
	got, err := loaded.Get(context.Background(), value.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != value.ID {
		t.Fatalf("loaded id = %q", got.ID)
	}
}
