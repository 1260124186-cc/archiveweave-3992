package domain

import "testing"

func TestNormalizeTags(t *testing.T) {
	tags := NormalizeTags([]string{" History ", "history", "Maps"})
	if len(tags) != 2 || tags[0].Name != "history" {
		t.Fatalf("unexpected tags %#v", tags)
	}
}
