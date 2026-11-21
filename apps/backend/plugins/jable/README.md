# veil-plugin-jable

Veil plugin for [jable.tv](https://jable.tv), an adult JAV (NSFW) streaming site with its own HLS player. Needs FlareSolverr: Cloudflare answers plain requests from Bun and Go with a 403.

## Capabilities

| Capability        | Description |
| ----------------- | ----------- |
| `scene:list`      | With a query, searches `/search/<query>/`; without one, crawls `/latest-updates/`. 24 videos per page, `/<n>/` for later pages |
| `scene:list:page` | `url` lists a model, category, tag or `/hot/` page |
| `scene:find`      | Title, cast, categories and tags, release date, views and the related grid for one video |
| `stream:resolve`  | Reads `var hlsUrl` from the video page: an AES-128 HLS media playlist whose URL is signed for a few hours |

Every request asks for `?lang=en` (the site has no cookie here), which gives English titles. A search for a code (`MISM-088`) finds that video; not every code is on the site.

## Data mapping

- `external_id`: `jable-<slug>` (`jable-mism-088`; `-c` slugs are the Chinese-subtitle cuts)
- `title`: keeps the code (`MISM-088 …`); the code is also a tag
- `tags`: categories, then tags
- `performers`: models, linked by their `/models/<slug or hash>/` page
- No studio: the page names no maker or label.
- No duration on the video page; listing cards carry it.

## Development

```sh
bun install
bun test
FLARESOLVERR_URL=http://127.0.0.1:8191/v1 bun test   # also runs the live tests
```
