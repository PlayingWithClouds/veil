package pipeline

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/playingwithclouds/veil/internal/cache"
	"github.com/playingwithclouds/veil/internal/plugins"
	"github.com/playingwithclouds/veil/internal/schema"
	"github.com/playingwithclouds/veil/internal/searchquery"
	"github.com/playingwithclouds/veil/internal/searchtext"
)

// searchFresh is how long a site's answer to a search page is shown again
// instead of asking the site.
const searchFresh = 6 * time.Hour

// emptySearchFresh is how long a site's empty answer is shown again: short,
// since an empty answer is often a failure the plugin didn't report.
const emptySearchFresh = 5 * time.Minute

// SearchBatch is part of one site's answer to a search page.
type SearchBatch struct {
	Plugin string
	Refs   []schema.RecordRef
	// Stored: the answer is the one the site gave within searchFresh, not asked now.
	Stored bool
	// Final: the site's last batch for this page.
	Final bool
	// Exhausted: the site has no further pages for this search.
	Exhausted bool
	// Returned: how many results the site gave in this batch, before a filter.
	Returned int
}

// SearchPage is one page of a search: limit items per site, page 0 first.
type SearchPage struct {
	Query string
	Page  int
	Limit int
	// Content, when set, asks only the sites carrying that kind of content
	// (plugins.Content*), and a plugin carrying several only its sites of it.
	Content string
	// Sites, when set, are the hosts of the plugin's sites to ask
	// (plugins.ListArgs.Sites); set per plugin from a filter's sources.
	Sites []string
}

// sourcePicks is what a filter's sources pick: whole plugins by name, and
// single sites of a plugin as "plugin/host" ("kvs/cloudbate.com").
type sourcePicks struct {
	whole map[string]bool
	sites map[string][]string
}

// pickSources reads a filter's sources.
func pickSources(sources []string) sourcePicks {
	picks := sourcePicks{whole: map[string]bool{}, sites: map[string][]string{}}
	for _, source := range sources {
		plugin, host, isSite := strings.Cut(source, "/")
		if !isSite {
			picks.whole[plugin] = true
			continue
		}
		picks.sites[plugin] = append(picks.sites[plugin], host)
	}
	for plugin := range picks.whole {
		// The whole plugin is asked, so none of its sites are singled out.
		delete(picks.sites, plugin)
	}
	return picks
}

// picked reports whether the plugin, or any of its sites, is picked.
func (picks sourcePicks) picked(plugin string) bool {
	return picks.whole[plugin] || len(picks.sites[plugin]) > 0
}

// storedAnswer is a site's answer to a search page as the cache keeps it.
type storedAnswer struct {
	Refs      []schema.RecordRef `json:"refs"`
	Exhausted bool               `json:"exhausted"`
}

// SearchStream asks every active plugin that lists entity (and carries the
// page's content, when it names one) for one page of a search and sends each
// site's answer on the returned channel as it comes, in batches when the site
// streams them. A site that answered the same page within searchFresh isn't
// asked; its stored answer is sent instead. Only pluginNames are asked when
// it's set. A filter, when given, narrows what's sent (the stored answers
// stay whole) and its sites narrow who's asked. The query is read by
// searchtext: the sites are asked its words and phrases without quotes, and
// only results with every "phrase" and no -excluded word are sent. The
// channel closes once every site answered, failed or timed out. A query
// naming a JAV code asks only the JAV sites for that code, and only results
// whose title carries it are sent.
func (p *Pipeline) SearchStream(ctx context.Context, entity plugins.MediaType, search SearchPage, pluginNames []string, filter *schema.Filter) (<-chan SearchBatch, int) {
	query := searchtext.Parse(search.Query)
	siteSearch := search
	siteSearch.Query = query.SiteText()
	code, hasCode := searchquery.FindCode(search.Query)
	if hasCode {
		siteSearch.Query = code.String()
		if siteSearch.Content == "" {
			siteSearch.Content = plugins.ContentJav
		}
	}
	searchers := p.searchers(entity, pluginNames, siteSearch.Content)
	if siteSearch.Query == "" {
		// Only exclusions: nothing to ask the sites for.
		searchers = nil
	}
	var picks sourcePicks
	if filter != nil && len(filter.Sources) > 0 {
		picks = pickSources(filter.Sources)
		searchers = slices.DeleteFunc(searchers, func(plugin *plugins.Plugin) bool {
			return !picks.picked(plugin.Meta.Name)
		})
	}
	answers := make(chan SearchBatch)
	var group sync.WaitGroup
	for _, plugin := range searchers {
		pluginSearch := siteSearch
		pluginSearch.Sites = picks.sites[plugin.Meta.Name]
		group.Go(func() {
			p.searchPage(ctx, plugin, entity, pluginSearch, answers)
		})
	}
	go func() {
		group.Wait()
		close(answers)
	}()
	narrowing := searchNarrowing{filter: filter, query: query, text: search.Query}
	if hasCode {
		narrowing.code = &code
	}
	return p.filtered(ctx, answers, narrowing), len(searchers)
}

