package main

import (
	"log/slog"
	"math"
	"regexp"
	"strings"
)

// ScoreRule adjusts the fuzzy score of paths matching Pattern.
//
// Rules are applied in config order to every matching path:
// score = score*Multiply + Add. A Multiply of 0 (the default when
// omitted) means 1, i.e. no scaling. Negative multipliers are
// rejected at load time, because fuzzy scores can be negative for
// weak matches and a negative multiplier would invert the ranking
// instead of demoting the path. Use a large negative Add to push
// paths down.
//
// Additive adjustments are the predictable knob: fzf scores grow
// with query length (roughly 16 points per matched character plus
// bonuses), so a fixed Add behaves like a fixed handicap, e.g.
// "+40" wins ties against same-named entries and a bit more.
// Multiply scales with match quality instead, so its effect grows
// with longer queries and it also scales the distance to min_score.
type ScoreRule struct {
	Pattern  string  `koanf:"pattern" desc:"regexp matched against the full path" default:""`
	Add      int32   `koanf:"add" desc:"points added to the score when pattern matches" default:"0"`
	Multiply float64 `koanf:"multiply" desc:"score multiplier when pattern matches. 0 means 1 (no scaling)" default:"0"`
}

type compiledScoreRule struct {
	re       *regexp.Regexp
	add      int32
	multiply float64
}

var scoreRules []compiledScoreRule

func compileScoreRules(rules []ScoreRule) []compiledScoreRule {
	compiled := make([]compiledScoreRule, 0, len(rules))

	for _, rule := range rules {
		if rule.Pattern == "" {
			slog.Error(Name, "score_rules", "empty pattern, rule skipped")
			continue
		}

		if rule.Multiply < 0 {
			slog.Error(Name, "score_rules", "negative multiply, rule skipped", "pattern", rule.Pattern)
			continue
		}

		re, err := regexp.Compile(rule.Pattern)
		if err != nil {
			slog.Error(Name, "score_rules", err, "pattern", rule.Pattern)
			continue
		}

		multiply := rule.Multiply
		if multiply == 0 {
			multiply = 1
		}

		compiled = append(compiled, compiledScoreRule{
			re:       re,
			add:      rule.Add,
			multiply: multiply,
		})
	}

	return compiled
}

// basenameOf returns the last path segment, ignoring a trailing
// slash for directories.
func basenameOf(path string) string {
	trimmed := strings.TrimSuffix(path, "/")
	if i := strings.LastIndex(trimmed, "/"); i >= 0 {
		return trimmed[i+1:]
	}

	return trimmed
}

// applyBasenameBonus adds weight*basenameScore to score. The full
// path fuzzy match alone cannot distinguish "query matches the file
// name" from "query matches a parent directory": fzf scores the
// first good alignment in the path, so every file under a matching
// directory ties. Scoring the basename separately and adding it
// breaks that tie in favour of name matches. A non-positive
// basename score (no match, or a match too weak to score) and a
// non-positive weight add nothing; weight 0 disables the bonus.
func applyBasenameBonus(score, basenameScore int32, weight float64) int32 {
	if weight <= 0 || basenameScore <= 0 {
		return score
	}

	adjusted := float64(score) + weight*float64(basenameScore)
	if adjusted > math.MaxInt32 {
		return math.MaxInt32
	}

	return int32(math.Round(adjusted))
}

// applyScoreRules returns the adjusted score for path. It is only
// called for non-empty queries: the empty-query score encodes
// recency order (1000000000-k), where neither addition nor
// multiplication would mean anything.
func applyScoreRules(score int32, path string) int32 {
	adjusted := float64(score)

	for _, rule := range scoreRules {
		if rule.re.MatchString(path) {
			adjusted = adjusted*rule.multiply + float64(rule.add)
		}
	}

	if adjusted > math.MaxInt32 {
		return math.MaxInt32
	}

	if adjusted < math.MinInt32 {
		return math.MinInt32
	}

	return int32(math.Round(adjusted))
}
