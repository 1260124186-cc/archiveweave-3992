package domain

import (
	"sort"
	"strings"
)

type Metadata struct {
	Title   string
	Summary string
	Source  string
	Year    int
	Tags    []Tag
}

func BuildMetadata(input CreateArtifact) Metadata {
	return Metadata{Title: strings.TrimSpace(input.Title), Summary: strings.TrimSpace(input.Summary), Source: strings.TrimSpace(input.Source), Year: input.Year, Tags: NormalizeTags(input.Tags)}
}
func (m Metadata) SearchText() string {
	return strings.ToLower(strings.Join([]string{m.Title, m.Summary, m.Source}, " "))
}
func (m Metadata) SortedTagNames() []string {
	names := TagNames(m.Tags)
	sort.Strings(names)
	return names
}
func (m Metadata) IsHistorical() bool { return m.Year < 1950 }
func (m Metadata) HasRequiredFields() bool {
	return m.Title != "" && m.Summary != "" && m.Source != "" && len(m.Tags) > 0
}
func (m Metadata) WithAdditionalTag(tag string) Metadata {
	m.Tags = MergeTags(m.Tags, NormalizeTags([]string{tag}))
	return m
}