// searchNarrowing is what a search's results are checked against after the
// sites answered.
type searchNarrowing struct {
	filter *schema.Filter
	query  searchtext.Query
	text   string
	// code, when the query names one, must be in a result's title.
	code *searchquery.Code
}

// filtered passes the batches on with the results the filter doesn't match,
// those missing a phrase of the query or having an excluded word, and those
// whose title lacks the query's code, left out; each counts what its site
// returned.
func (p *Pipeline) filtered(ctx context.Context, answers <-chan SearchBatch, narrowing searchNarrowing) <-chan SearchBatch {
	batches := make(chan SearchBatch)
	go func() {
		defer close(batches)
		for batch := range answers {
			batch.Returned = len(batch.Refs)
			batch.Refs = p.narrow(ctx, batch.Plugin, batch.Refs, narrowing)
			send(ctx, batches, batch)
		}
	}()
	return batches
}

// narrow keeps the results of one site's batch that pass the narrowing.
func (p *Pipeline) narrow(ctx context.Context, plugin string, refs []schema.RecordRef, narrowing searchNarrowing) []schema.RecordRef {
	var err error
	if narrowing.filter != nil && len(refs) > 0 {
		refs, err = p.library.Matching(ctx, refs, *narrowing.filter)
		if err != nil {
			log.Printf("search %s: filter: %v", plugin, err)
		}
	}
	if narrowing.query.Strict() && len(refs) > 0 {
		refs, err = p.library.MatchingSearch(ctx, refs, narrowing.text)
		if err != nil {
			log.Printf("search %s: phrases: %v", plugin, err)
		}
	}
	if narrowing.code != nil && len(refs) > 0 {
		refs, err = p.library.MatchingTitle(ctx, refs, narrowing.code.In)
		if err != nil {
			log.Printf("search %s: code: %v", plugin, err)
		}
	}
	return refs
}

// Search asks every active plugin that lists entity for the first page of
// query, like SearchStream, and returns the results sites taking turns.
func (p *Pipeline) Search(ctx context.Context, entity plugins.MediaType, query string, limit int) []schema.RecordRef {
	batches, _ := p.SearchStream(ctx, entity, SearchPage{Query: query, Limit: limit}, nil, nil)
	bySite := map[string][]schema.RecordRef{}
	order := []string{}
	for batch := range batches {
		if _, seen := bySite[batch.Plugin]; !seen {
			order = append(order, batch.Plugin)
		}
		bySite[batch.Plugin] = append(bySite[batch.Plugin], batch.Refs...)
	}
	lists := make([][]schema.RecordRef, 0, len(order))
	for _, name := range order {
		lists = append(lists, bySite[name])
	}
	return interleave(lists)
}

// searchers returns the active plugins that list entity, only the named ones
// when names is set and only those carrying content when it's set.
func (p *Pipeline) searchers(entity plugins.MediaType, names []string, content string) []*plugins.Plugin {
	all := p.registry.WithCapability(plugins.ListCapability(entity))
	return slices.DeleteFunc(all, func(plugin *plugins.Plugin) bool {
		if len(names) > 0 && !slices.Contains(names, plugin.Meta.Name) {
			return true
		}
		return content != "" && !plugin.Carries(content)
	})
}

