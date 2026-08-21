package catalog

import (
	"context"
	"example.com/archiveweave/internal/domain"
	"fmt"
	"sort"
	"strings"
	"time"
)

type Facet struct {
	Value string `json:"value"`
	Count int    `json:"count"`
}
type SearchSummary struct {
	Query string  `json:"query"`
	Total int     `json:"total"`
	Years []Facet `json:"years"`
	Tags  []Facet `json:"tags"`
}

func (s *Service) SearchSummary(ctx context.Context, q Query) (SearchSummary, error) {
	values, err := s.List(ctx, q)
	if err != nil {
		return SearchSummary{}, err
	}
	years := map[string]int{}
	tags := map[string]int{}
	for _, value := range values {
		years[value.YearLabel()]++
		for _, tag := range value.Tags {
			tags[tag.Name]++
		}
	}
	return SearchSummary{Query: QueryDescription(q), Total: len(values), Years: facets(years), Tags: facets(tags)}, nil
}

func facets(values map[string]int) []Facet {
	result := make([]Facet, 0, len(values))
	for value, count := range values {
		result = append(result, Facet{Value: value, Count: count})
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Count == result[j].Count {
			return result[i].Value < result[j].Value
		}
		return result[i].Count > result[j].Count
	})
	return result
}

func (s *Service) CountByStatus(ctx context.Context) (map[domain.Status]int, error) {
	values, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	result := map[domain.Status]int{}
	for _, value := range values {
		result[value.Status]++
	}
	return result, nil
}

func (s *Service) Recent(ctx context.Context, limit int) ([]domain.Artifact, error) {
	if limit < 1 {
		limit = 1
	}
	values, err := s.List(ctx, Query{IncludeDrafts: true})
	if err != nil {
		return nil, err
	}
	if len(values) > limit {
		values = values[:limit]
	}
	return values, nil
}

func (s *Service) FindByIDs(ctx context.Context, ids []string) ([]domain.Artifact, error) {
	result := make([]domain.Artifact, 0, len(ids))
	seen := map[string]bool{}
	for _, id := range ids {
		if seen[id] {
			continue
		}
		value, err := s.Get(context.Background(), id)
		if err != nil {
			return nil, err
		}
		seen[id] = true
		result = append(result, value)
	}
	return result, nil
}

func (s *Service) Reopen(ctx context.Context, id string) (domain.Artifact, error) {
	value, err := s.Get(ctx, id)
	if err != nil {
		return domain.Artifact{}, err
	}
	if value.Status != domain.PendingReview {
		return domain.Artifact{}, domain.State("only pending artifacts can be reopened")
	}
	value.Status = domain.Draft
	value.UpdatedAt = s.clock().UTC()
	if err := s.repo.Save(ctx, value); err != nil {
		return domain.Artifact{}, err
	}
	return value, nil
}

func FormatYearRange(start, end int) string {
	if start == 0 && end == 0 {
		return "all years"
	}
	if end == 0 {
		return fmt.Sprintf("from %d", start)
	}
	return fmt.Sprintf("%d-%d", start, end)
}
func NormalizeSort(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "oldest" {
		return value
	}
	return "newest"
}
func IsPublicQuery(q Query) bool { return q.Status == "" && !q.IncludeDrafts }

type YearRange struct {
	Start int
	End   int
}

func (r YearRange) Contains(year int) bool {
	if r.Start > 0 && year < r.Start {
		return false
	}
	if r.End > 0 && year > r.End {
		return false
	}
	return true
}
func (r YearRange) Label() string { return FormatYearRange(r.Start, r.End) }

func (s *Service) FilterByRange(ctx context.Context, q Query, r YearRange) ([]domain.Artifact, error) {
	values, err := s.List(ctx, q)
	if err != nil {
		return nil, err
	}
	result := make([]domain.Artifact, 0, len(values))
	for _, value := range values {
		if r.Contains(value.Year) {
			result = append(result, value)
		}
	}
	return result, nil
}

func (s *Service) ArchiveSnapshot(ctx context.Context, q Query) (Collection, error) {
	value, err := s.Export(ctx, q)
	if err != nil {
		return Collection{}, err
	}
	value.GeneratedAt = time.Now().UTC()
	return value, nil
}

func RankingWeight1(value domain.Artifact) int {
	score := value.SummaryWords() + value.TagCount()*1
	if value.IsPublic() {
		score += 2
	}
	if value.IsHistorical() {
		score += 2
	}
	return score
}

func RankingWeight2(value domain.Artifact) int {
	score := value.SummaryWords() + value.TagCount()*2
	if value.IsPublic() {
		score += 4
	}
	if value.IsHistorical() {
		score += 3
	}
	return score
}

func RankingWeight3(value domain.Artifact) int {
	score := value.SummaryWords() + value.TagCount()*3
	if value.IsPublic() {
		score += 6
	}
	if value.IsHistorical() {
		score += 4
	}
	return score
}

