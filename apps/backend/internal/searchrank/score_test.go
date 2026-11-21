package searchrank

import "testing"

// TestScoreRelevanceFirst ranks a title holding the whole query above one
// holding part of it, even when the partial one fits taste better.
func TestScoreRelevanceFirst(t *testing.T) {
	intent := Intent{Words: []string{"blonde", "office", "anal"}}
	full := Score(intent, Candidate{Title: "Blonde office anal", SitePosition: 15})
	partial := Score(intent, Candidate{Title: "Blonde in the office", SitePosition: 0, Taste: 0.6})
	if full <= partial {
		t.Errorf("full match %.3f should beat partial match %.3f", full, partial)
	}
}

// TestScoreCredits ranks a result crediting the named performer above one
// that only has the name somewhere in its title.
func TestScoreCredits(t *testing.T) {
	intent := Intent{Words: []string{"riley", "reid"}, Performers: map[string]bool{"riley": true}}
	credited := Score(intent, Candidate{Title: "Riley Reid hotel", FullText: "Riley Reid hotel Riley Reid", Performers: []string{"riley"}})
	named := Score(intent, Candidate{Title: "Riley Reid lookalike hotel", FullText: "Riley Reid lookalike hotel"})
	if credited <= named {
		t.Errorf("credited %.3f should beat merely named %.3f", credited, named)
	}
}

// TestScoreTasteBreaksTies prefers the result fitting taste when both answer the query alike.
func TestScoreTasteBreaksTies(t *testing.T) {
	intent := Intent{Words: []string{"massage"}}
	liked := Score(intent, Candidate{Title: "Massage", Taste: 0.8})
	disliked := Score(intent, Candidate{Title: "Massage", Taste: -0.8})
	if liked <= disliked {
		t.Errorf("liked %.3f should beat disliked %.3f", liked, disliked)
	}
}

// TestScoreQualityPrefersFullScenes rates a full HD scene above a short low-resolution clip.
func TestScoreQualityPrefersFullScenes(t *testing.T) {
	intent := Intent{Words: []string{"massage"}}
	scene := Score(intent, Candidate{Title: "Massage", DurationSeconds: 1800, Height: 1080})
	clip := Score(intent, Candidate{Title: "Massage", DurationSeconds: 90, Height: 360})
	if scene <= clip {
		t.Errorf("scene %.3f should beat clip %.3f", scene, clip)
	}
}
