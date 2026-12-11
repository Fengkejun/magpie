package aihub

import (
	"context"
	"encoding/json"
	"os/exec"
	"testing"
)

func TestCursorStatusBeforeStartAndAfterExit(t *testing.T) {
	exited := make(chan struct{})
	close(exited)
	for _, tc := range []struct {
		name string
		cmd  *exec.Cmd
		done chan struct{}
	}{
		{name: "not started"},
		{name: "already exited", cmd: &exec.Cmd{}, done: exited},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cursorProcess.Lock()
			oldCmd, oldDone, oldToken := cursorProcess.cmd, cursorProcess.done, cursorProcess.token
			cursorProcess.cmd, cursorProcess.done, cursorProcess.token = tc.cmd, tc.done, "fixture-owner"
			cursorProcess.Unlock()
			t.Cleanup(func() {
				cursorProcess.Lock()
				cursorProcess.cmd, cursorProcess.done, cursorProcess.token = oldCmd, oldDone, oldToken
				cursorProcess.Unlock()
			})

			state, err := CursorAction(context.Background(), "status")
			if err != nil {
				t.Fatalf("stopped adapter status must be readable: %v", err)
			}
			var status map[string]any
			if err := json.Unmarshal(state, &status); err != nil || len(status) != 1 || status["running"] != false {
				t.Fatalf("expected explicit stopped status, got %s (%v)", state, err)
			}
			for _, action := range []string{"certificate", "enable", "disable"} {
				if _, err := CursorAction(context.Background(), action); err == nil {
					t.Errorf("%s accepted without a running adapter", action)
				}
			}
			cursorProcess.Lock()
			unchanged := cursorProcess.cmd == tc.cmd && cursorProcess.done == tc.done && cursorProcess.token == "fixture-owner"
			cursorProcess.Unlock()
			if !unchanged {
				t.Fatal("reading status or refusing an action changed process ownership")
			}
		})
	}
}
