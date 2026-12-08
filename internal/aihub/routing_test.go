package aihub

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/gateway"
)

// Exercise the saved setup through the real gateway, including its classifier;
// no paid inference or installed client's configuration is involved.
func TestAutoRoutesEasyAndHardThroughGateway(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet {
			io.WriteString(w, "{\"data\":[{\"id\":\"capable\"},{\"id\":\"fast\"}]}")
			return
		}
		var req struct {
			Model    string
			Messages []struct {
				Role    string
				Content string
			}
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
			return
		}
		content := "served-by-" + req.Model
		classified := false
		for _, message := range req.Messages {
			classified = classified || strings.Contains(message.Content, "a hard task:")
		}
		if classified {
			content = "1"
			if len(req.Messages) > 1 && strings.Contains(req.Messages[1].Content, "quick fixture") {
				content = "2"
			}
		}
		json.NewEncoder(w).Encode(map[string]any{
			"id": "fixture", "object": "chat.completion", "model": req.Model,
			"choices": []any{map[string]any{"index": 0, "message": map[string]string{"role": "assistant", "content": content}, "finish_reason": "stop"}},
			"usage":   map[string]int{"prompt_tokens": 20, "completion_tokens": 3},
		})
	}))
	defer upstream.Close()
	if _, err := Connect(context.Background(), Setup{URL: upstream.URL, Key: "test-pool-key", Strong: "capable", Fast: "fast"}); err != nil {
		t.Fatal(err)
	}
	router := gateway.New().Handler()
	for _, tc := range []struct{ message, want string }{
		{"quick fixture: what is two plus two?", "served-by-fast"},
		{"complex fixture: design a cross-file concurrent database migration", "served-by-capable"},
	} {
		body, _ := json.Marshal(map[string]any{
			"model": "group/" + GroupID, "messages": []any{map[string]string{"role": "user", "content": tc.message}},
		})
		req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(string(body)))
		req.Header.Set("Authorization", "Bearer "+gateway.Token)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), tc.want) {
			t.Fatalf("%s: HTTP %d %s", tc.message, rec.Code, rec.Body.String())
		}
	}
}