// searchPage sends one site's answer to a search page: the stored one when
// it's fresh, else the site's, batch by batch, which it then stores. A site
// that fails sends an empty final batch and stores nothing, so it's asked
// again next time.
func (p *Pipeline) searchPage(ctx context.Context, plugin *plugins.Plugin, entity plugins.MediaType, search SearchPage, batches chan<- SearchBatch) {
	name := plugin.Meta.Name
	key := searchKey(entity, name, search)
	if answer, ok := p.storedSearch(ctx, key); ok {
		send(ctx, batches, SearchBatch{Plugin: name, Refs: answer.Refs, Stored: true, Final: true, Exhausted: answer.Exhausted})
		return
	}
	searchContext, cancel := context.WithTimeout(ctx, searchTimeout)
	defer cancel()
	answer := storedAnswer{Refs: []schema.RecordRef{}}
	args := plugins.ListArgs{Query: search.Query, Limit: search.Limit, Offset: search.Page * search.Limit, Content: search.Content, Sites: search.Sites}
	result, err := p.runner.ListStream(searchContext, plugin, entity, args, func(items []plugins.DiscoveredItem) {
		refs := p.storeListed(ctx, name, items)
		answer.Refs = append(answer.Refs, refs...)
		send(ctx, batches, SearchBatch{Plugin: name, Refs: refs})
	})
	if err != nil {
		log.Printf("search %s %q page %d: %v", name, search.Query, search.Page, err)
		send(ctx, batches, SearchBatch{Plugin: name, Final: true})
		return
	}
	answer.Exhausted = len(result.Items) < search.Limit
	send(ctx, batches, SearchBatch{Plugin: name, Final: true, Exhausted: answer.Exhausted})
	p.storeSearch(ctx, key, answer)
}

// send hands a batch over unless the subscriber is gone.
func send(ctx context.Context, batches chan<- SearchBatch, batch SearchBatch) {
	select {
	case batches <- batch:
	case <-ctx.Done():
	}
}

// storedSearch returns a site's answer to a search page from within searchFresh.
func (p *Pipeline) storedSearch(ctx context.Context, key string) (storedAnswer, bool) {
	var answer storedAnswer
	if p.searches == nil {
		return answer, false
	}
	value, err := p.searches.Get(ctx, key)
	if errors.Is(err, cache.ErrMiss) {
		return answer, false
	}
	if err != nil {
		log.Printf("search memory %s: %v", key, err)
		return answer, false
	}
	if err := json.Unmarshal([]byte(value), &answer); err != nil {
		return answer, false
	}
	return answer, true
}

// storeSearch keeps a site's answer to a search page for searchFresh, an
// empty one only for emptySearchFresh: a plugin that swallows its errors (a
// blocked page, a solver down) answers empty too, and that shouldn't hide the
// site's results for hours.
func (p *Pipeline) storeSearch(ctx context.Context, key string, answer storedAnswer) {
	if p.searches == nil {
		return
	}
	fresh := searchFresh
	if len(answer.Refs) == 0 {
		fresh = emptySearchFresh
	}
	value, _ := json.Marshal(answer)
	if err := p.searches.Set(ctx, key, string(value), fresh); err != nil {
		log.Printf("search memory %s: %v", key, err)
	}
}

// searchKey names a site's answer to a search page; queries differing only
// in case or spacing share it. A content kind or picked sites ask a plugin
// serving several for less, so they're part of the name.
func searchKey(entity plugins.MediaType, pluginName string, search SearchPage) string {
	folded := strings.Join(strings.Fields(strings.ToLower(search.Query)), " ")
	key := fmt.Sprintf("search|%s|%s|%d|%d|%s", entity, pluginName, search.Page, search.Limit, folded)
	if search.Content != "" {
		key += "|" + search.Content
	}
	if len(search.Sites) > 0 {
		sites := slices.Sorted(slices.Values(search.Sites))
		key += "|sites:" + strings.Join(sites, ",")
	}
	return key
}
