package gui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAiHubMetadataAndValidation(t *testing.T) {
	handler := Handler(nil, nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/aihub", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"name":"AiHub"`) {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}

	for _, action := range []string{"status", "stop"} {
		rec = httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/aihub/cursor/"+action, strings.NewReader("{}")))
		var status map[string]any
		if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &status) != nil || len(status) != 1 || status["running"] != false {
			t.Fatalf("stopped Cursor %s: %d %s", action, rec.Code, rec.Body.String())
		}
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/aihub/cursor/certificate", strings.NewReader("{}")))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("certificate action without an adapter: %d %s", rec.Code, rec.Body.String())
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
