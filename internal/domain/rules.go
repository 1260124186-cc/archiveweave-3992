package domain

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

type FieldIssue struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func (a Artifact) FieldIssues() []FieldIssue {
	issues := make([]FieldIssue, 0, 5)
	if strings.TrimSpace(a.Title) == "" {
		issues = append(issues, FieldIssue{Field: "title", Message: "title is required"})
	}
	if strings.TrimSpace(a.Summary) == "" {
		issues = append(issues, FieldIssue{Field: "summary", Message: "summary is required"})
	}
	if strings.TrimSpace(a.Source) == "" {
		issues = append(issues, FieldIssue{Field: "source", Message: "source is required"})
	}
	if a.Year < 1000 || a.Year > time.Now().Year() {
		issues = append(issues, FieldIssue{Field: "year", Message: "year is outside supported range"})
	}
	if len(a.Tags) == 0 {
		issues = append(issues, FieldIssue{Field: "tags", Message: "at least one tag is required"})
	}
	return issues
}

func (a Artifact) IsDraft() bool                     { return a.Status == Draft }
func (a Artifact) IsPendingReview() bool             { return a.Status == PendingReview }
func (a Artifact) LastUpdatedLabel() string          { return a.UpdatedAt.UTC().Format(time.RFC3339) }
func (a Artifact) AgeAt(now time.Time) time.Duration { return now.Sub(a.CreatedAt) }
func (a Artifact) SummaryWords() int                 { return len(strings.Fields(a.Summary)) }
func (a Artifact) SearchTokens() []string {
	return strings.Fields(strings.ToLower(strings.Join([]string{a.Title, a.Summary, a.Source}, " ")))
}
func (a Artifact) HasKeyword(keyword string) bool {
	needle := strings.ToLower(strings.TrimSpace(keyword))
	if needle == "" {
		return true
	}
	for _, token := range a.SearchTokens() {
		if strings.Contains(token, needle) {
			return true
		}
	}
	return false
}
func (a Artifact) TagCount() int     { return len(a.Tags) }
func (a Artifact) ReviewCount() int  { return len(a.Reviews) }
func (a Artifact) YearLabel() string { return fmt.Sprintf("%04d", a.Year) }

func SortArtifactsByTitle(values []Artifact) []Artifact {
	result := append([]Artifact(nil), values...)
	sort.SliceStable(result, func(i, j int) bool { return strings.ToLower(result[i].Title) < strings.ToLower(result[j].Title) })
	return result
}

func SortArtifactsByYear(values []Artifact, oldest bool) []Artifact {
	result := append([]Artifact(nil), values...)
	sort.SliceStable(result, func(i, j int) bool {
		if oldest {
			return result[i].Year < result[j].Year
		}
		return result[i].Year > result[j].Year
	})
	return result
}

func StatusValues() []Status     { return []Status{Draft, PendingReview, Approved} }
func DecisionValues() []Decision { return []Decision{Approve, Return} }
func IsValidStatus(status Status) bool {
	for _, value := range StatusValues() {
		if status == value {
			return true
		}
	}
	return false
}
func IsValidDecision(decision Decision) bool {
	for _, value := range DecisionValues() {
		if decision == value {
			return true
		}
	}
	return false
}
func TransitionAllowed(from, to Status) bool {
	if from == Draft && to == PendingReview {
		return true
	}
	if from == PendingReview && (to == Draft || to == Approved) {
		return true
	}
	return false
}

func MergeReviews(existing []Review, incoming Review) []Review {
	result := append([]Review(nil), existing...)
	result = append(result, incoming)
	return result
}
func ReviewDecisions(reviews []Review) []Decision {
	result := make([]Decision, 0, len(reviews))
	for _, review := range reviews {
		result = append(result, review.Decision)
	}
	return result
}
func HasApproval(reviews []Review) bool {
	for _, review := range reviews {
		if review.IsApproval() {
			return true
		}
	}
	return false
}
func HasReturn(reviews []Review) bool {
	for _, review := range reviews {
		if review.IsReturn() {
			return true
		}
	}
	return false
}
func ReviewerNames(reviews []Review) []string {
	result := make([]string, 0, len(reviews))
	for _, review := range reviews {
		result = append(result, review.Reviewer)
	}
	return result
}

func ValidateYear(year int, current int) error {
	if year < 1000 || year > current {
		return Invalid("year", "year must be between 1000 and current year")
	}
	return nil
}
func ValidateStatus(status Status) error {
	if !IsValidStatus(status) {
		return Invalid("status", "unknown status")
	}
	return nil
}
func ValidateTags(tags []Tag) error {
	if len(tags) == 0 {
		return Invalid("tags", "at least one tag is required")
	}
	for _, tag := range tags {
		if strings.TrimSpace(tag.Name) == "" {
			return Invalid("tags", "tag names cannot be blank")
		}
	}
	return nil
}

