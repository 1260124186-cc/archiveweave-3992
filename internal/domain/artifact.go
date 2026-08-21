package domain

import (
	"strings"
	"time"
)

type Status string

const (
	Draft         Status = "draft"
	PendingReview Status = "pending_review"
	Approved      Status = "approved"
)

type Artifact struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Summary   string    `json:"summary"`
	Source    string    `json:"source"`
	Year      int       `json:"year"`
	Tags      []Tag     `json:"tags"`
	Status    Status    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Reviews   []Review  `json:"reviews,omitempty"`
}
type CreateArtifact struct {
	Title   string   `json:"title"`
	Summary string   `json:"summary"`
	Source  string   `json:"source"`
	Year    int      `json:"year"`
	Tags    []string `json:"tags"`
}

func (a CreateArtifact) Validate() error {
	if strings.TrimSpace(a.Title) == "" {
		return Invalid("title", "title is required")
	}
	if strings.TrimSpace(a.Summary) == "" {
		return Invalid("summary", "summary is required")
	}
	if strings.TrimSpace(a.Source) == "" {
		return Invalid("source", "source is required")
	}
	if a.Year < 1000 || a.Year > time.Now().Year() {
		return Invalid("year", "year is outside supported range")
	}
	if len(NormalizeTags(a.Tags)) == 0 {
		return Invalid("tags", "at least one tag is required")
	}
	return nil
}
func (a Artifact) Validate() error {
	if strings.TrimSpace(a.ID) == "" {
		return Invalid("id", "id is required")
	}
	if strings.TrimSpace(a.Title) == "" {
		return Invalid("title", "title is required")
	}
	if len(a.Tags) == 0 {
		return Invalid("tags", "at least one tag is required")
	}
	if a.Status != Draft && a.Status != PendingReview && a.Status != Approved {
		return Invalid("status", "unknown status")
	}
	return nil
}
func (a Artifact) CanSubmit() bool {
	return a.Status == Draft && strings.TrimSpace(a.Title) != "" && strings.TrimSpace(a.Summary) != "" && strings.TrimSpace(a.Source) != "" && len(a.Tags) > 0
}
func (a Artifact) CanReview() bool                  { return a.Status == PendingReview }
func (a Artifact) IsPublic() bool                   { return a.Status == Approved }
func (a Artifact) Touch(now time.Time) Artifact     { a.UpdatedAt = now; return a }
func (a Artifact) AddReview(review Review) Artifact { a.Reviews = append(a.Reviews, review); return a }
