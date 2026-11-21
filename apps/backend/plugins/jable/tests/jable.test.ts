import { test, expect, describe, afterEach } from "bun:test";
import { parse } from "node-html-parser";
import type { Scene, ScrapeResult } from "@playingwithclouds/veil-sdk";
import {
  BASE_URL,
  canonicalUrl,
  codeFromTitle,
  decodeEntities,
  isoDateFromText,
  parseClockDuration,
  parseCount,
  videoSlugFromUrl,
  withEnglish,
} from "../src/http.ts";
import { parseVideoCards } from "../src/listing.ts";
import { playlistUrl, resolve } from "../src/resolve.ts";
import { parseScenePage, scrape } from "../src/scrape.ts";
import { pageUrl, sceneList } from "../src/scenes.ts";

const fixture = (name: string) => Bun.file(`${import.meta.dir}/fixtures/${name}`).text();
const mismPage = await fixture("mism-088.html");
const snosPage = await fixture("snos-477.html");
const searchPage = await fixture("search-mism.html");

/** The scene of a parsed page (always the first result). */
function sceneOf(results: ScrapeResult[]): Scene {
  const first = results[0];
  if (first.type !== "scene") throw new Error("expected the scene first");
  return first.scene;
}

describe("http helpers", () => {
  test("withEnglish adds the language once", () => {
    expect(withEnglish(`${BASE_URL}/latest-updates/`)).toBe(`${BASE_URL}/latest-updates/?lang=en`);
    expect(withEnglish(`${BASE_URL}/x/?a=1`)).toBe(`${BASE_URL}/x/?a=1&lang=en`);
    expect(withEnglish(`${BASE_URL}/x/?lang=jp`)).toBe(`${BASE_URL}/x/?lang=jp`);
  });

  test("canonicalUrl drops the /s<n>/ mirror prefix", () => {
    expect(canonicalUrl("https://jable.tv/s0/videos/jufe-220/")).toBe("https://jable.tv/videos/jufe-220/");
    expect(canonicalUrl("/models/shinoda-yuu/")).toBe("https://jable.tv/models/shinoda-yuu/");
  });

  test("videoSlugFromUrl reads the slug and rejects listings", () => {
    expect(videoSlugFromUrl("https://jable.tv/videos/mism-088/")).toBe("mism-088");
    expect(videoSlugFromUrl("https://jable.tv/s0/videos/ssni-178-c/?lang=en")).toBe("ssni-178-c");
    expect(videoSlugFromUrl("https://jable.tv/models/shinoda-yuu/")).toBe("");
  });

  test("codeFromTitle takes the leading JAV code", () => {
    expect(codeFromTitle("MISM-088 An Obedient Anal Maid")).toBe("MISM-088");
    expect(codeFromTitle("fc2-1234567 Something")).toBe("FC2-1234567");
    expect(codeFromTitle("No code here")).toBe("");
  });

  test("parseClockDuration handles H:MM:SS and MM:SS", () => {
    expect(parseClockDuration("2:37:32")).toBe(2 * 3600 + 37 * 60 + 32);
    expect(parseClockDuration(" 59:01 ")).toBe(59 * 60 + 1);
    expect(parseClockDuration("HD")).toBe(0);
  });

  test("parseCount reads space-separated thousands", () => {
    expect(parseCount("960 601")).toBe(960601);
    expect(parseCount("256")).toBe(256);
    expect(parseCount("7 years ago")).toBe(0);
  });

  test("isoDateFromText finds the release date in either language", () => {
    expect(isoDateFromText("Released at 2026-11-19")).toBe("2026-11-19");
    expect(isoDateFromText("上市於 2026-11-19")).toBe("2026-11-19");
    expect(isoDateFromText("7 years ago")).toBe("");
  });

  test("decodeEntities unescapes quotes and apostrophes", () => {
    expect(decodeEntities("&#34;Hello&#34; it&#039;s &amp; more")).toBe(`"Hello" it's & more`);
  });
});

