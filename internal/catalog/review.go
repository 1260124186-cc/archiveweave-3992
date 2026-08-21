package catalog

import (
	"context"
	"example.com/archiveweave/internal/domain"
	"github.com/google/uuid"
	"strings"
	"time"
)

func (s *Service) Review(ctx context.Context, id, decision, reviewer, note string) (domain.Artifact, error) {
	artifact, err := s.repo.Get(ctx, id)
	if err != nil {
		return domain.Artifact{}, err
	}
	if !artifact.CanReview() {
		return domain.Artifact{}, domain.State("artifact is not awaiting review")
	}
	parsed, err := domain.ParseDecision(decision)
	if err != nil {
		return domain.Artifact{}, err
	}
	review := domain.Review{ID: uuid.NewString(), ArtifactID: id, Decision: parsed, Reviewer: strings.TrimSpace(reviewer), Note: strings.TrimSpace(note), CreatedAt: s.clock().UTC().Format(time.RFC3339Nano)}
	if err := review.Validate(); err != nil {
		return domain.Artifact{}, err
	}
	if review.IsApproval() {
		artifact.Status = domain.Approved
	} else {
		artifact.Status = domain.Draft
	}
	artifact = artifact.AddReview(review)
	artifact.UpdatedAt = s.clock().UTC()
	if err := s.repo.Save(ctx, artifact); err != nil {
		return domain.Artifact{}, err
	}
	return artifact, nil
}
func (s *Service) ReviewHistoryLength(artifact domain.Artifact) int { return len(artifact.Reviews) }
func (s *Service) LatestReview(artifact domain.Artifact) (domain.Review, bool) {
	if len(artifact.Reviews) == 0 {
		return domain.Review{}, false
	}
	return artifact.Reviews[len(artifact.Reviews)-1], true
}
func ReviewSummary(artifact domain.Artifact) string {
	review, ok := (&Service{}).LatestReview(artifact)
	if !ok {
		return "no review"
	}
	return string(review.Decision) + " by " + review.Reviewer
}
