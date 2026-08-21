package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"example.com/archiveweave/internal/catalog"
	"example.com/archiveweave/internal/observability"
	"example.com/archiveweave/internal/storage"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHTTPReviewLifecycle(t *testing.T) {
	service := catalog.NewService(storage.NewMemoryStore())
	handler := NewServer(service, observability.NewLogger(), &observability.Metrics{}).Handler()
	body := bytes.NewBufferString(`{"title":"Letter","summary":"A sufficiently detailed letter","source":"Box","year":1931,"tags":["maps"]}`)
	request := httptest.NewRequest(http.MethodPost, "/artifacts", body)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("create status %d", response.Code)
	}
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(response.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}
	request = httptest.NewRequest(http.MethodPost, "/artifacts/"+created.ID+"/submit", nil)
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("submit status %d", response.Code)
	}
	request = httptest.NewRequest(http.MethodPost, "/artifacts/"+created.ID+"/review", bytes.NewBufferString(`{"decision":"approve","reviewer":"qa"}`))
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("review status %d", response.Code)
	}
	request = httptest.NewRequest(http.MethodGet, "/collections/export", nil)
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK || !bytes.Contains(response.Body.Bytes(), []byte(created.ID)) {
		t.Fatalf("export response %s", response.Body.String())
	}
	_ = context.Background()
}
