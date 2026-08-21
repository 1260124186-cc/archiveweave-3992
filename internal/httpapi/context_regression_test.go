package httpapi

import (
	"bytes"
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

// 档案查询（列表搜索）入口在客户端取消后不得返回有效数据。
func TestCanceledArtifactSearchStopsBeforeResponse(t *testing.T) {
	service := catalog.NewService(storage.NewMemoryStore())
	if _, err := service.Create(context.Background(), domain.CreateArtifact{Title: "Letter", Summary: "A sufficiently detailed archival letter", Source: "Box", Year: 1931, Tags: []string{"history"}}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	request := httptest.NewRequest(http.MethodGet, "/artifacts", nil).WithContext(ctx)
	response := httptest.NewRecorder()
	NewServer(service, observability.NewLogger(), &observability.Metrics{}).Handler().ServeHTTP(response, request)
	if response.Code == http.StatusOK {
		t.Fatalf("canceled search returned success: %s", response.Body.String())
	}
}

// 正常的档案查询仍返回列表数据，取消信号改造不影响检索行为。
func TestActiveArtifactSearchStillReturnsData(t *testing.T) {
	service := catalog.NewService(storage.NewMemoryStore())
	if _, err := service.Create(context.Background(), domain.CreateArtifact{Title: "Letter", Summary: "A sufficiently detailed archival letter", Source: "Box", Year: 1931, Tags: []string{"history"}}); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodGet, "/artifacts", nil)
	response := httptest.NewRecorder()
	NewServer(service, observability.NewLogger(), &observability.Metrics{}).Handler().ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("active search status = %d", response.Code)
	}
	if !bytes.Contains(response.Body.Bytes(), []byte("artifacts")) {
		t.Fatalf("active search body missing artifacts: %s", response.Body.String())
	}
}