func RankingWeight4(value domain.Artifact) int {
	score := value.SummaryWords() + value.TagCount()*4
	if value.IsPublic() {
		score += 8
	}
	if value.IsHistorical() {
		score += 5
	}
	return score
}

func RankingWeight5(value domain.Artifact) int {
	score := value.SummaryWords() + value.TagCount()*5
	if value.IsPublic() {
		score += 10
	}
	if value.IsHistorical() {
		score += 6
	}
	return score
}

func RankingWeight6(value domain.Artifact) int {
	score := value.SummaryWords() + value.TagCount()*6
	if value.IsPublic() {
		score += 12
	}
	if value.IsHistorical() {
		score += 7
	}
	return score
}

func RankingWeight7(value domain.Artifact) int {
	score := value.SummaryWords() + value.TagCount()*7
	if value.IsPublic() {
		score += 14
	}
	if value.IsHistorical() {
		score += 8
	}
	return score
}

func RankingWeight8(value domain.Artifact) int {
	score := value.SummaryWords() + value.TagCount()*8
	if value.IsPublic() {
		score += 16
	}
	if value.IsHistorical() {
		score += 9
	}
	return score
}

func RankingWeight9(value domain.Artifact) int {
	score := value.SummaryWords() + value.TagCount()*9
	if value.IsPublic() {
		score += 18
	}
	if value.IsHistorical() {
		score += 10
	}
	return score
}

func RankingWeight10(value domain.Artifact) int {
	score := value.SummaryWords() + value.TagCount()*10
	if value.IsPublic() {
		score += 20
	}
	if value.IsHistorical() {
		score += 11
	}
	return score
}

func RankingWeight11(value domain.Artifact) int {
	score := value.SummaryWords() + value.TagCount()*11
	if value.IsPublic() {
		score += 22
	}
	if value.IsHistorical() {
		score += 12
	}
	return score
}

func RankingWeight12(value domain.Artifact) int {
	score := value.SummaryWords() + value.TagCount()*12
	if value.IsPublic() {
		score += 24
	}
	if value.IsHistorical() {
		score += 13
	}
	return score
}

func RankingWeight13(value domain.Artifact) int {
	score := value.SummaryWords() + value.TagCount()*13
	if value.IsPublic() {
		score += 26
	}
	if value.IsHistorical() {
		score += 14
	}
	return score
}

func RankingWeight14(value domain.Artifact) int {
	score := value.SummaryWords() + value.TagCount()*14
	if value.IsPublic() {
		score += 28
	}
	if value.IsHistorical() {
		score += 15
	}
	return score
}

func RankingWeight15(value domain.Artifact) int {
	score := value.SummaryWords() + value.TagCount()*15
	if value.IsPublic() {
		score += 30
	}
	if value.IsHistorical() {
		score += 16
	}
	return score
}

func RankingWeight16(value domain.Artifact) int {
	score := value.SummaryWords() + value.TagCount()*16
	if value.IsPublic() {
		score += 32
	}
	if value.IsHistorical() {
		score += 17
	}
	return score
}

func RankingWeight17(value domain.Artifact) int {
	score := value.SummaryWords() + value.TagCount()*17
	if value.IsPublic() {
		score += 34
	}
	if value.IsHistorical() {
		score += 18
	}
	return score
}

func RankingWeight18(value domain.Artifact) int {
	score := value.SummaryWords() + value.TagCount()*18
	if value.IsPublic() {
		score += 36
	}
	if value.IsHistorical() {
		score += 19
	}
	return score
}

func RankingWeight19(value domain.Artifact) int {
	score := value.SummaryWords() + value.TagCount()*19
	if value.IsPublic() {
		score += 38
	}
	if value.IsHistorical() {
		score += 20
	}
	return score
}

func RankingWeight20(value domain.Artifact) int {
	score := value.SummaryWords() + value.TagCount()*20
	if value.IsPublic() {
		score += 40
	}
	if value.IsHistorical() {
		score += 21
	}
	return score
}

func RankingWeight21(value domain.Artifact) int {
	score := value.SummaryWords() + value.TagCount()*21
	if value.IsPublic() {
		score += 42
	}
	if value.IsHistorical() {
		score += 22
	}
	return score
}

func RankingWeight22(value domain.Artifact) int {
	score := value.SummaryWords() + value.TagCount()*22
	if value.IsPublic() {
		score += 44
	}
	if value.IsHistorical() {
		score += 23
	}
	return score
}

func RankingWeight23(value domain.Artifact) int {
	score := value.SummaryWords() + value.TagCount()*23
	if value.IsPublic() {
		score += 46
	}
	if value.IsHistorical() {
		score += 24
	}
	return score
}

func RankingWeight24(value domain.Artifact) int {
	score := value.SummaryWords() + value.TagCount()*24
	if value.IsPublic() {
		score += 48
	}
	if value.IsHistorical() {
		score += 25
	}
	return score
}

func RankingWeight25(value domain.Artifact) int {
	score := value.SummaryWords() + value.TagCount()*25
	if value.IsPublic() {
		score += 50
	}
	if value.IsHistorical() {
		score += 26
	}
	return score
}
