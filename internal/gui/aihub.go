package gui

import (
	"context"
	"encoding/json"
	"github.com/yetone/magpie/internal/aihub"
	"github.com/yetone/magpie/internal/provider"
	"github.com/yetone/magpie/internal/settings"
	"net/http"
	"time"
)

// Handler's existing authentication and origin guards protect these routes.
func aihubRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/aihub/cursor/{action}", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 75*time.Second)
		defer cancel()
		r = r.WithContext(ctx)
		action := r.PathValue("action")
		var err error
		var state json.RawMessage
		switch action {
		case "start":
			err = aihub.StartCursor(r.Context())
			if err == nil {
				state, err = aihub.CursorAction(r.Context(), "status")
			}
		case "stop":
			err = aihub.StopCursor(r.Context())
			state = json.RawMessage(`{"running":false}`)
		default:
			state, err = aihub.CursorAction(r.Context(), action)
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, state)
	})
	mux.HandleFunc("GET /api/aihub", func(w http.ResponseWriter, r *http.Request) {
		_, _, configured := provider.FindGroup("group/" + aihub.GroupID)
		writeJSON(w, map[string]any{"name": "AiHub", "gateway": settings.GatewayAddr(),
			"configured": configured,
			"model":      "group/" + aihub.GroupID,
			"protocols":  []string{"OpenAI Chat", "OpenAI Responses", "Anthropic Messages", "Gemini"}})
	})
	mux.HandleFunc("POST /api/aihub/pool/{action}", func(w http.ResponseWriter, r *http.Request) {
		var in aihub.Setup
		r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
		if json.NewDecoder(r.Body).Decode(&in) != nil {
			http.Error(w, "invalid integration settings", http.StatusBadRequest)
			return
		}
		var pool aihub.Pool
		var err error
		switch r.PathValue("action") {
		case "discover":
			pool, err = aihub.Discover(r.Context(), in)
		case "connect":
			pool, err = aihub.Connect(r.Context(), in)
		default:
			http.NotFound(w, r)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, pool)
	})
}
