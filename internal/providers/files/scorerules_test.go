package main

import (
	"math"
	"testing"
)

func withScoreRules(t *testing.T, rules []ScoreRule) {
	t.Helper()

	previous := scoreRules
	scoreRules = compileScoreRules(rules)
	t.Cleanup(func() { scoreRules = previous })
}

func TestApplyScoreRulesAdd(t *testing.T) {
	withScoreRules(t, []ScoreRule{
		{Pattern: `\.code-workspace$`, Add: 40},
	})

	if got := applyScoreRules(100, "/home/user/proj/proj.code-workspace"); got != 140 {
		t.Errorf("matching path: got %d, want 140", got)
	}

	if got := applyScoreRules(100, "/home/user/proj/"); got != 100 {
		t.Errorf("non-matching path: got %d, want 100", got)
	}
}

func TestApplyScoreRulesMultiplyDefaultsToOne(t *testing.T) {
	withScoreRules(t, []ScoreRule{
		{Pattern: `\.md$`, Add: 10},
	})

	// Multiply omitted (0) must not zero the score.
	if got := applyScoreRules(100, "/home/user/notes.md"); got != 110 {
		t.Errorf("got %d, want 110", got)
	}
}

func TestApplyScoreRulesMultiplyThenAddInOrder(t *testing.T) {
	withScoreRules(t, []ScoreRule{
		{Pattern: `\.md$`, Multiply: 1.5, Add: 10},
		{Pattern: `notes`, Add: -5},
	})

	// (100*1.5 + 10) - 5 = 155
	if got := applyScoreRules(100, "/home/user/notes.md"); got != 155 {
		t.Errorf("got %d, want 155", got)
	}
}

func TestApplyScoreRulesDirectoryDemotion(t *testing.T) {
	withScoreRules(t, []ScoreRule{
		{Pattern: `/$`, Add: -30},
	})

	if got := applyScoreRules(100, "/home/user/proj/"); got != 70 {
		t.Errorf("directory: got %d, want 70", got)
	}

	if got := applyScoreRules(100, "/home/user/proj/file.txt"); got != 100 {
		t.Errorf("file: got %d, want 100", got)
	}
}

func TestCompileScoreRulesSkipsInvalid(t *testing.T) {
	compiled := compileScoreRules([]ScoreRule{
		{Pattern: `[`, Add: 10},          // invalid regexp
		{Pattern: ``, Add: 10},           // empty pattern
		{Pattern: `\.md$`, Multiply: -1}, // negative multiplier
		{Pattern: `\.txt$`, Add: 5},      // valid
	})

	if len(compiled) != 1 {
		t.Fatalf("got %d compiled rules, want 1", len(compiled))
	}
}

func TestApplyScoreRulesClamps(t *testing.T) {
	withScoreRules(t, []ScoreRule{
		{Pattern: `.*`, Multiply: 1000, Add: 1000},
	})

	if got := applyScoreRules(math.MaxInt32, "/x"); got != math.MaxInt32 {
		t.Errorf("upper clamp: got %d, want %d", got, math.MaxInt32)
	}

	if got := applyScoreRules(math.MinInt32, "/x"); got != math.MinInt32 {
		t.Errorf("lower clamp: got %d, want %d", got, math.MinInt32)
	}
}

func TestBasenameOf(t *testing.T) {
	cases := map[string]string{
		"/home/user/dotfiles/dotfiles.code-workspace": "dotfiles.code-workspace",
		"/home/user/dotfiles/":                        "dotfiles",
		"/home/user/dotfiles":                         "dotfiles",
		"file.txt":                                    "file.txt",
	}
	for path, want := range cases {
		if got := basenameOf(path); got != want {
			t.Errorf("basenameOf(%q) = %q, want %q", path, got, want)
		}
	}
}

func TestApplyBasenameBonus(t *testing.T) {
	if got := applyBasenameBonus(197, 218, 1); got != 415 {
		t.Errorf("weight 1: got %d, want 415", got)
	}

	if got := applyBasenameBonus(197, 218, 0.5); got != 306 {
		t.Errorf("weight 0.5: got %d, want 306", got)
	}

	if got := applyBasenameBonus(197, 218, 0); got != 197 {
		t.Errorf("weight 0 disables: got %d, want 197", got)
	}

	if got := applyBasenameBonus(197, 0, 1); got != 197 {
		t.Errorf("no basename match: got %d, want 197", got)
	}

	if got := applyBasenameBonus(197, -10, 1); got != 197 {
		t.Errorf("negative basename score: got %d, want 197", got)
	}
}
