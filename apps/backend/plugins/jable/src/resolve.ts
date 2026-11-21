import type { ResolveResult } from "@playingwithclouds/veil-sdk";
import { BASE_URL, canonicalUrl, fetchPage } from "./http.ts";

/**
 * Reads the HLS playlist the video page hands its player (`var hlsUrl = '…'`).
 * The URL carries a signature that expires after a few hours, so it is read
 * from the page at playback time and never stored.
 */
export async function resolve(url: string): Promise<ResolveResult> {
  const html = await fetchPage(canonicalUrl(url));
  const playlist = playlistUrl(html);
  if (!playlist) throw new Error(`jable resolver: no hlsUrl in the player at ${url}`);

  return {
    url: playlist,
    mime_type: "application/x-mpegURL",
    headers: { Referer: `${BASE_URL}/`, Origin: BASE_URL },
  };
}

/** The player's playlist URL, or "" when the page has none. */
export function playlistUrl(html: string): string {
  const match = html.match(/var\s+hlsUrl\s*=\s*['"]([^'"]+\.m3u8[^'"]*)['"]/);
  if (!match) return "";
  return match[1];
}
