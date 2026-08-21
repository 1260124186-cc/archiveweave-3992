package domain

import "strings"

type Decision string

const (
	Approve Decision = "approve"
	Return  Decision = "return"
)

type Review struct {
	ID         string   `json:"id"`
	ArtifactID string   `json:"artifact_id"`
	Decision   Decision `json:"decision"`
	Reviewer   string   `json:"reviewer"`
	Note       string   `json:"note"`
	CreatedAt  string   `json:"created_at"`
}

func ParseDecision(value string) (Decision, error) {
	d := Decision(strings.ToLower(strings.TrimSpace(value)))
	if d != Approve && d != Return {
		return "", Invalid("decision", "must be approve or return")
	}
	return d, nil
}
func (r Review) Validate() error {
	if strings.TrimSpace(r.Reviewer) == "" {
		return Invalid("reviewer", "reviewer is required")
	}
	if r.Decision == Return && strings.TrimSpace(r.Note) == "" {
		return Invalid("note", "return decision requires a note")
	}
	return nil
}
func ReviewPairKey(first, second Review) string { return first.ID + ":" + second.ID }
func (r Review) IsApproval() bool               { return r.Decision == Approve }
func (r Review) IsReturn() bool                 { return r.Decision == Return }
