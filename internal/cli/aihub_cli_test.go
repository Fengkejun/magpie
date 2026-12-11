package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/yetone/magpie/internal/aihub"
	"github.com/yetone/magpie/internal/provider"
)

func TestAiHubSetupHelpAndInvalidArgumentsChangeNothing(t *testing.T) {
	root := helpHome(t)
	var calls atomic.Int32
	pool := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		io.WriteString(w, `{"data":[{"id":"capable"},{"id":"fast"}]}`)
	}))
	t.Cleanup(pool.Close)
	before := tree(t, root)
	for _, args := range [][]string{
		{"setup", "--help"}, {"setup", "-h"}, {"setup", "help"},
		{"setup", "x", "--help"}, {"setup", "x", "y", "-h"}, {"setup", "--help", "x"},
	} {
		out, err := runOut(t, args...)
		if err != nil || !strings.Contains(out, "AiHub-cli.exe setup") || !strings.Contains(out, "--discover") {
			t.Errorf("%v: %v %q", args, err, out)
		}
	}
	for _, args := range [][]string{
		{"setup", "--bogus-flag"},
		{"setup", "x", "--readonly"},
		{"setup", "--url", pool.URL, "extra", "--discover"},
	} {
		_, err := runOut(t, args...)
		if err == nil || !strings.Contains(err.Error(), "nothing was changed") {
			t.Errorf("%v: %v; want a refusal before any work", args, err)
		}
	}
	if calls.Load() != 0 {
		t.Fatalf("help or invalid arguments queried the model pool %d times", calls.Load())
	}
	if got := tree(t, root); !reflect.DeepEqual(got, before) {
		t.Fatalf("help or invalid arguments changed the home: before %v, after %v", before, got)
	}
}

func TestAiHubSetupDiscoveryAndSaveUseOnlyExplicitFlags(t *testing.T) {
	root := helpHome(t)
	t.Setenv("AIHUB_SETUP_FIXTURE_KEY", "fixture-pool-secret")
	var calls atomic.Int32
	pool := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Method != http.MethodGet || r.URL.Path != "/byok/v1/models" || r.Header.Get("Authorization") != "Bearer fixture-pool-secret" {
			t.Errorf("unexpected catalog request: %s %s, authorization %q", r.Method, r.URL.Path, r.Header.Get("Authorization"))
		}
		io.WriteString(w, `{"data":[{"id":"capable"},{"id":"fast"},{"id":"classifier"}]}`)
	}))
	t.Cleanup(pool.Close)
	before := tree(t, root)
	args := []string{"setup", "--url", pool.URL + "/byok", "--key-env", "AIHUB_SETUP_FIXTURE_KEY"}
	out, err := runOut(t, append(append([]string{}, args...), "--discover")...)
	if err != nil || !strings.Contains(out, "capable") || strings.Contains(out, "fixture-pool-secret") {
		t.Fatalf("discovery: %v %q", err, out)
	}
	if got := tree(t, root); !reflect.DeepEqual(got, before) {
		t.Fatal("discovery changed configuration")
	}
	out, err = runOut(t, append(args, "--strong", "capable", "--fast", "fast", "--classifier", "classifier")...)
	var saved aihub.Pool
	if err != nil || json.Unmarshal([]byte(out), &saved) != nil || saved.Group != "group/"+aihub.GroupID || strings.Contains(out, "fixture-pool-secret") {
		t.Fatalf("save: %v %q", err, out)
	}
	group, _, ok := provider.FindGroup(saved.Group)
	if !ok || !reflect.DeepEqual(group.Members, []string{"cursor-byok/capable", "cursor-byok/fast"}) || group.Classifier != "cursor-byok/classifier" {
		t.Fatalf("saved routing did not use the explicit models: %#v", group)
	}
	if calls.Load() != 2 {
		t.Fatalf("made %d catalog requests; want one discovery and one save", calls.Load())
	}
}
