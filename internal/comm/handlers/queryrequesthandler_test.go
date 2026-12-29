package handlers

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/abenz1267/elephant/v2/pkg/common"
	"github.com/abenz1267/elephant/v2/pkg/pb/pb"
)

func TestApplyProviderScoreOffsets(t *testing.T) {
	dir := t.TempDir()
	cfgDir := filepath.Join(dir, "elephant")
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	err := os.WriteFile(filepath.Join(cfgDir, "elephant.toml"),
		[]byte("provider_score_offsets = { desktopapplications = 300 }\n"), 0o644)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", dir)
	common.LoadGlobalConfig()

	entries := []*pb.QueryResponse_Item{
		{Provider: "desktopapplications", Text: "GitHub", Score: 180},
		{Provider: "files", Text: "github.com", Score: 380},
	}
	applyProviderScoreOffsets(entries, "github")
	if entries[0].Score != 480 {
		t.Fatalf("app score = %d, want 480", entries[0].Score)
	}
	if entries[1].Score != 380 {
		t.Fatalf("file score = %d, want 380 (unchanged)", entries[1].Score)
	}

	// Empty query must not be offset (ordering is encoded in scores there).
	applyProviderScoreOffsets(entries, "")
	if entries[0].Score != 480 {
		t.Fatalf("empty query changed app score to %d", entries[0].Score)
	}
}
