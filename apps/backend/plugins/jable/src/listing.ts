import { HTMLElement } from "node-html-parser";
import type { DiscoveredItem } from "@playingwithclouds/veil-sdk";
import {
  canonicalUrl,
  decodeEntities,
  parseClockDuration,
  parseCount,
  resolveUrl,
  videoSlugFromUrl,
} from "./http.ts";

/**
 * Parses the video cards of a listing page, or of a video page's related
 * grid. Each is a `.video-img-box` with the poster in `img[data-src]`, the hover
 * clip in `img[data-preview]`, the runtime in `span.label` and the title link
 * in `h6.title`. Cards without a title (the home carousel) are skipped.
 */
export function parseVideoCards(root: HTMLElement): DiscoveredItem[] {
  const items: DiscoveredItem[] = [];
  const seen = new Set<string>();

  for (const card of root.querySelectorAll(".video-img-box")) {
    const link = card.querySelector("h6.title a");
    const slug = videoSlugFromUrl(link?.getAttribute("href") ?? "");
    if (!link || !slug || seen.has(slug)) continue;
    const title = decodeEntities(link.text).trim();
    if (!title) continue;
    seen.add(slug);
    items.push(cardItem(card, slug, title, link.getAttribute("href") as string));
  }
  return items;
}

/** One card as a listing item. */
function cardItem(card: HTMLElement, slug: string, title: string, href: string): DiscoveredItem {
  const item: DiscoveredItem = {
    title,
    media_type: "scene",
    source_url: canonicalUrl(href),
    external_id: `jable-${slug}`,
    poster_path: attributeUrl(card, "img[data-src]", "data-src"),
    preview_video: attributeUrl(card, "img[data-preview]", "data-preview"),
  };
  const duration = parseClockDuration(card.querySelector("span.label")?.text ?? "");
  if (duration > 0) item.duration_seconds = duration;
  const views = cardViews(card);
  if (views > 0) item.view_count = views;
  return item;
}

/** An absolute URL from an attribute of the first element matching the selector. */
function attributeUrl(card: HTMLElement, selector: string, attribute: string): string | undefined {
  const value = card.querySelector(selector)?.getAttribute(attribute);
  if (!value) return undefined;
  return resolveUrl(value);
}

/**
 * The view counter: the first line of the card's sub-title, which holds the
 * views and then the likes on separate lines.
 */
function cardViews(card: HTMLElement): number {
  const text = card.querySelector("p.sub-title")?.text ?? "";
  const firstLine = text.split(/\r?\n/).find((line) => line.trim() !== "");
  return parseCount(firstLine ?? "");
}
