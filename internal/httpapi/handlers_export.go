package httpapi

import (
	"net/http"
)

func (s *Server) exportArtifact(w http.ResponseWriter, r *http.Request) {
	data, err := s.service.ExportArtifact(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(append(data, byte('\n')))
}
