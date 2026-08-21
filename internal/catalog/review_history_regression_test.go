package catalog

import (
	"context"
	"testing"

	"example.com/archiveweave/internal/domain"
	"example.com/archiveweave/internal/storage"
)

func TestResubmissionKeepsReviewHistory(t *testing.T) {
	service := NewService(storage.NewMemoryStore())
	value, err := service.Create(context.Background(), domain.CreateArtifact{Title: "Letter", Summary: "A sufficiently detailed archival letter", Source: "Box", Year: 1931, Tags: []string{"history"}})
	if err != nil {
		t.Fatal(err)
	}
	value, err = service.Submit(context.Background(), value.ID)
	if err != nil {
		t.Fatal(err)
	}
	value, err = service.Review(context.Background(), value.ID, "return", "reviewer-a", "Please add the missing date")
	if err != nil {
		t.Fatal(err)
	}
	value, err = service.Submit(context.Background(), value.ID)
	if err != nil {
		t.Fatal(err)
	}
	value, err = service.Review(context.Background(), value.ID, "approve", "reviewer-b", "")
	if err != nil {
		t.Fatal(err)
	}
	if value.Status != domain.Approved || len(value.Reviews) != 2 {
		t.Fatalf("status/history = %s/%d: %#v", value.Status, len(value.Reviews), value.Reviews)
	}
}

func TestReturnedArtifactCanStillBeResubmitted(t *testing.T) {
	service := NewService(storage.NewMemoryStore())
	value, _ := service.Create(context.Background(), domain.CreateArtifact{Title: "Diary", Summary: "A sufficiently detailed archival diary", Source: "Box", Year: 1932, Tags: []string{"diary"}})
	value, _ = service.Submit(context.Background(), value.ID)
	value, _ = service.Review(context.Background(), value.ID, "return", "reviewer", "Please add the missing date")
	if value.Status != domain.Draft {
		t.Fatalf("returned status = %s", value.Status)
	}
	if _, err := service.Submit(context.Background(), value.ID); err != nil {
		t.Fatal(err)
	}
}
