package aihub

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/provider"
	"github.com/yetone/magpie/internal/testenv"
)

func TestMain(m *testing.M) { testenv.Main(m) }

func TestDiscoverUsesCatalogOnlyAndKeepsKeyOutOfResult(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/byok/v1/models" {
			t.Errorf("unexpected request %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer fixture-secret" {
			t.Error("missing pool authentication")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("{\"data\":[{\"id\":\"codex/capable\"},{\"id\":\"vendor/fast\"},{\"id\":\"vendor/fast\"}]}"))
	}))
	defer srv.Close()
	pool, err := Discover(context.Background(), Setup{URL: srv.URL + "/byok/v1/", Key: "fixture-secret"})
	if err != nil {
		t.Fatal(err)
	}
	if len(pool.Models) != 2 || pool.Models[0] != "codex/capable" {
		t.Fatalf("wrong models: %#v", pool.Models)
	}
	b, _ := json.Marshal(pool)
	if strings.Contains(string(b), "fixture-secret") {
		t.Fatal("credential leaked to result")
	}
}

func TestDiscoverDoesNotFollowRedirectWithKey(t *testing.T) {
	called := false
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true }))
	defer target.Close()
	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusFound)
	}))
	defer source.Close()
	if _, err := Discover(context.Background(), Setup{URL: source.URL, Key: "private"}); err == nil {
		t.Fatal("redirect was accepted")
	}
	if called {
		t.Fatal("redirect received a credential-bearing request")
	}
}

func TestConnectBuildsNativeEscalationRules(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("{\"data\":[{\"id\":\"capable\"},{\"id\":\"fast\"}]}"))
	}))
	defer srv.Close()
	pool, err := Connect(context.Background(), Setup{URL: srv.URL, Key: "local-key", Strong: "capable", Fast: "fast"})
	if err != nil {
		t.Fatal(err)
	}
	if pool.Group != "group/"+GroupID {
		t.Fatalf("missing logical model: %#v", pool)
	}
	g, _, ok := provider.FindGroup("group/" + GroupID)
	if !ok || len(g.Rules) != 3 {
		t.Fatal("routing group not saved")
	}
	if g.Rules[1].Intent != provider.IntentHard || g.Rules[2].Intent != provider.IntentEasy {
		t.Fatal("rules cannot activate the existing step-up and step-down logic")
	}
}

func TestPoolRootRejectsCredentialsAndNonHTTP(t *testing.T) {
	for _, raw := range []string{"file:///tmp/pool", "http://user:secret@localhost", "https://host/v1?key=secret", "https://host/#fragment"} {
		if _, err := poolRoot(raw); err == nil {
			t.Errorf("accepted %q", raw)
		}
	}
}

func TestPoolRootRejectsAiHubRoutingLoops(t *testing.T) {
	for _, raw := range []string{"http://localhost:3435", "http://127.0.0.1:3436/byok", "http://[::1]:3435/v1"} {
		if _, err := poolRoot(raw); err == nil {
			t.Errorf("accepted recursive upstream %q", raw)
		}
	}
}

func TestConnectInvalidModelDoesNotSaveProvider(t *testing.T) {
	before, _ := os.ReadFile(provider.Path())
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("{\"data\":[{\"id\":\"fast\"}]}"))
	}))
	defer srv.Close()
	if _, err := Connect(context.Background(), Setup{URL: srv.URL, Strong: "missing", Fast: "fast"}); err == nil {
		t.Fatal("missing model was accepted")
	}
	after, _ := os.ReadFile(provider.Path())
	if string(before) != string(after) {
		t.Fatal("invalid setup changed provider settings")
	}
}