describe("parseVideoCards", () => {
  const cards = parseVideoCards(parse(searchPage));

  test("reads one item per card with the code kept in the title", () => {
    expect(cards).toHaveLength(24);
    expect(cards[0]).toEqual({
      title: expect.stringMatching(/^MISM-\d+ /),
      media_type: "scene",
      source_url: expect.stringMatching(/^https:\/\/jable\.tv\/videos\/mism-\d+\/$/),
      external_id: expect.stringMatching(/^jable-mism-\d+$/),
      poster_path: expect.stringMatching(/^https:\/\/assets-cdn\.jable\.tv\/.+\.jpg$/),
      preview_video: expect.stringMatching(/_preview\.mp4$/),
      duration_seconds: expect.any(Number),
      view_count: expect.any(Number),
    });
  });

  test("reads the runtime and the views of the first card", () => {
    const first = cards.find((card) => card.external_id === "jable-mism-088");
    expect(first?.duration_seconds).toBe(2 * 3600 + 37 * 60 + 32);
    expect(first?.view_count).toBe(960613);
    expect(first?.title).toContain("MISM-088");
  });

  test("skips cards that have no title", () => {
    const carousel = parse(
      `<div class="video-img-box"><div class="img-box"><a href="https://jable.tv/videos/snos-477/"><img data-src="https://x/y.jpg"></a></div></div>`,
    );
    expect(parseVideoCards(carousel)).toEqual([]);
  });
});

describe("parseScenePage", () => {
  test("reads the title, poster, tags and cast of an older video", () => {
    const scene = sceneOf(parseScenePage(mismPage, "https://jable.tv/videos/mism-088/"));

    expect(scene.external_id).toBe("jable-mism-088");
    expect(scene.title).toStartWith("MISM-088 ");
    expect(scene.poster_path).toStartWith("https://assets-cdn.jable.tv/");
    expect(scene.tags).toEqual([
      "Chinese Subtitle",
      "BDSM",
      "Group Sex",
      "3P",
      "Bondage",
      "Tune",
      "Maid",
      "Beautiful butt",
      "Pantyhose",
      "Black pantyhose",
      "MISM-088",
    ]);
    expect(scene.performers).toEqual([
      { name: "桜咲姫莉", order: 0, source_url: "https://jable.tv/models/62bee81b5d05dfe70c43a3edd81331c8/" },
      { name: "Shinoda Yuu", order: 1, source_url: "https://jable.tv/models/shinoda-yuu/" },
    ]);
    expect(scene.view_count).toBe(960610);
    expect(scene.date).toBeUndefined();
    expect(scene.studio).toBeUndefined();
    expect(scene.downloads).toEqual([{ label: "jable", url: "https://jable.tv/videos/mism-088/" }]);
  });

  test("reads cast names from a page a solver's browser has rendered", () => {
    const rendered = mismPage.replace(/ title="([^"]*)"/g, ' title="" data-original-title="$1"');
    const scene = sceneOf(parseScenePage(rendered, "https://jable.tv/videos/mism-088/"));

    expect(scene.performers?.map((performer) => performer.name)).toEqual(["桜咲姫莉", "Shinoda Yuu"]);
  });

  test("reads the release date and decodes the quotes in the title", () => {
    const scene = sceneOf(parseScenePage(snosPage, "https://jable.tv/videos/snos-477/"));

    expect(scene.date).toBe("2026-11-19");
    expect(scene.title).toStartWith(`SNOS-477 "Hayasaka From The Art Club`);
    expect(scene.performers?.map((performer) => performer.name)).toEqual(["早坂奏音"]);
  });

  test("fills related with the recommended grid, never the video itself", () => {
    const scene = sceneOf(parseScenePage(mismPage, "https://jable.tv/videos/mism-088/"));

    expect(scene.related?.length).toBeGreaterThan(10);
    for (const item of scene.related ?? []) {
      expect(item.external_id).toStartWith("jable-");
      expect(item.external_id).not.toBe("jable-mism-088");
      expect(item.source_url).not.toMatch(/\/s\d+\//);
      expect(item.media_type).toBe("scene");
    }
  });
});

describe("playlistUrl", () => {
  test("reads the hlsUrl the player is given", () => {
    expect(playlistUrl(snosPage)).toMatch(/^https:\/\/.+\/63000\/63501\/63501\.m3u8$/);
  });

  test("is empty when the page has no player", () => {
    expect(playlistUrl("<html></html>")).toBe("");
  });
});

