package searchsuggest

import "testing"

// TestPrefixFirst puts names starting with the typed text ahead of names
// only containing it, and keeps the limit.
func TestPrefixFirst(t *testing.T) {
	suggestions := []Suggestion{{Text: "Kenzie Anne"}, {Text: "Anna Claire Clouds"}, {Text: "Joanna Angel"}, {Text: "Anny Aurora"}}
	ordered := prefixFirst(suggestions, "ann", 3)
	if len(ordered) != 3 || ordered[0].Text != "Anna Claire Clouds" || ordered[1].Text != "Anny Aurora" {
		t.Errorf("ordered = %+v, want the names starting with ann first", ordered)
	}
}

// TestFirstUnique drops a suggestion whose text an earlier one has, however cased.
func TestFirstUnique(t *testing.T) {
	suggestions := []Suggestion{{Text: "riley reid", Kind: KindRecent}, {Text: "Riley Reid", Kind: KindPerformer}, {Text: "Riley Star", Kind: KindPerformer}}
	unique := firstUnique(suggestions, 10)
	if len(unique) != 2 || unique[0].Kind != KindRecent || unique[1].Text != "Riley Star" {
		t.Errorf("unique = %+v", unique)
	}
}
