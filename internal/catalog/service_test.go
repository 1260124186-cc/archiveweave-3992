package catalog

import (
	"context"
	"example.com/archiveweave/internal/domain"
	"example.com/archiveweave/internal/storage"
	"testing"
)

func TestLifecycle(t *testing.T) {
	service := NewService(storage.NewMemoryStore())
	value, err := service.Create(context.Background(), domain.CreateArtifact{Title: "Letter", Summary: "A detailed archival letter", Source: "Box A", Year: 1932, Tags: []string{"History"}})
	if err != nil {
		t.Fatal(err)
	}
	value, err = service.Submit(context.Background(), value.ID)
	if err != nil || value.Status != domain.PendingReview {
		t.Fatalf("submit: %v %#v", err, value)
	}
	value, err = service.Review(context.Background(), value.ID, "approve", "reviewer", "")
	if err != nil || value.Status != domain.Approved {
		t.Fatalf("review: %v %#v", err, value)
	}
	result, err := service.List(context.Background(), Query{})
	if err != nil || len(result) != 1 {
		t.Fatalf("list: %v %#v", err, result)
	}
}
func TestReturnNeedsNote(t *testing.T) {
	service := NewService(storage.NewMemoryStore())
	v, _ := service.Create(context.Background(), domain.CreateArtifact{Title: "Letter", Summary: "A detailed archival letter", Source: "Box A", Year: 1932, Tags: []string{"History"}})
	v, _ = service.Submit(context.Background(), v.ID)
	if _, err := service.Review(context.Background(), v.ID, "return", "reviewer", ""); err == nil {
		t.Fatal("expected note error")
	}
}
