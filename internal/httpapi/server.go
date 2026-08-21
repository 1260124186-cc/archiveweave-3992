package httpapi

import (
	"example.com/archiveweave/internal/catalog"
	"example.com/archiveweave/internal/observability"
	"net/http"
	"time"
)

type Server struct {
	service *catalog.Service
	logger  *observability.Logger
	metrics *observability.Metrics
	mux     *http.ServeMux
}

func NewServer(service *catalog.Service, logger *observability.Logger, metrics *observability.Metrics) *Server {
	s := &Server{service: service, logger: logger, metrics: metrics, mux: http.NewServeMux()}
	s.routes()
	return s
}
func (s *Server) Handler() http.Handler { return s.logging(s.mux) }
func (s *Server) ServiceReady() bool    { return s.service != nil }
func (s *Server) logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		s.metrics.Request()
		rw := &statusWriter{ResponseWriter: w, status: 200}
		next.ServeHTTP(rw, r)
		s.logger.Request(r.Method, r.URL.Path, rw.status, time.Since(start))
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}
