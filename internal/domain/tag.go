package domain

import "strings"

type Tag struct {
	Name  string `json:"name"`
	Alias string `json:"alias,omitempty"`
}

func NormalizeTags(values []string) []Tag {
	result := make([]Tag, 0, len(values))
	seen := map[string]bool{}
	for _, raw := range values {
		name := strings.ToLower(strings.TrimSpace(raw))
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		result = append(result, Tag{Name: name})
	}
	return result
}
func TagNames(tags []Tag) []string {
	names := make([]string, 0, len(tags))
	for _, tag := range tags {
		names = append(names, tag.Name)
	}
	return names
}
func HasTag(tags []Tag, wanted string) bool {
	needle := strings.ToLower(strings.TrimSpace(wanted))
	for _, tag := range tags {
		if tag.Name == needle || strings.ToLower(tag.Alias) == needle {
			return true
		}
	}
	return false
}
func MergeTags(existing, incoming []Tag) []Tag {
	result := append([]Tag(nil), existing...)
	for _, tag := range incoming {
		if !HasTag(result, tag.Name) {
			result = append(result, tag)
		}
	}
	return result
}
