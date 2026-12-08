package aihub

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestCursorEnvironmentDoesNotReuseAnotherDatabase(t *testing.T) {
	env := cursorEnvironment([]string{"PATH=tools", "CURSOR_DATABASE_URL=other-data", "cursor_listen_addr=0.0.0.0:9", "AIHUB_MANAGED_TOKEN=old", "AIHUB_CURSOR_DATA_DIR=other-home"})
	if len(env) != 1 || env[0] != "PATH=tools" {
		t.Fatalf("inherited another adapter's configuration: %v", env)
	}
}

// Opt-in packaged-binary smoke check. TestMain isolates all user directories.
// Trust and takeover are deliberately never requested by this test.
func TestNativeAdapterLifecycle(t *testing.T) {
	if os.Getenv("AIHUB_NATIVE_TEST") != "1" {
		t.Skip("run the packaged native smoke check explicitly")
	}
	pool := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "{\"data\":[{\"id\":\"capable\"},{\"id\":\"fast\"}]}")
	}))
	defer pool.Close()
	if _, err := Connect(context.Background(), Setup{URL: pool.URL, Strong: "capable", Fast: "fast"}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Second)
	defer cancel()
	if err := StartCursor(ctx); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := StopCursor(ctx); err != nil {
			t.Error(err)
		}
	}()
	state, err := CursorAction(ctx, "status")
	if err != nil {
		t.Fatal(err)
	}
	var status struct {
		Integration string
		Configured  int `json:"configured_models"`
	}
	if json.Unmarshal(state, &status) != nil || status.Integration != "disabled" || status.Configured != 1 {
		t.Fatalf("unexpected status: %s", state)
	}
	res, err := http.Get(CursorAddress + "/__byok-api__/api/models")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unprotected control API: %d", res.StatusCode)
	}
	if err := StartCursor(ctx); err != nil {
		t.Fatal(err)
	}
	state, err = CursorAction(ctx, "status")
	if err != nil {
		t.Fatal(err)
	}
	if json.Unmarshal(state, &status) != nil || status.Configured != 1 {
		t.Fatalf("restarting duplicated the managed model: %s", state)
	}
}
