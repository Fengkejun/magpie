package gui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAiHubMetadataAndValidation(t *testing.T) {
	handler := Handler(nil, nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/aihub", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "\"name\":\"AiHub\"") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/aihub/pool/connect", strings.NewReader("{")))
	if rec.Code != 400 {
		t.Fatalf("invalid JSON: %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/aihub/pool/unknown", strings.NewReader("{}")))
	if rec.Code != 404 {
		t.Fatalf("unknown action: %d", rec.Code)
	}
}

func TestAiHubAPIRejectsFramedPage(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/aihub", nil)
	req.Header.Set("Sec-Fetch-Dest", "iframe")
	rec := httptest.NewRecorder()
	Handler(nil, nil).ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("framed metadata accepted: %d", rec.Code)
	}
}
