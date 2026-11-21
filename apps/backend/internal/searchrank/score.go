// Package searchrank ranks search results the way the user would: how well a
// result answers the query first, then how well it fits their taste, where
// the site placed it and how good a watch it is. Results from different
// sites become comparable, so a search is one ranked list rather than sites
// taking turns.
package searchrank

import (
	"strings"

	"github.com/playingwithclouds/veil/internal/names"
)

// How much each part counts towards a score; they add up to 1.
const (
	weightRelevance    = 0.55
	weightTaste        = 0.25
	weightSitePosition = 0.12
	weightQuality      = 0.08
)

// How much each part of relevance counts; they add up to 1.
const (
	relevanceTitleWords = 0.45
	relevanceAllWords   = 0.20
	relevancePhrase     = 0.15
	relevanceCredits    = 0.20
)

// sitePositionHalf is the place in a site's own answer at which its
// position counts half.
const sitePositionHalf = 10.0

// Intent is what a search asks for, as scoring reads it.
type Intent struct {
	// Words are the query's words, folded as names.TextWords spells them.
	Words []string
	// Performers and Studios are the library records the query names.
	Performers map[string]bool
	Studios    map[string]bool
}

// Candidate is one result as scoring reads it.
type Candidate struct {
	Title string
	// FullText is the title with the studio, performer and tag names.
	FullText   string
	Performers []string
	Studio     string
	// SitePosition is the result's place in its site's answer, 0 first.
	SitePosition int
	// Taste is how well it fits the user's taste, in [-1, 1].
	Taste           float64
	DurationSeconds float64
	Height          int
}

// Score rates a candidate for an intent, in [0, 1], best highest.
func Score(intent Intent, candidate Candidate) float64 {
	score := weightRelevance * relevance(intent, candidate)
	score += weightTaste * (candidate.Taste + 1) / 2
	score += weightSitePosition * sitePositionScore(candidate.SitePosition)
	score += weightQuality * quality(candidate)
	return score
}

// relevance is how well a candidate answers the query, in [0, 1]: its title
// holding the words, its credits and tags holding them, its title holding
// the whole query in order, and crediting what the query names.
func relevance(intent Intent, candidate Candidate) float64 {
	if len(intent.Words) == 0 {
		return relevanceCredits * creditMatch(intent, candidate)
	}
	titleWords := names.TextWords(candidate.Title)
	score := relevanceTitleWords * wordCoverage(intent.Words, titleWords)
	score += relevanceAllWords * wordCoverage(intent.Words, names.TextWords(candidate.FullText))
	if containsRun(titleWords, intent.Words) {
		score += relevancePhrase
	}
	score += relevanceCredits * creditMatch(intent, candidate)
	return score
}

// wordCoverage is the share of words that start one of text's words ("mal"
// counts for "malkova").
func wordCoverage(words, text []string) float64 {
	found := 0
	for _, word := range words {
		if startsAny(text, word) {
			found++
		}
	}
	return float64(found) / float64(len(words))
}

// startsAny reports whether one of text's words starts with prefix.
func startsAny(text []string, prefix string) bool {
	for _, word := range text {
		if strings.HasPrefix(word, prefix) {
			return true
		}
	}
	return false
}

// containsRun reports whether text holds run word for word, in order.
func containsRun(text, run []string) bool {
	if len(run) < 2 {
		return false
	}
	padded := " " + strings.Join(text, " ") + " "
	return strings.Contains(padded, " "+strings.Join(run, " ")+" ")
}

// creditMatch is 1 when a candidate credits a performer the query names, a
// little less for the studio it names, and 0 when it credits neither or the
// query names nothing.
func creditMatch(intent Intent, candidate Candidate) float64 {
	for _, performer := range candidate.Performers {
		if intent.Performers[performer] {
			return 1
		}
	}
	if candidate.Studio != "" && intent.Studios[candidate.Studio] {
		return 0.8
	}
	return 0
}

// sitePositionScore turns a site's ranking of its own results into [0, 1]:
// the site's first result counts most.
func sitePositionScore(position int) float64 {
	return 1 / (1 + float64(position)/sitePositionHalf)
}

// quality rates runtime and resolution, in [0, 1]; unknown counts as average.
func quality(candidate Candidate) float64 {
	return (runtimeQuality(candidate.DurationSeconds) + resolutionQuality(candidate.Height)) / 2
}

// runtimeQuality prefers full scenes over teasers and clips.
func runtimeQuality(seconds float64) float64 {
	switch {
	case seconds <= 0:
		return 0.5
	case seconds < 3*60:
		return 0.1
	case seconds < 8*60:
		return 0.5
	}
	return 1
}

// resolutionQuality prefers HD.
func resolutionQuality(height int) float64 {
	switch {
	case height <= 0:
		return 0.5
	case height >= 1080:
		return 1
	case height >= 720:
		return 0.75
	}
	return 0.4
}
