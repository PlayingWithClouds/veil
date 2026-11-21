package searchrank

import (
	"context"
	"strings"

	"github.com/playingwithclouds/veil/internal/library"
	"github.com/playingwithclouds/veil/internal/schema"
	"github.com/playingwithclouds/veil/internal/searchtext"
)

// TasteMatcher rates how well media fits the user's taste, in [-1, 1].
type TasteMatcher interface {
	TasteMatches(ctx context.Context, refs []schema.RecordRef) (map[schema.RecordRef]float64, error)
}

// Ranker scores search results against the library and the user's taste.
type Ranker struct {
	library *library.Library
	taste   TasteMatcher
}

// New returns a ranker over the library and a taste matcher (nil for none).
func New(lib *library.Library, taste TasteMatcher) *Ranker {
	return &Ranker{library: lib, taste: taste}
}

// Understand reads a search text into what scoring needs: its words and the
// performers and studios it names.
func (r *Ranker) Understand(ctx context.Context, text string) (Intent, error) {
	query := searchtext.Parse(text)
	words := append([]string{}, query.Words...)
	for _, phrase := range query.Phrases {
		words = append(words, strings.Fields(phrase)...)
	}
	intent := Intent{Words: words, Performers: map[string]bool{}, Studios: map[string]bool{}}
	named, err := r.library.NamedIn(ctx, query.SiteText())
	if err != nil {
		return intent, err
	}
	for _, id := range named.Performers {
		intent.Performers[id] = true
	}
	for _, id := range named.Studios {
		intent.Studios[id] = true
	}
	return intent, nil
}

// Listed is one result to score: the record and its place in its site's answer.
type Listed struct {
	Ref          schema.RecordRef
	SitePosition int
}

// Scores rates results for an intent, keyed by reference. Videos are read
// with their runtime and resolution; other media by their text alone.
func (r *Ranker) Scores(ctx context.Context, intent Intent, results []Listed, videos map[string]*schema.Video) (map[schema.RecordRef]float64, error) {
	refs := make([]schema.RecordRef, 0, len(results))
	for _, result := range results {
		refs = append(refs, result.Ref)
	}
	texts, err := r.library.SearchedTexts(ctx, refs)
	if err != nil {
		return nil, err
	}
	taste, err := r.tasteMatches(ctx, refs)
	if err != nil {
		return nil, err
	}
	scores := make(map[schema.RecordRef]float64, len(results))
	for _, result := range results {
		candidate := Candidate{
			Title: texts[result.Ref].Title, FullText: texts[result.Ref].Full,
			SitePosition: result.SitePosition, Taste: taste[result.Ref],
		}
		describeVideo(&candidate, videos[result.Ref.Id])
		scores[result.Ref] = Score(intent, candidate)
	}
	return scores, nil
}

// tasteMatches asks the taste matcher, when there is one; without, every
// result fits taste alike.
func (r *Ranker) tasteMatches(ctx context.Context, refs []schema.RecordRef) (map[schema.RecordRef]float64, error) {
	if r.taste == nil {
		return map[schema.RecordRef]float64{}, nil
	}
	return r.taste.TasteMatches(ctx, refs)
}

// describeVideo adds what a video record tells beyond its text: credits,
// runtime and resolution.
func describeVideo(candidate *Candidate, video *schema.Video) {
	if video == nil {
		return
	}
	candidate.Performers = video.Performers
	if video.Studio != nil {
		candidate.Studio = *video.Studio
	}
	if video.DurationSeconds != nil {
		candidate.DurationSeconds = *video.DurationSeconds
	}
	if video.Height != nil {
		candidate.Height = int(*video.Height)
	}
}
