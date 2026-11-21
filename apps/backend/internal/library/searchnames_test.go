package library

import (
	"context"
	"slices"
	"testing"

	"github.com/playingwithclouds/veil/internal/schema"
)

// TestNamedInFindsPerformersAndStudios reads the performers and studios a
// search names, and keeps a one-word performer name to one-word searches.
func TestNamedInFindsPerformersAndStudios(t *testing.T) {
	ctx := context.Background()
	library := openTestLibrary(t)
	riley, err := library.CreateNamed(ctx, schema.RecordKindPerformer, "Riley Reid")
	if err != nil {
		t.Fatal(err)
	}
	anna, err := library.CreateNamed(ctx, schema.RecordKindPerformer, "Anna")
	if err != nil {
		t.Fatal(err)
	}
	studio, err := library.CreateNamed(ctx, schema.RecordKindStudio, "Brazzers")
	if err != nil {
		t.Fatal(err)
	}

	named, err := library.NamedIn(ctx, "brazzers riley reid anna massage")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(named.Performers, []string{riley}) || !slices.Equal(named.Studios, []string{studio}) {
		t.Errorf("named = %+v, want Riley Reid and Brazzers only", named)
	}

	alone, err := library.NamedIn(ctx, "Anna")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(alone.Performers, []string{anna}) {
		t.Errorf("named = %+v, want Anna on her own", alone)
	}
}
