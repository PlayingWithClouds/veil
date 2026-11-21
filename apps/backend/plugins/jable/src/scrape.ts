import { parse, HTMLElement } from "node-html-parser";
import type { Image, Scene, ScenePerformer, ScrapeResult } from "@playingwithclouds/veil-sdk";
import {
  canonicalUrl,
  codeFromTitle,
  decodeEntities,
  fetchPage,
  isoDateFromText,
  parseCount,
  resolveUrl,
  videoSlugFromUrl,
} from "./http.ts";
import { parseVideoCards } from "./listing.ts";

/** Fetches a jable video page and scrapes it into its Scene. */
export async function scrape(url: string): Promise<ScrapeResult[]> {
  const target = canonicalUrl(url);
  return parseScenePage(await fetchPage(target), target);
}

/**
 * Parses a video page into its Scene. The page names the cast, categories and
 * tags but no studio or maker, so Scene.studio stays unset. Scene.related is
 * the page's recommended grid.
 */
export function parseScenePage(html: string, target: string): ScrapeResult[] {
  const root = parse(html);
  const slug = videoSlugFromUrl(target);
  const title = extractTitle(root);
  const poster = extractPoster(root);

  const scene: Scene = {
    type: "scene",
    external_id: `jable-${slug}`,
    source_url: target,
    title,
    poster_path: poster,
    images: [],
    tags: extractTags(root, title),
    performers: extractCast(root),
    downloads: [{ label: "jable", url: target }],
    related: parseVideoCards(root).filter((item) => item.external_id !== `jable-${slug}`),
  };
  if (poster) {
    scene.images = [{ type: "poster", file_path: poster } as Image];
  }
  const date = isoDateFromText(root.querySelector(".info-header")?.text ?? "");
  if (date) scene.date = date;
  const views = extractViews(root);
  if (views > 0) scene.view_count = views;

  return [{ type: "scene", scene }];
}

/** The og:title, falling back to the page heading. */
function extractTitle(root: HTMLElement): string {
  const og = root.querySelector('meta[property="og:title"]')?.getAttribute("content");
  if (og) return decodeEntities(og).trim();
  return decodeEntities(root.querySelector(".info-header h4")?.text ?? "").trim();
}

/** The og:image cover as an absolute URL. */
function extractPoster(root: HTMLElement): string | undefined {
  const content = root.querySelector('meta[property="og:image"]')?.getAttribute("content");
  if (!content) return undefined;
  return resolveUrl(content);
}

/**
 * The page's categories and tags, then the DVD-style code taken from the
 * title (e.g. MISM-088), which doubles as a searchable tag.
 */
function extractTags(root: HTMLElement, title: string): string[] {
  const tags: string[] = [];
  for (const anchor of root.querySelectorAll("h5.tags a")) {
    const name = decodeEntities(anchor.text).trim();
    if (name && !tags.includes(name)) tags.push(name);
  }
  const code = codeFromTitle(title);
  if (code && !tags.includes(code)) tags.push(code);
  return tags;
}

/**
 * The credited models in page order. Each links to its page and shows either
 * a portrait or an initial; either way the name is the element's title
 * attribute.
 */
function extractCast(root: HTMLElement): ScenePerformer[] {
  const cast: ScenePerformer[] = [];
  for (const link of root.querySelectorAll(".models a.model")) {
    const name = decodeEntities(modelName(link)).trim();
    if (!name) continue;
    cast.push({
      name,
      order: cast.length,
      source_url: canonicalUrl(link.getAttribute("href") ?? ""),
    });
  }
  return cast;
}

/**
 * The tooltip of a model link's portrait or initial. A solver's browser runs
 * the site's tooltip script, which moves `title` to `data-original-title`.
 */
function modelName(link: HTMLElement): string {
  const tooltip = link.querySelector("[data-original-title]")?.getAttribute("data-original-title");
  if (tooltip) return tooltip;
  return link.querySelector("[title]")?.getAttribute("title") ?? "";
}

/** The view counter, the span after the eye icon in the header; 0 when absent. */
function extractViews(root: HTMLElement): number {
  const header = root.querySelector(".info-header h6")?.innerHTML ?? "";
  const match = header.match(/#icon-eye"[^>]*><\/use>\s*<\/svg>\s*<span[^>]*>([^<]*)<\/span>/);
  if (!match) return 0;
  return parseCount(match[1]);
}
