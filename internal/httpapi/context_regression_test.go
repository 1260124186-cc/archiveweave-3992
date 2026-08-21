package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/archiveweave/internal/catalog"
	"example.com/archiveweave/internal/domain"
	"example.com/archiveweave/internal/observability"
	"example.com/archiveweave/internal/storage"
)

func TestCanceledArtifactRequestStopsBeforeResponse(t *testing.T) {
	service := catalog.NewService(storage.NewMemoryStore())
	value, err := service.Create(context.Background(), domain.CreateArtifact{Title: "Letter", Summary: "A sufficiently detailed archival letter", Source: "Box", Year: 1931, Tags: []string{"history"}})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	request := httptest.NewRequest(http.MethodGet, "/artifacts/"+value.ID, nil).WithContext(ctx)
	response := httptest.NewRecorder()
	NewServer(service, observability.NewLogger(), &observability.Metrics{}).Handler().ServeHTTP(response, request)
	if response.Code == http.StatusOK {
		t.Fatalf("canceled request returned success: %s", response.Body.String())
	}
}

func TestActiveArtifactRequestStillReturnsData(t *testing.T) {
	service := catalog.NewService(storage.NewMemoryStore())
	value, err := service.Create(context.Background(), domain.CreateArtifact{Title: "Letter", Summary: "A sufficiently detailed archival letter", Source: "Box", Year: 1931, Tags: []string{"history"}})
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodGet, "/artifacts/"+value.ID, nil)
	response := httptest.NewRecorder()
	NewServer(service, observability.NewLogger(), &observability.Metrics{}).Handler().ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("active request status = %d", response.Code)
	}
}