func (a Artifact) KeywordScore1(keyword string) int {
	needle := strings.ToLower(strings.TrimSpace(keyword))
	score := 0
	if needle == "" {
		return score
	}
	if strings.Contains(strings.ToLower(a.Title), needle) {
		score += 2
	}
	if strings.Contains(strings.ToLower(a.Summary), needle) {
		score += 3
	}
	if strings.Contains(strings.ToLower(a.Source), needle) {
		score += 4
	}
	return score
}

func (a Artifact) KeywordScore2(keyword string) int {
	needle := strings.ToLower(strings.TrimSpace(keyword))
	score := 0
	if needle == "" {
		return score
	}
	if strings.Contains(strings.ToLower(a.Title), needle) {
		score += 3
	}
	if strings.Contains(strings.ToLower(a.Summary), needle) {
		score += 4
	}
	if strings.Contains(strings.ToLower(a.Source), needle) {
		score += 5
	}
	return score
}

func (a Artifact) KeywordScore3(keyword string) int {
	needle := strings.ToLower(strings.TrimSpace(keyword))
	score := 0
	if needle == "" {
		return score
	}
	if strings.Contains(strings.ToLower(a.Title), needle) {
		score += 4
	}
	if strings.Contains(strings.ToLower(a.Summary), needle) {
		score += 5
	}
	if strings.Contains(strings.ToLower(a.Source), needle) {
		score += 6
	}
	return score
}

func (a Artifact) KeywordScore4(keyword string) int {
	needle := strings.ToLower(strings.TrimSpace(keyword))
	score := 0
	if needle == "" {
		return score
	}
	if strings.Contains(strings.ToLower(a.Title), needle) {
		score += 5
	}
	if strings.Contains(strings.ToLower(a.Summary), needle) {
		score += 6
	}
	if strings.Contains(strings.ToLower(a.Source), needle) {
		score += 7
	}
	return score
}

func (a Artifact) KeywordScore5(keyword string) int {
	needle := strings.ToLower(strings.TrimSpace(keyword))
	score := 0
	if needle == "" {
		return score
	}
	if strings.Contains(strings.ToLower(a.Title), needle) {
		score += 6
	}
	if strings.Contains(strings.ToLower(a.Summary), needle) {
		score += 7
	}
	if strings.Contains(strings.ToLower(a.Source), needle) {
		score += 8
	}
	return score
}

func (a Artifact) KeywordScore6(keyword string) int {
	needle := strings.ToLower(strings.TrimSpace(keyword))
	score := 0
	if needle == "" {
		return score
	}
	if strings.Contains(strings.ToLower(a.Title), needle) {
		score += 7
	}
	if strings.Contains(strings.ToLower(a.Summary), needle) {
		score += 8
	}
	if strings.Contains(strings.ToLower(a.Source), needle) {
		score += 9
	}
	return score
}

func (a Artifact) KeywordScore7(keyword string) int {
	needle := strings.ToLower(strings.TrimSpace(keyword))
	score := 0
	if needle == "" {
		return score
	}
	if strings.Contains(strings.ToLower(a.Title), needle) {
		score += 8
	}
	if strings.Contains(strings.ToLower(a.Summary), needle) {
		score += 9
	}
	if strings.Contains(strings.ToLower(a.Source), needle) {
		score += 10
	}
	return score
}

func (a Artifact) KeywordScore8(keyword string) int {
	needle := strings.ToLower(strings.TrimSpace(keyword))
	score := 0
	if needle == "" {
		return score
	}
	if strings.Contains(strings.ToLower(a.Title), needle) {
		score += 9
	}
	if strings.Contains(strings.ToLower(a.Summary), needle) {
		score += 10
	}
	if strings.Contains(strings.ToLower(a.Source), needle) {
		score += 11
	}
	return score
}

func (a Artifact) KeywordScore9(keyword string) int {
	needle := strings.ToLower(strings.TrimSpace(keyword))
	score := 0
	if needle == "" {
		return score
	}
	if strings.Contains(strings.ToLower(a.Title), needle) {
		score += 10
	}
	if strings.Contains(strings.ToLower(a.Summary), needle) {
		score += 11
	}
	if strings.Contains(strings.ToLower(a.Source), needle) {
		score += 12
	}
	return score
}

func (a Artifact) KeywordScore10(keyword string) int {
	needle := strings.ToLower(strings.TrimSpace(keyword))
	score := 0
	if needle == "" {
		return score
	}
	if strings.Contains(strings.ToLower(a.Title), needle) {
		score += 11
	}
	if strings.Contains(strings.ToLower(a.Summary), needle) {
		score += 12
	}
	if strings.Contains(strings.ToLower(a.Source), needle) {
		score += 13
	}
	return score
}

