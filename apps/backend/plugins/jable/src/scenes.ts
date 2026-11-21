import { parse } from "node-html-parser";
import type { DiscoveredItem, ItemsResult, ListArgs } from "@playingwithclouds/veil-sdk";
import { BASE_URL, fetchPage } from "./http.ts";
import { parseVideoCards } from "./listing.ts";

const MAX_SEARCH_PAGES = 10;
const MAX_BROWSE_PAGES = 500;
const MAX_PAGE_LISTING_PAGES = 200;

/**
 * Lists videos. A url lists that model, category or tag page; a query
 * searches; otherwise the newest-uploads catalog is crawled. Each page holds
 * 24 videos. offset skips leading items so callers can paginate.
 */
export async function sceneList(args: ListArgs): Promise<ItemsResult> {
  const query = (args.query ?? "").trim();
  const limit = args.limit ?? 0;
  const offset = args.offset ?? 0;
  const target = limit > 0 ? offset + limit : 0;

  const items: DiscoveredItem[] = [];
  const seen = new Set<string>();
  const maxPages = pageLimit(args.url, query);
  for (let page = 1; page <= maxPages; page++) {
    let html: string;
    try {
      html = await fetchPage(pageUrl(args.url, query, page));
    } catch (error) {
      // A failed first page is a failure, not "nothing found": the backend
      // would otherwise remember the empty answer. Past the last page the
      // site answers 404, which ends the list.
      if (page === 1) throw error;
      break;
    }

    if (collectCards(html, seen, items) === 0) break;
    if (target > 0 && items.length >= target) break;
  }

  if (limit > 0) return { items: items.slice(offset, offset + limit) };
  return { items: items.slice(offset) };
}

/** How many pages one call crawls at most. */
function pageLimit(url: string | undefined, query: string): number {
  if (url) return MAX_PAGE_LISTING_PAGES;
  if (query) return MAX_SEARCH_PAGES;
  return MAX_BROWSE_PAGES;
}

/** Page URL: a listing url (query string and fragment dropped), a search, or the newest feed. Pages past the first are /<n>/ below it. */
export function pageUrl(url: string | undefined, query: string, page: number): string {
  let base = `${BASE_URL}/latest-updates/`;
  if (url) {
    base = url.replace(/[?#].*$/, "").replace(/\/+$/, "") + "/";
  } else if (query) {
    base = `${BASE_URL}/search/${encodeURIComponent(query)}/`;
  }
  if (page === 1) return base;
  return `${base}${page}/`;
}

/** Adds the page's unseen cards to items and returns how many were new. */
function collectCards(html: string, seen: Set<string>, items: DiscoveredItem[]): number {
  let added = 0;
  for (const card of parseVideoCards(parse(html))) {
    if (seen.has(card.external_id)) continue;
    seen.add(card.external_id);
    items.push(card);
    added++;
  }
  return added;
}
