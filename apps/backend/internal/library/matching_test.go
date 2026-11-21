package library

import (
	"context"
	"testing"

	"github.com/playingwithclouds/veil/internal/plugins"
	"github.com/playingwithclouds/veil/internal/schema"
	"github.com/playingwithclouds/veil/internal/searchquery"
)

// TestMatchingNarrowsStories keeps only the listed stories a search's filter
// matches, in their order.
func TestMatchingNarrowsStories(t *testing.T) {
	ctx := context.Background()
	library := openTestLibrary(t)
	refs := []schema.RecordRef{}
	for _, title := range []string{"Summer at the lake", "Office hours", "Lake house"} {
		ref, err := library.IngestListed(ctx, "site", plugins.DiscoveredItem{
			MediaType: plugins.MediaTypeStory, ExternalID: title, SourceURL: "https://site.test/" + title, Title: title,
		})
		if err != nil {
			t.Fatal(err)
		}
		refs = append(refs, ref)
	}

	text := "lake"
	matching, err := library.Matching(ctx, refs, schema.Filter{Text: &text})
	if err != nil {
		t.Fatal(err)
	}
	if len(matching) != 2 || matching[0] != refs[0] || matching[1] != refs[2] {
		t.Errorf("matching = %+v, want the first and last of %+v", matching, refs)
	}
}

// TestMatchingTitleKeepsCodedVideos keeps the listed videos whose title the
// check accepts, and lets performers through.
func TestMatchingTitleKeepsCodedVideos(t *testing.T) {
	ctx := context.Background()
	library := openTestLibrary(t)
	refs := []schema.RecordRef{}
	for _, title := range []string{"MISM-240 Throat", "Japanese teen", "[mism240] again"} {
		ref, err := library.IngestListed(ctx, "site", plugins.DiscoveredItem{
			MediaType: plugins.MediaTypeScene, ExternalID: title, SourceURL: "https://site.test/" + title, Title: title,
		})
		if err != nil {
			t.Fatal(err)
		}
		refs = append(refs, ref)
	}
	performer := schema.RecordRef{Kind: schema.RecordKindPerformer, Id: "someone"}
	code, _ := searchquery.FindCode("MISM-240")
	matching, err := library.MatchingTitle(ctx, append(refs, performer), code.In)
	if err != nil {
		t.Fatal(err)
	}
	if len(matching) != 3 || matching[0] != refs[0] || matching[1] != refs[2] || matching[2] != performer {
		t.Errorf("matching = %+v, want the coded videos and the performer", matching)
	}
}
