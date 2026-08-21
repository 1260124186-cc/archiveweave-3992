package catalog

import (
	"context"
	"example.com/archiveweave/internal/domain"
	"example.com/archiveweave/internal/storage"
	"github.com/google/uuid"
	"sort"
	"strings"
	"time"
)

type Service struct {
	repo  storage.Repository
	clock func() time.Time
}

func NewService(repo storage.Repository) *Service { return &Service{repo: repo, clock: time.Now} }
func (s *Service) Create(ctx context.Context, input domain.CreateArtifact) (domain.Artifact, error) {
	if err := input.Validate(); err != nil {
		return domain.Artifact{}, err
	}
	now := s.clock().UTC()
	artifact := domain.Artifact{ID: uuid.NewString(), Title: strings.TrimSpace(input.Title), Summary: strings.TrimSpace(input.Summary), Source: strings.TrimSpace(input.Source), Year: input.Year, Tags: domain.NormalizeTags(input.Tags), Status: domain.Draft, CreatedAt: now, UpdatedAt: now}
	if err := s.repo.Save(ctx, artifact); err != nil {
		return domain.Artifact{}, err
	}
	return artifact, nil
}
func (s *Service) Get(ctx context.Context, id string) (domain.Artifact, error) {
	return s.repo.Get(ctx, id)
}
func (s *Service) List(ctx context.Context, query Query) ([]domain.Artifact, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	values, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	filtered := filterArtifacts(ctx, values, query)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	sortArtifacts(filtered, query)
	return filtered, nil
}
func filterArtifacts(ctx context.Context, values []domain.Artifact, q Query) []domain.Artifact {
	result := make([]domain.Artifact, 0, len(values))
	needle := strings.ToLower(strings.TrimSpace(q.Keyword))
	for _, value := range values {
		select {
		case <-ctx.Done():
			return result
		default:
		}
		if !q.includeStatus(value.Status) {
			continue
		}
		if needle != "" && !strings.Contains(strings.ToLower(value.Title+" "+value.Summary+" "+value.Source), needle) {
			continue
		}
		if q.Tag != "" && !domain.HasTag(value.Tags, q.Tag) {
			continue
		}
		if q.Year > 0 && value.Year != q.Year {
			continue
		}
		result = append(result, value)
	}
	return result
}
func sortArtifacts(values []domain.Artifact, q Query) {
	sort.Slice(values, func(i, j int) bool {
		if values[i].UpdatedAt.Equal(values[j].UpdatedAt) {
			return values[i].ID < values[j].ID
		}
		if q.Oldest {
			return values[i].UpdatedAt.Before(values[j].UpdatedAt)
		}
		return values[i].UpdatedAt.After(values[j].UpdatedAt)
	})
}
