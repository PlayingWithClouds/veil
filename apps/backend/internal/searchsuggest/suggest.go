// Package searchsuggest proposes what the user may be about to search while
// they type: the JAV code they typed, their own earlier searches, and the
// performers, studios and tags of the library whose names match.
package searchsuggest

import (
	"context"
	"sort"
	"strings"

	"github.com/playingwithclouds/veil/internal/library"
	"github.com/playingwithclouds/veil/internal/names"
	"github.com/playingwithclouds/veil/internal/searchquery"
	"github.com/playingwithclouds/veil/internal/user"
)

// Kind is what a suggestion is.
type Kind string

const (
	KindCode      Kind = "code"
	KindRecent    Kind = "recent"
	KindPerformer Kind = "performer"
	KindStudio    Kind = "studio"
	KindTag       Kind = "tag"
)

// How many suggestions of each kind a list holds at most.
const (
	maxRecent       = 3
	maxRecentAlone  = 8
	maxPerformers   = 4
	maxStudios      = 2
	maxTags         = 3
	recentReadLimit = 50
	defaultLimit    = 10
)

// Suggestion is one proposed search: the text to search and what it is.
type Suggestion struct {
	Text string
	Kind Kind
	// RecordID is the performer, studio or tag suggested; empty for others.
	RecordID string
}

// Suggester proposes searches from the library and the user's history.
type Suggester struct {
	library *library.Library
	user    *user.Service
}

// New returns a suggester over the library and the user's event log.
func New(lib *library.Library, users *user.Service) *Suggester {
	return &Suggester{library: lib, user: users}
}

// Suggest proposes up to limit searches for what the user typed so far: the
// JAV code it names, matching earlier searches, then performers, studios and
// tags whose name matches, names starting with the text first. With nothing
// typed, the recent searches alone.
func (s *Suggester) Suggest(ctx context.Context, text string, limit int) ([]Suggestion, error) {
	if limit <= 0 {
		limit = defaultLimit
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return s.recent(ctx, "", maxRecentAlone)
	}
	suggestions := []Suggestion{}
	if code, found := searchquery.FindCode(text); found {
		suggestions = append(suggestions, Suggestion{Text: code.String(), Kind: KindCode})
	}
	recent, err := s.recent(ctx, text, maxRecent)
	if err != nil {
		return nil, err
	}
	suggestions = append(suggestions, recent...)
	named, err := s.named(ctx, text)
	if err != nil {
		return nil, err
	}
	suggestions = append(suggestions, named...)
	return firstUnique(suggestions, limit), nil
}

// recent returns up to limit earlier searches containing text, newest first.
func (s *Suggester) recent(ctx context.Context, text string, limit int) ([]Suggestion, error) {
	searches, err := s.user.RecentSearches(ctx, recentReadLimit)
	if err != nil {
		return nil, err
	}
	key := names.Key(text)
	suggestions := []Suggestion{}
	for _, search := range searches {
		if len(suggestions) >= limit {
			break
		}
		searchKey := names.Key(search)
		if searchKey == key || !strings.Contains(searchKey, key) {
			continue
		}
		suggestions = append(suggestions, Suggestion{Text: search, Kind: KindRecent})
	}
	return suggestions, nil
}

// named returns the performers, studios and tags whose name or alias
// contains text.
func (s *Suggester) named(ctx context.Context, text string) ([]Suggestion, error) {
	performers, err := s.library.Performers(ctx, library.NameFilter{Text: text, Limit: maxPerformers * 3})
	if err != nil {
		return nil, err
	}
	studios, err := s.library.Studios(ctx, library.NameFilter{Text: text, Limit: maxStudios * 3})
	if err != nil {
		return nil, err
	}
	tags, err := s.library.Tags(ctx, library.NameFilter{Text: text, Limit: maxTags * 3})
	if err != nil {
		return nil, err
	}
	suggestions := []Suggestion{}
	for _, performer := range performers {
		suggestions = append(suggestions, Suggestion{Text: performer.Name, Kind: KindPerformer, RecordID: performer.Id})
	}
	suggestions = prefixFirst(suggestions, text, maxPerformers)
	studioSuggestions := []Suggestion{}
	for _, studio := range studios {
		studioSuggestions = append(studioSuggestions, Suggestion{Text: studio.Name, Kind: KindStudio, RecordID: studio.Id})
	}
	suggestions = append(suggestions, prefixFirst(studioSuggestions, text, maxStudios)...)
	tagSuggestions := []Suggestion{}
	for _, tag := range tags {
		tagSuggestions = append(tagSuggestions, Suggestion{Text: tag.Name, Kind: KindTag, RecordID: tag.Id})
	}
	return append(suggestions, prefixFirst(tagSuggestions, text, maxTags)...), nil
}

// prefixFirst keeps the first limit suggestions, those whose text starts
// with what was typed ahead of those only containing it.
func prefixFirst(suggestions []Suggestion, text string, limit int) []Suggestion {
	key := names.Key(text)
	sort.SliceStable(suggestions, func(left, right int) bool {
		return startsWith(suggestions[left].Text, key) && !startsWith(suggestions[right].Text, key)
	})
	if len(suggestions) > limit {
		return suggestions[:limit]
	}
	return suggestions
}

// startsWith reports whether a name, folded, starts with key.
func startsWith(name, key string) bool {
	return strings.HasPrefix(names.Key(name), key)
}

// firstUnique keeps the first limit suggestions, each text once.
func firstUnique(suggestions []Suggestion, limit int) []Suggestion {
	seen := map[string]bool{}
	unique := []Suggestion{}
	for _, suggestion := range suggestions {
		key := names.Key(suggestion.Text)
		if seen[key] {
			continue
		}
		seen[key] = true
		unique = append(unique, suggestion)
		if len(unique) >= limit {
			break
		}
	}
	return unique
}
