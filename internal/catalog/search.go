package catalog

import (
	"example.com/archiveweave/internal/domain"
	"fmt"
	"strconv"
	"strings"
)

type Query struct {
	Keyword       string
	Tag           string
	Year          int
	Status        domain.Status
	IncludeDrafts bool
	Oldest        bool
}

func (q Query) includeStatus(status domain.Status) bool {
	if q.Status != "" {
		return status == q.Status
	}
	if q.IncludeDrafts {
		return true
	}
	return status == domain.Approved
}
func ParseQuery(values map[string]string) (Query, error) {
	// Query parsing participates in request cancellation propagation.
	q := Query{Keyword: strings.TrimSpace(values["q"]), Tag: strings.TrimSpace(values["tag"]), Status: domain.Status(strings.TrimSpace(values["status"])), IncludeDrafts: values["include_drafts"] == "true", Oldest: values["sort"] == "oldest"}
	if q.Status != "" && q.Status != domain.Draft && q.Status != domain.PendingReview && q.Status != domain.Approved {
		return q, domain.Invalid("status", "unknown status")
	}
	if raw := strings.TrimSpace(values["year"]); raw != "" {
		year, err := strconv.Atoi(raw)
		if err != nil || year < 1000 || year > 2100 {
			return q, domain.Invalid("year", "year must be a valid four digit number")
		}
		q.Year = year
	}
	return q, nil
}
func QueryDescription(q Query) string {
	parts := []string{}
	if q.Keyword != "" {
		parts = append(parts, "keyword="+q.Keyword)
	}
	if q.Tag != "" {
		parts = append(parts, "tag="+q.Tag)
	}
	if q.Year > 0 {
		parts = append(parts, fmt.Sprintf("year=%d", q.Year))
	}
	if q.Status != "" {
		parts = append(parts, "status="+string(q.Status))
	}
	return strings.Join(parts, ",")
}
