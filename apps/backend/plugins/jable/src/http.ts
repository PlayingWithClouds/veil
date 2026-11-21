import { fetchHtmlSmart } from "@playingwithclouds/veil-sdk";

export const BASE_URL = "https://jable.tv";

// jable.tv sits behind Cloudflare, which answers clients it doesn't take for a
// browser with a 403 challenge. fetchHtmlSmart retries through FlareSolverr
// when that happens and a solver is configured.
// The site picks its language from ?lang= (no cookies here), and English
// gives readable titles and performer names, like the other JAV sources.

/** Fetches a jable page in English. */
export function fetchPage(url: string): Promise<string> {
  return fetchHtmlSmart(withEnglish(url));
}

/** The URL with ?lang=en added. */
export function withEnglish(url: string): string {
  if (/[?&]lang=/.test(url)) return url;
  const separator = url.includes("?") ? "&" : "?";
  return `${url}${separator}lang=en`;
}

/** Absolute form of a link found on a jable page. */
export function resolveUrl(path: string): string {
  if (path.startsWith("http")) return path;
  if (path.startsWith("//")) return "https:" + path;
  return BASE_URL + (path.startsWith("/") ? path : "/" + path);
}

/**
 * Canonical absolute form of a jable link: the /s<n>/ mirror prefix that
 * some links carry is removed, so one page keeps one identity.
 */
export function canonicalUrl(href: string): string {
  return resolveUrl(href).replace(/^(https?:\/\/[^/]+)\/s\d+\//, "$1/");
}

/** The slug of a /videos/<slug>/ URL ("mism-088", "ssni-178-c"), or "". */
export function videoSlugFromUrl(url: string): string {
  const match = canonicalUrl(url).match(/\/videos\/([^/?#]+)/);
  if (!match) return "";
  return match[1];
}

/** The leading DVD-style code of a title ("MISM-088 An Obedient…" gives "MISM-088"), or "". */
export function codeFromTitle(title: string): string {
  const match = title.trim().match(/^([A-Za-z0-9]+-\d+)\b/);
  if (!match) return "";
  return match[1].toUpperCase();
}

/** Listing cards overlay the runtime as "H:MM:SS" or "MM:SS"; 0 for any other text. */
export function parseClockDuration(text: string): number {
  const match = text.trim().match(/^(?:(\d+):)?(\d{1,2}):(\d{2})$/);
  if (!match) return 0;
  const hours = match[1] ? parseInt(match[1], 10) : 0;
  const minutes = parseInt(match[2], 10);
  const seconds = parseInt(match[3], 10);
  return hours * 3600 + minutes * 60 + seconds;
}

/** A counter the site spells with spaces as thousands separators ("960 601"); 0 for other text. */
export function parseCount(text: string): number {
  const digits = text.replace(/[\s,]/g, "");
  if (!/^\d+$/.test(digits)) return 0;
  return parseInt(digits, 10);
}

/** The leading ISO date of a text ("上市於 2026-11-19" gives "2026-11-19"), or "". */
export function isoDateFromText(text: string): string {
  const match = text.match(/\d{4}-\d{2}-\d{2}/);
  if (!match) return "";
  return match[0];
}

// Entities stay raw in attribute values, and titles carry quotes as &#34;.
/** Decodes the HTML entities that show up in titles and names. */
export function decodeEntities(text: string): string {
  return text
    .replace(/&amp;/g, "&")
    .replace(/&lt;/g, "<")
    .replace(/&gt;/g, ">")
    .replace(/&quot;/g, '"')
    .replace(/&#0?39;|&#x27;/gi, "'")
    .replace(/&#(\d+);/g, (_, code) => String.fromCodePoint(parseInt(code, 10)))
    .replace(/&#x([0-9a-f]+);/gi, (_, code) => String.fromCodePoint(parseInt(code, 16)));
}
