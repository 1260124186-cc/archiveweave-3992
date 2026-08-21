package catalog

import (
	"context"
	"sync"
	"testing"

	"example.com/archiveweave/internal/domain"
	"example.com/archiveweave/internal/storage"
)

type synchronizedRepo struct {
	storage.Repository
	enabled bool
	arrived chan struct{}
	release chan struct{}
}

func (r *synchronizedRepo) Get(ctx context.Context, id string) (domain.Artifact, error) {
	value, err := r.Repository.Get(ctx, id)
	if err == nil && r.enabled {
		r.arrived <- struct{}{}
		<-r.release
	}
	return value, err
}

func TestConcurrentReviewsKeepBothHistory(t *testing.T) {
	backing := storage.NewMemoryStore()
	repo := &synchronizedRepo{Repository: backing, arrived: make(chan struct{}, 2), release: make(chan struct{})}
	service := NewService(repo)
	value, err := service.Create(context.Background(), domain.CreateArtifact{Title: "Letter", Summary: "A sufficiently detailed archival letter", Source: "Box", Year: 1931, Tags: []string{"history"}})
	if err != nil {
		t.Fatal(err)
	}
	value, _ = service.Submit(context.Background(), value.ID)
	repo.enabled = true
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for _, reviewer := range []string{"reviewer-a", "reviewer-b"} {
		wg.Add(1)
		go func(name string) {
			defer wg.Done()
			_, err := service.Review(context.Background(), value.ID, "approve", name, "")
			errs <- err
		}(reviewer)
	}
	<-repo.arrived
	<-repo.arrived
	close(repo.release)
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	loaded, err := backing.Get(context.Background(), value.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Reviews) != 2 {
		t.Fatalf("review history length = %d, want 2: %#v", len(loaded.Reviews), loaded.Reviews)
	}
}

func TestSequentialReviewsRemainValid(t *testing.T) {
	service := NewService(storage.NewMemoryStore())
	value, _ := service.Create(context.Background(), domain.CreateArtifact{Title: "Diary", Summary: "A sufficiently detailed archival diary", Source: "Box", Year: 1932, Tags: []string{"diary"}})
	value, _ = service.Submit(context.Background(), value.ID)
	if _, err := service.Review(context.Background(), value.ID, "approve", "reviewer", ""); err != nil {
		t.Fatal(err)
	}
}
