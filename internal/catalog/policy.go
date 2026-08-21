package catalog

import (
	"example.com/archiveweave/internal/domain"
	"strings"
)

type Policy struct {
	AllowInternal  bool
	MinimumSummary int
}

func DefaultPolicy() Policy { return Policy{MinimumSummary: 12} }
func (p Policy) CheckCreate(input domain.CreateArtifact) error {
	if len(strings.TrimSpace(input.Summary)) < p.MinimumSummary {
		return domain.Invalid("summary", "summary is too short")
	}
	return nil
}
func (p Policy) CanExpose(value domain.Artifact) bool {
	if value.Status == domain.Approved {
		return true
	}
	return p.AllowInternal
}
func (p Policy) Filter(values []domain.Artifact) []domain.Artifact {
	result := make([]domain.Artifact, 0, len(values))
	for _, value := range values {
		if p.CanExpose(value) {
			result = append(result, value)
		}
	}
	return result
}
func (p Policy) NormalizeKeyword(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}
