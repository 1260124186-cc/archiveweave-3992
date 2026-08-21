package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/archiveweave/internal/catalog"
	"example.com/archiveweave/internal/domain"
	"example.com/archiveweave/internal/observability"
	"example.com/archiveweave/internal/storage"
)

func TestMissingArtifactPreservesNotFoundStatus(t *testing.T) {
	handler := NewServer(catalog.NewService(storage.NewJSONStore(t.TempDir()+"/archive.json")), observability.NewLogger(), &observability.Metrics{}).Handler()
	request := httptest.NewRequest(http.MethodGet, "/artifacts/missing", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusNotFound {
		t.Fatalf("missing artifact status = %d, want %d: %s", response.Code, http.StatusNotFound, response.Body.String())
	}
}

func TestExistingArtifactResponseRemainsSuccessful(t *testing.T) {
	service := catalog.NewService(storage.NewMemoryStore())
	value, err := service.Create(t.Context(), domain.CreateArtifact{Title: "Letter", Summary: "A sufficiently detailed archival letter", Source: "Box", Year: 1931, Tags: []string{"history"}})
	if err != nil {
		t.Fatal(err)
	}
	handler := NewServer(service, observability.NewLogger(), &observability.Metrics{}).Handler()
	request := httptest.NewRequest(http.MethodGet, "/artifacts/"+value.ID, nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("existing artifact status = %d", response.Code)
	}
}
