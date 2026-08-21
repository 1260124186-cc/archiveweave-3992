package catalog

import (
	"context"
	"encoding/json"
	"example.com/archiveweave/internal/domain"
	"time"
)

type Collection struct {
	GeneratedAt time.Time         `json:"generated_at"`
	Query       string            `json:"query"`
	Count       int               `json:"count"`
	Artifacts   []domain.Artifact `json:"artifacts"`
}

func (s *Service) Export(ctx context.Context, q Query) (Collection, error) {
	if err := ctx.Err(); err != nil {
		return Collection{}, err
	}
	values, err := s.List(ctx, q)
	if err != nil {
		return Collection{}, err
	}
	for i := range values {
		values[i].Reviews = nil
	}
	return Collection{GeneratedAt: s.clock().UTC(), Query: QueryDescription(q), Count: len(values), Artifacts: values}, nil
}
func (s *Service) ExportArtifact(ctx context.Context, id string) ([]byte, error) {
	value, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if !value.IsPublic() {
		return nil, domain.State("only approved artifacts can be exported")
	}
	value.Reviews = nil
	return json.MarshalIndent(value, "", "  ")
}
func EncodeCollection(value Collection) ([]byte, error) { return json.MarshalIndent(value, "", "  ") }