describe("sceneList", () => {
  const originalFetch = globalThis.fetch;
  const requested: string[] = [];

  afterEach(() => {
    globalThis.fetch = originalFetch;
  });

  /** Serves the search fixture for page 1, a re-coded copy for page 2, and 404 (like the site) after. */
  function mockSite(): void {
    requested.length = 0;
    globalThis.fetch = (async (input: RequestInfo | URL) => {
      const url = String(input);
      requested.push(url);
      if (url.endsWith("/mism/?lang=en")) return new Response(searchPage);
      if (url.endsWith("/mism/2/?lang=en")) {
        return new Response(searchPage.replace(/jable\.tv\/videos\/mism-/g, "jable.tv/videos/mimk-"));
      }
      return new Response("Not Found", { status: 404 });
    }) as typeof fetch;
  }

  test("page urls: listing url, search and newest feed", () => {
    expect(pageUrl("https://jable.tv/models/shinoda-yuu/?x=1", "", 1)).toBe("https://jable.tv/models/shinoda-yuu/");
    expect(pageUrl("https://jable.tv/tags/girl", "ignored", 3)).toBe("https://jable.tv/tags/girl/3/");
    expect(pageUrl(undefined, "MISM-088", 2)).toBe("https://jable.tv/search/MISM-088/2/");
    expect(pageUrl(undefined, "a b", 1)).toBe("https://jable.tv/search/a%20b/");
    expect(pageUrl(undefined, "", 1)).toBe("https://jable.tv/latest-updates/");
  });

  test("a query stops after the page that satisfies the limit", async () => {
    mockSite();
    const result = await sceneList({ query: "mism", limit: 5 });

    expect(result.items).toHaveLength(5);
    expect(requested).toEqual(["https://jable.tv/search/mism/?lang=en"]);
  });

  test("offset continues on the next page and the 404 past the end finishes the list", async () => {
    mockSite();
    const second = await sceneList({ query: "mism", offset: 24, limit: 3 });
    expect(second.items.map((item) => item.external_id)).toHaveLength(3);
    expect(second.items[0].external_id).toStartWith("jable-mimk-");

    const all = await sceneList({ query: "mism" });
    expect(all.items).toHaveLength(48);
  });

  test("a failed first page throws instead of answering empty", async () => {
    mockSite();
    await expect(sceneList({ query: "nothing" })).rejects.toThrow("404");
  });
});

// ---------------------------------------------------------------------------
// Live integration against jable.tv; chained so they survive catalog changes.

// Cloudflare 403s Bun's fetch, so these only run through a solver
// (FLARESOLVERR_URL); the embedded runtime is checked by EmbeddedBundlesLive.
const NET_TIMEOUT = 60_000;
const hasSolver = Boolean(process.env.FLARESOLVERR_URL);

describe.if(hasSolver)("jable.tv (live, via solver)", () => {
  test(
    "searches a code, scrapes the hit and resolves its playlist",
    async () => {
      const { items } = await sceneList({ query: "MISM-088", limit: 5 });
      expect(items.length).toBeGreaterThan(0);
      expect(items[0].external_id).toBe("jable-mism-088");
      expect(items[0].title).toContain("MISM-088");

      const scene = sceneOf(await scrape(items[0].source_url));
      expect(scene.title).toContain("MISM-088");
      expect(scene.performers?.length).toBeGreaterThan(0);
      expect(scene.related?.length).toBeGreaterThan(0);

      const stream = await resolve(items[0].source_url);
      expect(stream.url).toContain(".m3u8");
      expect(stream.mime_type).toBe("application/x-mpegURL");
    },
    4 * NET_TIMEOUT,
  );

  test(
    "lists the newest catalog with durations",
    async () => {
      const { items } = await sceneList({ limit: 6 });
      expect(items).toHaveLength(6);
      expect(items.some((item) => (item.duration_seconds ?? 0) > 0)).toBe(true);
    },
    2 * NET_TIMEOUT,
  );
});
