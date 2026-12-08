package update

import (
	"context"
	"testing"
)

func TestAiHubDoesNotUseUpstreamReleaseFeed(t *testing.T) {
	t.Setenv("AIHUB_UPDATE_FEED", "")
	t.Setenv("MAGPIE_UPDATE_FEED", "")
	if Feed() != "" {
		t.Fatal("AiHub inherited upstream release feed")
	}
	if _, err := Latest(context.Background()); err == nil {
		t.Fatal("unconfigured AiHub updater accepted an upstream release")
	}
}
