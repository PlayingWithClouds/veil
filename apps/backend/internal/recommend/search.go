package recommend

import (
	"context"
	"sync"
	"time"

	"github.com/playingwithclouds/veil/internal/schema"
)

// searchProfileTTL is how long search reuses one taste profile: a search
// scores every batch of every site, and the profile takes several queries.
const searchProfileTTL = 2 * time.Minute

// searchProfileCache keeps the profile search results are scored against.
type searchProfileCache struct {
	mutex   sync.Mutex
	builtAt time.Time
	taste   *profile
}

// TasteMatches is how well each referenced video or gallery fits the user's
// taste, in [-1, 1] (performers, tags, studio, site and runtime, as the feed
// weighs them); 0 for everything while the profile is empty. Other kinds and
// missing records are left out.
func (e *Engine) TasteMatches(ctx context.Context, refs []schema.RecordRef) (map[schema.RecordRef]float64, error) {
	taste, err := e.searchProfile(ctx)
	if err != nil {
		return nil, err
	}
	features, err := e.loadFeatures(ctx, refs)
	if err != nil {
		return nil, err
	}
	matches := make(map[schema.RecordRef]float64, len(features))
	for ref, item := range features {
		if taste.empty() {
			matches[ref] = 0
			continue
		}
		matches[ref] = affinityMatch(item, taste)
	}
	return matches, nil
}

// searchProfile returns the taste profile, rebuilt when older than searchProfileTTL.
func (e *Engine) searchProfile(ctx context.Context) (*profile, error) {
	e.searchTaste.mutex.Lock()
	defer e.searchTaste.mutex.Unlock()
	now := e.now()
	if e.searchTaste.taste != nil && now.Sub(e.searchTaste.builtAt) < searchProfileTTL {
		return e.searchTaste.taste, nil
	}
	taste, _, _, err := e.profileAt(ctx, now)
	if err != nil {
		return nil, err
	}
	e.searchTaste.taste = taste
	e.searchTaste.builtAt = now
	return taste, nil
}