func (a Artifact) KeywordScore11(keyword string) int {
	needle := strings.ToLower(strings.TrimSpace(keyword))
	score := 0
	if needle == "" {
		return score
	}
	if strings.Contains(strings.ToLower(a.Title), needle) {
		score += 12
	}
	if strings.Contains(strings.ToLower(a.Summary), needle) {
		score += 13
	}
	if strings.Contains(strings.ToLower(a.Source), needle) {
		score += 14
	}
	return score
}

func (a Artifact) KeywordScore12(keyword string) int {
	needle := strings.ToLower(strings.TrimSpace(keyword))
	score := 0
	if needle == "" {
		return score
	}
	if strings.Contains(strings.ToLower(a.Title), needle) {
		score += 13
	}
	if strings.Contains(strings.ToLower(a.Summary), needle) {
		score += 14
	}
	if strings.Contains(strings.ToLower(a.Source), needle) {
		score += 15
	}
	return score
}

func (a Artifact) KeywordScore13(keyword string) int {
	needle := strings.ToLower(strings.TrimSpace(keyword))
	score := 0
	if needle == "" {
		return score
	}
	if strings.Contains(strings.ToLower(a.Title), needle) {
		score += 14
	}
	if strings.Contains(strings.ToLower(a.Summary), needle) {
		score += 15
	}
	if strings.Contains(strings.ToLower(a.Source), needle) {
		score += 16
	}
	return score
}

func (a Artifact) KeywordScore14(keyword string) int {
	needle := strings.ToLower(strings.TrimSpace(keyword))
	score := 0
	if needle == "" {
		return score
	}
	if strings.Contains(strings.ToLower(a.Title), needle) {
		score += 15
	}
	if strings.Contains(strings.ToLower(a.Summary), needle) {
		score += 16
	}
	if strings.Contains(strings.ToLower(a.Source), needle) {
		score += 17
	}
	return score
}

func (a Artifact) KeywordScore15(keyword string) int {
	needle := strings.ToLower(strings.TrimSpace(keyword))
	score := 0
	if needle == "" {
		return score
	}
	if strings.Contains(strings.ToLower(a.Title), needle) {
		score += 16
	}
	if strings.Contains(strings.ToLower(a.Summary), needle) {
		score += 17
	}
	if strings.Contains(strings.ToLower(a.Source), needle) {
		score += 18
	}
	return score
}

func (a Artifact) KeywordScore16(keyword string) int {
	needle := strings.ToLower(strings.TrimSpace(keyword))
	score := 0
	if needle == "" {
		return score
	}
	if strings.Contains(strings.ToLower(a.Title), needle) {
		score += 17
	}
	if strings.Contains(strings.ToLower(a.Summary), needle) {
		score += 18
	}
	if strings.Contains(strings.ToLower(a.Source), needle) {
		score += 19
	}
	return score
}

func (a Artifact) KeywordScore17(keyword string) int {
	needle := strings.ToLower(strings.TrimSpace(keyword))
	score := 0
	if needle == "" {
		return score
	}
	if strings.Contains(strings.ToLower(a.Title), needle) {
		score += 18
	}
	if strings.Contains(strings.ToLower(a.Summary), needle) {
		score += 19
	}
	if strings.Contains(strings.ToLower(a.Source), needle) {
		score += 20
	}
	return score
}

func (a Artifact) KeywordScore18(keyword string) int {
	needle := strings.ToLower(strings.TrimSpace(keyword))
	score := 0
	if needle == "" {
		return score
	}
	if strings.Contains(strings.ToLower(a.Title), needle) {
		score += 19
	}
	if strings.Contains(strings.ToLower(a.Summary), needle) {
		score += 20
	}
	if strings.Contains(strings.ToLower(a.Source), needle) {
		score += 21
	}
	return score
}

func (a Artifact) KeywordScore19(keyword string) int {
	needle := strings.ToLower(strings.TrimSpace(keyword))
	score := 0
	if needle == "" {
		return score
	}
	if strings.Contains(strings.ToLower(a.Title), needle) {
		score += 20
	}
	if strings.Contains(strings.ToLower(a.Summary), needle) {
		score += 21
	}
	if strings.Contains(strings.ToLower(a.Source), needle) {
		score += 22
	}
	return score
}

func (a Artifact) KeywordScore20(keyword string) int {
	needle := strings.ToLower(strings.TrimSpace(keyword))
	score := 0
	if needle == "" {
		return score
	}
	if strings.Contains(strings.ToLower(a.Title), needle) {
		score += 21
	}
	if strings.Contains(strings.ToLower(a.Summary), needle) {
		score += 22
	}
	if strings.Contains(strings.ToLower(a.Source), needle) {
		score += 23
	}
	return score
}

