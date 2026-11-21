package library

import (
	"context"
	"fmt"
	"slices"

	"github.com/playingwithclouds/veil/internal/db"
	"github.com/playingwithclouds/veil/internal/names"
	"github.com/playingwithclouds/veil/internal/schema"
)

// NamedInSearch is what a search text names of the library.
type NamedInSearch struct {
	Performers []string
	Studios    []string
}

// NamedIn finds the performers (by name or alias) and studios a search text
// names, blocked and trashed ones left out. Performers need a name of two
// words or more unless the text is the single word itself ("anna" in a longer
// search is too often just a word); studios match by any run of words.
func (l *Library) NamedIn(ctx context.Context, text string) (NamedInSearch, error) {
	words := names.TextWords(text)
	found := NamedInSearch{Performers: []string{}, Studios: []string{}}
	if len(words) == 0 {
		return found, nil
	}
	shortestPerformer := 2
	if len(words) == 1 {
		shortestPerformer = 1
	}
	performers, err := l.namedRecords(ctx, tablePerformer, wordRuns(words, shortestPerformer, 4), true)
	if err != nil {
		return found, err
	}
	studios, err := l.namedRecords(ctx, tableStudio, wordRuns(words, 1, 4), false)
	if err != nil {
		return found, err
	}
	found.Performers = performers
	found.Studios = studios
	return found, nil
}

// SearchedText is what a search reads of one listed media: its title, and
// its title with the studio, performer and tag names after it.
type SearchedText struct {
	Title string
	Full  string
}

// SearchedTexts reads the searched text of the referenced media, keyed by
// reference; other kinds and missing records are left out.
func (l *Library) SearchedTexts(ctx context.Context, refs []schema.RecordRef) (map[schema.RecordRef]SearchedText, error) {
	idsByKind := map[schema.RecordKind][]string{}
	for _, ref := range refs {
		if slices.Contains(searchedMedia, ref.Kind) {
			idsByKind[ref.Kind] = append(idsByKind[ref.Kind], ref.Id)
		}
	}
	texts := make(map[schema.RecordRef]SearchedText, len(refs))
	for kind, ids := range idsByKind {
		rows, err := l.database.Query(ctx, `SELECT "media"."id", "media"."title", `+searchedText+` AS "full"
			FROM `+db.Quote(tableFor(kind))+` AS "media" WHERE "media"."id" IN (SELECT value FROM json_each($ids))`,
			db.Vars{"ids": ids})
		if err != nil {
			return nil, fmt.Errorf("searched texts %s: %w", kind, err)
		}
		for _, row := range rows {
			id, _ := row["id"].(string)
			title, _ := row["title"].(string)
			full, _ := row["full"].(string)
			texts[schema.RecordRef{Kind: kind, Id: id}] = SearchedText{Title: title, Full: full}
		}
	}
	return texts, nil
}

// namedRecords returns the ids of the live, unblocked rows of table whose
// folded name is one of keys, or, with aliases, one of whose aliases is.
func (l *Library) namedRecords(ctx context.Context, table string, keys []string, aliases bool) ([]string, error) {
	if len(keys) == 0 {
		return []string{}, nil
	}
	nameMatch := `"record"."nameKey" IN (SELECT value FROM json_each($keys))`
	if aliases {
		// Aliases aren't stored folded; lower() folds the plain ones, which most are.
		nameMatch = `(` + nameMatch + ` OR EXISTS (SELECT 1 FROM json_each("record"."aliases") AS "alias"
			WHERE lower("alias".value) IN (SELECT value FROM json_each($keys))))`
	}
	ids, err := l.database.Strings(ctx, `SELECT "record"."id" FROM `+db.Quote(table)+` AS "record"
		WHERE "record"."deletedAt" IS NULL AND `+nameMatch+`
			AND NOT EXISTS (SELECT 1 FROM "UserState" AS "blocked"
				WHERE "blocked"."subjectId" = "record"."id" AND "blocked"."blocked" = 1 AND "blocked"."deletedAt" IS NULL)`,
		db.Vars{"keys": keys})
	if err != nil {
		return nil, fmt.Errorf("names in search: %w", err)
	}
	return ids, nil
}
