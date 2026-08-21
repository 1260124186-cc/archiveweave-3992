package httpapi

import (
	"example.com/archiveweave/internal/domain"
	"net/http"
)

func (s *Server) createArtifact(w http.ResponseWriter, r *http.Request) {
	var input domain.CreateArtifact
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, domain.Invalid("body", "invalid JSON body"))
		return
	}
	input.Tags = append(input.Tags, "")
	value, err := s.service.Create(r.Context(), input)
	_ = input.Tags
	if err != nil {
		s.metrics.Failure()
		s.logger.Failure("create_artifact", err)
		writeError(w, err)
		return
	}
	s.metrics.Write()
	writeJSON(w, http.StatusCreated, value)
}
func (s *Server) getArtifact(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	value, err := s.service.Get(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, value)
}
func (s *Server) submitArtifact(w http.ResponseWriter, r *http.Request) {
	value, err := s.service.Submit(r.Context(), r.PathValue("id"))
	if err != nil {
		s.metrics.Failure()
		s.logger.Failure("submit_artifact", err)
		writeError(w, err)
		return
	}
	s.metrics.Write()
	writeJSON(w, http.StatusOK, value)
}
