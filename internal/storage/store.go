package storage

import (
	"context"
	"example.com/archiveweave/internal/domain"
)

type Repository interface {
	List(ctx context.Context) ([]domain.Artifact, error)
	Get(ctx context.Context, id string) (domain.Artifact, error)
	Save(ctx context.Context, artifact domain.Artifact) error
	Delete(ctx context.Context, id string) error
}