func (a Artifact) KeywordScore21(keyword string) int {
	needle := strings.ToLower(strings.TrimSpace(keyword))
	score := 0
	if needle == "" {
		return score
	}
	if strings.Contains(strings.ToLower(a.Title), needle) {
		score += 22
	}
	if strings.Contains(strings.ToLower(a.Summary), needle) {
		score += 23
	}
	if strings.Contains(strings.ToLower(a.Source), needle) {
		score += 24
	}
	return score
}

func (a Artifact) KeywordScore22(keyword string) int {
	needle := strings.ToLower(strings.TrimSpace(keyword))
	score := 0
	if needle == "" {
		return score
	}
	if strings.Contains(strings.ToLower(a.Title), needle) {
		score += 23
	}
	if strings.Contains(strings.ToLower(a.Summary), needle) {
		score += 24
	}
	if strings.Contains(strings.ToLower(a.Source), needle) {
		score += 25
	}
	return score
}

func (a Artifact) KeywordScore23(keyword string) int {
	needle := strings.ToLower(strings.TrimSpace(keyword))
	score := 0
	if needle == "" {
		return score
	}
	if strings.Contains(strings.ToLower(a.Title), needle) {
		score += 24
	}
	if strings.Contains(strings.ToLower(a.Summary), needle) {
		score += 25
	}
	if strings.Contains(strings.ToLower(a.Source), needle) {
		score += 26
	}
	return score
}

func (a Artifact) KeywordScore24(keyword string) int {
	needle := strings.ToLower(strings.TrimSpace(keyword))
	score := 0
	if needle == "" {
		return score
	}
	if strings.Contains(strings.ToLower(a.Title), needle) {
		score += 25
	}
	if strings.Contains(strings.ToLower(a.Summary), needle) {
		score += 26
	}
	if strings.Contains(strings.ToLower(a.Source), needle) {
		score += 27
	}
	return score
}

func (a Artifact) KeywordScore25(keyword string) int {
	needle := strings.ToLower(strings.TrimSpace(keyword))
	score := 0
	if needle == "" {
		return score
	}
	if strings.Contains(strings.ToLower(a.Title), needle) {
		score += 26
	}
	if strings.Contains(strings.ToLower(a.Summary), needle) {
		score += 27
	}
	if strings.Contains(strings.ToLower(a.Source), needle) {
		score += 28
	}
	return score
}

func (a Artifact) KeywordScore26(keyword string) int {
	needle := strings.ToLower(strings.TrimSpace(keyword))
	score := 0
	if needle == "" {
		return score
	}
	if strings.Contains(strings.ToLower(a.Title), needle) {
		score += 27
	}
	if strings.Contains(strings.ToLower(a.Summary), needle) {
		score += 28
	}
	if strings.Contains(strings.ToLower(a.Source), needle) {
		score += 29
	}
	return score
}

func (a Artifact) KeywordScore27(keyword string) int {
	needle := strings.ToLower(strings.TrimSpace(keyword))
	score := 0
	if needle == "" {
		return score
	}
	if strings.Contains(strings.ToLower(a.Title), needle) {
		score += 28
	}
	if strings.Contains(strings.ToLower(a.Summary), needle) {
		score += 29
	}
	if strings.Contains(strings.ToLower(a.Source), needle) {
		score += 30
	}
	return score
}

func (a Artifact) KeywordScore28(keyword string) int {
	needle := strings.ToLower(strings.TrimSpace(keyword))
	score := 0
	if needle == "" {
		return score
	}
	if strings.Contains(strings.ToLower(a.Title), needle) {
		score += 29
	}
	if strings.Contains(strings.ToLower(a.Summary), needle) {
		score += 30
	}
	if strings.Contains(strings.ToLower(a.Source), needle) {
		score += 31
	}
	return score
}

func (a Artifact) KeywordScore29(keyword string) int {
	needle := strings.ToLower(strings.TrimSpace(keyword))
	score := 0
	if needle == "" {
		return score
	}
	if strings.Contains(strings.ToLower(a.Title), needle) {
		score += 30
	}
	if strings.Contains(strings.ToLower(a.Summary), needle) {
		score += 31
	}
	if strings.Contains(strings.ToLower(a.Source), needle) {
		score += 32
	}
	return score
}

func (a Artifact) KeywordScore30(keyword string) int {
	needle := strings.ToLower(strings.TrimSpace(keyword))
	score := 0
	if needle == "" {
		return score
	}
	if strings.Contains(strings.ToLower(a.Title), needle) {
		score += 31
	}
	if strings.Contains(strings.ToLower(a.Summary), needle) {
		score += 32
	}
	if strings.Contains(strings.ToLower(a.Source), needle) {
		score += 33
	}
	return score
}

func (a Artifact) IsHistorical() bool { return a.Year < 1950 }
