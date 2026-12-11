package aihub

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/yetone/magpie/internal/appdir"
	"github.com/yetone/magpie/internal/gateway"
	"github.com/yetone/magpie/internal/provider"
	"github.com/yetone/magpie/internal/settings"
)

const CursorAddress = "http://127.0.0.1:3436"

// Serialize operations, including readiness; Wait never acquires this lock.
var cursorProcess struct {
	sync.Mutex
	cmd   *exec.Cmd
	done  chan struct{}
	token string
}

var cursorClient = &http.Client{
	Timeout:       45 * time.Second,
	Transport:     &http.Transport{Proxy: nil},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// StartCursor starts only the bundled adapter. Trusting its local certificate
// and connecting the IDE remain separate, explicit user actions.
func StartCursor(ctx context.Context) (err error) {
	cursorProcess.Lock()
	defer cursorProcess.Unlock()
	if _, _, ok := provider.FindGroup("group/" + GroupID); !ok {
		return errors.New("save an AiHub Auto routing group first")
	}
	if cursorProcess.cmd != nil {
		select {
		case <-cursorProcess.done:
			cursorProcess.cmd = nil
		default:
			return configureCursor(ctx)
		}
	}
	listener, err := net.Listen("tcp", "127.0.0.1:3436")
	if err != nil {
		return errors.New("port 3436 is occupied; close the other adapter first")
	}
	listener.Close()
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	name := "aihub-cursor"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	at := filepath.Join(filepath.Dir(exe), "engines", name)
	if _, err := os.Stat(at); err != nil {
		return errors.New("the bundled Cursor adapter is missing; install the complete AiHub package")
	}
	data := filepath.Join(appdir.Config(), "cursor")
	if err := os.MkdirAll(data, 0700); err != nil {
		return err
	}
	log, err := os.OpenFile(filepath.Join(data, "adapter.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	var secret [32]byte
	if _, err := rand.Read(secret[:]); err != nil {
		log.Close()
		return err
	}
	token := hex.EncodeToString(secret[:])
	cmd := exec.Command(at)
	cmd.Env = append(cursorEnvironment(os.Environ()), "AIHUB_CURSOR_DATA_DIR="+data,
		"AIHUB_MANAGED_TOKEN="+token, "CURSOR_LISTEN_ADDR=127.0.0.1:3436")
	cmd.Stdout, cmd.Stderr = log, log
	hideCursorProcess(cmd)
	if err := cmd.Start(); err != nil {
		log.Close()
		return err
	}
	cursorProcess.cmd, cursorProcess.token = cmd, token
	done := make(chan struct{})
	cursorProcess.done = done
	go func() { _ = cmd.Wait(); _ = log.Close(); close(done) }()
	defer func() {
		if err != nil {
			_ = cmd.Process.Kill()
			<-done
			cursorProcess.cmd = nil
			cursorProcess.token = ""
		}
	}()
	startup, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	tick := time.NewTicker(200 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-startup.Done():
			return errors.New("Cursor adapter startup timed out or was cancelled; inspect cursor/adapter.log")
		case <-done:
			return errors.New("Cursor adapter exited during startup; inspect cursor/adapter.log")
		case <-tick.C:
			probe, stop := context.WithTimeout(startup, time.Second)
			_, check := cursorRequest(probe, http.MethodGet, "/api/models", nil)
			stop()
			if check == nil {
				return configureCursor(startup)
			}
		}
	}
}

func cursorEnvironment(env []string) []string {
	clean := make([]string, 0, len(env))
	for _, value := range env {
		name, _, _ := strings.Cut(value, "=")
		name = strings.ToUpper(name)
		if strings.HasPrefix(name, "CURSOR_") || name == "AIHUB_MANAGED_TOKEN" || name == "AIHUB_CURSOR_DATA_DIR" {
			continue
		}
		clean = append(clean, value)
	}
	return clean
}

func configureCursor(ctx context.Context) error {
	host, port, err := net.SplitHostPort(settings.GatewayAddr())
	if err != nil {
		return err
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	model := map[string]any{
		"display_name": "AiHub Auto", "group_name": "AiHub", "type": "openai",
		"base_url": "http://" + net.JoinHostPort(host, port), "api_key": gateway.Token,
		"tooltip_data": "AiHub automatic model routing", "model_id": "group/" + GroupID,
		"openai_endpoint": "/v1/responses",
	}
	data, err := cursorRequest(ctx, http.MethodGet, "/api/models", nil)
	if err != nil {
		return err
	}
	var saved []struct {
		Hash string `json:"model_hash"`
		ID   string `json:"model_id"`
	}
	if err := json.Unmarshal(data, &saved); err != nil {
		return errors.New("invalid Cursor model catalog")
	}
	for _, old := range saved {
		if old.ID == "group/"+GroupID {
			_, err = cursorRequest(ctx, http.MethodPut, "/api/models/"+old.Hash, model)
			return err
		}
	}
	_, err = cursorRequest(ctx, http.MethodPost, "/api/models", map[string]any{"models": []any{model}})
	return err
}

// Called while cursorProcess is held. The process token stays out of the UI.
func cursorRequest(ctx context.Context, method, path string, body any) (json.RawMessage, error) {
	var payload []byte
	if body != nil {
		payload, _ = json.Marshal(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, CursorAddress+"/__byok-api__"+path, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-AiHub-Token", cursorProcess.token)
	resp, err := cursorClient.Do(req)
	if err != nil {
		return nil, errors.New("Cursor adapter is not responding")
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode/100 != 2 {
		return nil, fmt.Errorf("Cursor adapter returned HTTP %d; inspect cursor/adapter.log", resp.StatusCode)
	}
	if len(data) == 0 {
		return json.RawMessage("{}"), nil
	}
	if !json.Valid(data) {
		return nil, errors.New("invalid Cursor adapter response")
	}
	return data, nil
}

func CursorAction(ctx context.Context, action string) (json.RawMessage, error) {
	cursorProcess.Lock()
	defer cursorProcess.Unlock()
	if cursorProcess.cmd == nil {
		if action == "status" {
			return json.RawMessage(`{"running":false}`), nil
		}
		return nil, errors.New("start AiHub's Cursor adapter first")
	}
	select {
	case <-cursorProcess.done:
		if action == "status" {
			return json.RawMessage(`{"running":false}`), nil
		}
		return nil, errors.New("Cursor adapter has exited; start it again")
	default:
	}
	switch action {
	case "status":
		return cursorRequest(ctx, http.MethodGet, "/api/harness/cursor/status", nil)
	case "certificate":
		return cursorRequest(ctx, http.MethodPost, "/api/harness/cursor/ca/initialize", nil)
	case "enable", "disable":
		return cursorRequest(ctx, http.MethodPut, "/api/harness/cursor/enabled", map[string]bool{"enabled": action == "enable"})
	default:
		return nil, errors.New("unknown Cursor action")
	}
}

// Restore the managed IDE settings before stopping a child we own.
func StopCursor(ctx context.Context) error {
	cursorProcess.Lock()
	defer cursorProcess.Unlock()
	if cursorProcess.cmd == nil {
		return nil
	}
	select {
	case <-cursorProcess.done:
	default:
		if _, err := cursorRequest(ctx, http.MethodPut, "/api/harness/cursor/enabled", map[string]bool{"enabled": false}); err != nil {
			return err
		}
		if err := cursorProcess.cmd.Process.Kill(); err != nil {
			return err
		}
		<-cursorProcess.done
	}
	cursorProcess.cmd, cursorProcess.token = nil, ""
	return nil
}
