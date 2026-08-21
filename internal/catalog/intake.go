package catalog

import (
	"context"
	"example.com/archiveweave/internal/domain"
	"strings"
	"time"
)

func (s *Service) Submit(ctx context.Context, id string) (domain.Artifact, error) {
	artifact, err := s.repo.Get(ctx, id)
	if err != nil {
		return domain.Artifact{}, err
	}
	if !artifact.CanSubmit() {
		return domain.Artifact{}, domain.State("artifact is not complete enough for review")
	}
	artifact.Status = domain.PendingReview
	artifact.Reviews = nil
	artifact.UpdatedAt = s.clock().UTC()
	if err := s.repo.Save(ctx, artifact); err != nil {
		return domain.Artifact{}, err
	}
	return artifact, nil
}
func (s *Service) UpdateMetadata(ctx context.Context, id, title, summary, source string, year int, tags []string) (domain.Artifact, error) {
	artifact, err := s.repo.Get(ctx, id)
	if err != nil {
		return domain.Artifact{}, err
	}
	if artifact.Status != domain.Draft {
		return domain.Artifact{}, domain.State("only drafts can be edited")
	}
	input := domain.CreateArtifact{Title: title, Summary: summary, Source: source, Year: year, Tags: tags}
	if err := input.Validate(); err != nil {
		return domain.Artifact{}, err
	}
	artifact.Title = strings.TrimSpace(title)
	artifact.Summary = strings.TrimSpace(summary)
	artifact.Source = strings.TrimSpace(source)
	artifact.Year = year
	artifact.Tags = domain.NormalizeTags(tags)
	artifact.UpdatedAt = s.clock().UTC()
	if err := s.repo.Save(ctx, artifact); err != nil {
		return domain.Artifact{}, err
	}
	return artifact, nil
}
func touchAt(value domain.Artifact, now time.Time) domain.Artifact {
	value.UpdatedAt = now
	return value
}
