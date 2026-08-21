package httpapi

import "net/http"

func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", s.health)
	s.mux.HandleFunc("GET /metrics", s.metricsHandler)
	s.mux.HandleFunc("POST /artifacts", s.createArtifact)
	s.mux.HandleFunc("GET /artifacts", s.listArtifacts)
	s.mux.HandleFunc("GET /artifacts/{id}", s.getArtifact)
	s.mux.HandleFunc("POST /artifacts/{id}/submit", s.submitArtifact)
	s.mux.HandleFunc("POST /artifacts/{id}/review", s.reviewArtifact)
	s.mux.HandleFunc("GET /artifacts/{id}/export", s.exportArtifact)
	s.mux.HandleFunc("GET /collections/export", s.exportCollection)
}
func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "archiveweave"})
}
func (s *Server) metricsHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.metrics.Snapshot())
}
