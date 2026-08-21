package catalog

import (
    "context"
    "errors"
    "testing"
    "time"

    "example.com/archiveweave/internal/domain"
    "example.com/archiveweave/internal/storage"
)

type cancellationIgnoringRepo struct{ storage.Repository }

func (r cancellationIgnoringRepo) Get(_ context.Context, id string) (domain.Artifact, error) {
    value, err := r.Repository.Get(context.Background(), id)
    if err != nil {
        return domain.Artifact{}, err
    }
    time.Sleep(25 * time.Millisecond)
    return value, nil
}

func TestExportArtifactHonorsCancellationAfterGetRegression(t *testing.T) {
    backing := storage.NewMemoryStore()
    service := NewService(cancellationIgnoringRepo{Repository: backing})
    value := domain.Artifact{ID: "approved", Title: "Letter", Summary: "A detailed archival letter", Source: "Box A", Year: 1932, Tags: []domain.Tag{{Name: "history"}}, Status: domain.Approved}
    if err := backing.Save(context.Background(), value); err != nil {
        t.Fatal(err)
    }
    ctx, cancel := context.WithCancel(context.Background())
    time.AfterFunc(5*time.Millisecond, cancel)
    defer cancel()
    if _, err := service.ExportArtifact(ctx, value.ID); !errors.Is(err, context.Canceled) {
        t.Fatalf("expected context.Canceled, got %v", err)
    }
}
