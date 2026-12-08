// Package aihub joins the model router and Cursor BYOK's model pool.
package aihub

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/yetone/magpie/internal/provider"
	"github.com/yetone/magpie/internal/settings"
)

const GroupID = "aihub-auto"

type Setup struct {
	URL        string `json:"url"`
	Key        string `json:"key"`
	Strong     string `json:"strong"`
	Fast       string `json:"fast"`
	Classifier string `json:"classifier"`
}

type Pool struct {
	URL    string   `json:"url"`
	Models []string `json:"models"`
	Group  string   `json:"group,omitempty"`
}

// Discover validates a pool without saving keys or making inference calls.
func Discover(ctx context.Context, in Setup) (Pool, error) {
	root, err := poolRoot(in.URL)
	if err != nil {
		return Pool{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, root+"/v1/models", nil)
	if err != nil {
		return Pool{}, errors.New("invalid model catalog address")
	}
	if in.Key != "" {
		req.Header.Set("Authorization", "Bearer "+in.Key)
	}
	client := &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse // never forward the key to another host
	}}
	resp, err := client.Do(req)
	if err != nil {
		return Pool{}, errors.New("model pool is unreachable; check its address and whether it is running")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Pool{}, fmt.Errorf("model catalog returned HTTP %d; check the external API switch and key", resp.StatusCode)
	}
	const limit = 4 << 20
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || len(body) > limit {
		return Pool{}, errors.New("model catalog is unreadable or too large")
	}
	var catalog struct {
		Data []struct{ ID string } `json:"data"`
	}
	if json.Unmarshal(body, &catalog) != nil {
		return Pool{}, errors.New("model pool returned an invalid catalog")
	}
	pool := Pool{URL: root}
	for _, m := range catalog.Data {
		id := strings.TrimSpace(m.ID)
		if id != "" && !slices.Contains(pool.Models, id) {
			pool.Models = append(pool.Models, id)
		}
	}
	if len(pool.Models) == 0 {
		return Pool{}, errors.New("model pool has no available models")
	}
	return pool, nil
}

// Connect uses explicit model choices rather than guessing quality from price.
func Connect(ctx context.Context, in Setup) (Pool, error) {
	pool, err := Discover(ctx, in)
	if err != nil {
		return Pool{}, err
	}
	if (in.Strong == "") != (in.Fast == "") {
		return Pool{}, errors.New("choose both capable and economical models")
	}
	if in.Classifier == "" {
		in.Classifier = in.Fast
	}
	for _, id := range []string{in.Strong, in.Fast, in.Classifier} {
		if id != "" && !slices.Contains(pool.Models, id) {
			return Pool{}, fmt.Errorf("selected model %q is absent from the pool", id)
		}
	}
	if in.Strong != "" && in.Strong == in.Fast {
		return Pool{}, errors.New("choose different capable and economical models")
	}
	p := provider.Provider{ID: "cursor-byok", Name: "Cursor BYOK", Preset: "cursor-byok",
		Key: in.Key, Chat: pool.URL + "/v1", Responses: pool.URL + "/v1", Anthropic: pool.URL, Models: pool.Models}
	if old, err := provider.Find(p.ID); err == nil {
		p = *old
		p.Key, p.Chat, p.Responses, p.Anthropic, p.Models = in.Key, pool.URL+"/v1", pool.URL+"/v1", pool.URL, pool.Models
	}
	if err := provider.Save(p); err != nil {
		return Pool{}, err
	}
	if in.Strong == "" {
		return pool, nil
	}
	member := func(id string) string { return p.ID + "/" + id }
	g := provider.Group{ID: GroupID, Name: "AiHub Auto", Routing: provider.Ordered,
		Members: []string{member(in.Strong), member(in.Fast)}, Classifier: member(in.Classifier),
		Rules: []provider.Rule{
			{Use: member(in.Fast), Compact: true},
			{Use: member(in.Strong), Intent: provider.IntentHard},
			{Use: member(in.Fast), Intent: provider.IntentEasy},
		}}
	if err := provider.SaveGroup(g); err != nil {
		return pool, fmt.Errorf("pool saved, but automatic routing needs attention: %w", err)
	}
	pool.Group = "group/" + GroupID
	return pool, nil
}

func poolRoot(raw string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		raw = "http://127.0.0.1:61702/byok"
	}
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") ||
		u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", errors.New("use an HTTP(S) pool address without embedded credentials, query or fragment")
	}
	u.Path = strings.TrimSuffix(strings.TrimRight(u.Path, "/"), "/v1")
	_, gatewayPort, _ := net.SplitHostPort(settings.GatewayAddr())
	host := strings.ToLower(u.Hostname())
	ip := net.ParseIP(host)
	if (host == "localhost" || host == "0.0.0.0" || (ip != nil && (ip.IsLoopback() || ip.IsUnspecified()))) &&
		(u.Port() == gatewayPort || u.Port() == "3436") {
		return "", errors.New("the model pool must be upstream of AiHub; its own gateway and Cursor adapter would create a routing loop")
	}
	return strings.TrimRight(u.String(), "/"), nil
}
