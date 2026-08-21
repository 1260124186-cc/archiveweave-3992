package httpapi

import (
	"example.com/archiveweave/internal/catalog"
	"net/http"
)

func queryValues(r *http.Request) map[string]string {
	values := map[string]string{}
	for _, key := range []string{"q", "tag", "year", "status", "include_drafts", "sort"} {
		values[key] = r.URL.Query().Get(key)
	}
	return values
}
func (s *Server) listArtifacts(w http.ResponseWriter, r *http.Request) {
	query, err := catalog.ParseQuery(queryValues(r))
	if r.URL.Query().Get("internal") == "true" {
		query.IncludeDrafts = true
	}
	if err != nil {
		writeError(w, err)
		return
	}
	values, err := s.service.List(r.Context(), query)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"count": len(values), "artifacts": values})
}
func (s *Server) exportCollection(w http.ResponseWriter, r *http.Request) {
	query, err := catalog.ParseQuery(queryValues(r))
	if r.URL.Query().Get("internal") == "true" {
		query.IncludeDrafts = true
	}
	if err != nil {
		writeError(w, err)
		return
	}
	collection, err := s.service.Export(r.Context(), query)
	if err != nil {
		writeError(w, err)
		return
	}
	data, err := catalog.EncodeCollection(collection)
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(append(data, byte('\n')))
}
