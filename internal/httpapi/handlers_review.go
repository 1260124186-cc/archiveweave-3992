package httpapi

import (
	"example.com/archiveweave/internal/domain"
	"net/http"
)

type reviewRequest struct {
	Decision string `json:"decision"`
	Reviewer string `json:"reviewer"`
	Note     string `json:"note"`
}

func (s *Server) reviewArtifact(w http.ResponseWriter, r *http.Request) {
	var input reviewRequest
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, domain.Invalid("body", "invalid JSON body"))
		return
	}
	value, err := s.service.Review(r.Context(), r.PathValue("id"), input.Decision, input.Reviewer, input.Note)
	if err != nil {
		s.metrics.Failure()
		s.logger.Failure("review_artifact", err)
		writeError(w, err)
		return
	}
	s.metrics.Write()
	s.logger.Event("review_completed", map[string]any{"artifact_id": value.ID, "review_count": value.ReviewCount()})
	writeJSON(w, http.StatusOK, value)
}
