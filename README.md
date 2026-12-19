# XRDB — eXtended Ratings DataBase

Ratings overlays and artwork for your media library. XRDB fetches posters,
backdrops, thumbnails, and logos, composes rating badges and metadata onto
them, and serves the result as an image URL — built for Plex, Jellyfin,
Stremio (via AIOMetadata), and anything else that takes one.

[![XRDB in 27 seconds: templates, the live preview and picking your own artwork. Click to watch.](docs/images/tour.jpg)](https://media.ibbylabs.dev/xrdb/v4-launch-20261217.mp4)

**[Watch XRDB in action](<https://media.ibbylabs.dev/xrdb/v4-launch-20261217.mp4>)** (27 seconds, with sound)

![Posters rendered by XRDB, with rating, genre, age and quality badges](docs/images/samples.jpg)

Left to right: the Full info, Critics panel, Library quality and Cinematic templates, with Dune: Part Two on a hand-picked MediUX poster. Tarzan shows watch progress from Trakt along the bottom edge, larger below. Watch progress covers movies and series, from Trakt or MDBList.

<img src="docs/images/progress.jpg" alt="Tarzan poster with a watch progress bar along the bottom edge" width="300">

- **One container.** The web configurator is embedded in a single Go binary.
- **Fast.** Pure-Go render pipeline with a two-tier (memory + disk) cache.
- **Small.** A default poster is around 38 KB, inside Stremio's 100 KB limit
  and under its 50 KB recommendation. Larger tiers are a setting away.
- **13 rating sources** with official provider logos: IMDb, TMDB, Rotten
  Tomatoes (critics + audience), Metacritic, Letterboxd, MDBList, Trakt,
  SIMKL, PMDB, MyAnimeList, AniList, Kitsu.
- **Configurable overlays:** rating badges (pill/square/glass, dark/light),
  quality badges (4K/HDR/DV/…), age rating, genres, streaming providers,
  aggregate score bar, trending tag — across normal/large/4K output sizes.
- **Profiles** with memorable aliases and password-protected editing; the
  artwork URL is just `…/poster/{id}?config=your-alias`.

## The configurator

Every control updates the preview immediately, so the look you approve is the
look your whole library takes on.

![The XRDB configurator, showing the live preview beside the controls](docs/images/configurator.jpg)

## Quick start

```sh
docker run -d --name xrdb -p 8787:8787 -v xrdb-data:/data \
  -e XRDB_ADMIN_KEY=choose-a-strong-key \
  ghcr.io/ibbylabs/xrdb:latest
```

> [!IMPORTANT]
> **Upgrading from v2:** v3 is a rewrite and `:latest` now points at it. The
> port changes from `3000` to `8787`, data lives under `/data`, and profiles do
> not carry over on their own — follow the
> [migration guide](docs/migrating-to-v3.md) first. To stay on v2, pin
> `ghcr.io/ibbylabs/xrdb:v2.3.13`.

Open `http://localhost:8787`, add your provider keys under **Integrations**
(TMDB at minimum), then build your look in the **Configurator** and save it
as a profile. Or with compose: `docker compose up --build`.

> [!TIP]
> **Behind a reverse proxy on more than one Docker network?** Tell the proxy
> which one to use. A container attached to several networks gives Traefik a
> choice it cannot make, and picking the wrong one answers `502` with nothing
> useful in the log. On the XRDB service:
>
> ```yaml
> labels:
>   - "traefik.docker.network=your-proxy-network"
> ```
>
> This is ordinary Traefik behaviour rather than anything XRDB does, but the
> symptom points here, so it is worth knowing before you go looking. Adding a
> second network for egress is the usual way to end up in this state.

Per-client setup: [Stremio](docs/setup/stremio.md) ·
[AIOMetadata](docs/setup/aiometadata.md) ·
[Jellyfin](docs/setup/jellyfin.md) ·
[Emby](docs/setup/emby.md) ·
[Kodi](docs/setup/kodi.md) ·
[Plex](docs/setup/plex.md) — [overview](docs/setup/README.md)

Environment reference: [variables.md](variables.md) ·
Template: [env.template](env.template) ·
Upgrading from v2: [docs/migrating-to-v3.md](docs/migrating-to-v3.md)

## Running locally

```sh
make dev
```

Starts the API on `http://localhost:8787` and the web dev server on
`http://localhost:3001` (provider keys are read from `.env`). Or run them
individually:

```sh
go run ./cmd/api                  # API on :8787 (XRDB_ADDR to change)
cd web && npm ci && npm run dev   # web on :3001
```

## API endpoints

| Method | Path | Description |
|---|---|---|
| `GET` | `/{type}/{id}?config=…` | Render image — `type` is `poster`, `backdrop`, `thumbnail`, or `logo`; `config` is a profile ID, alias, or inline JSON |
| `GET` | `/healthz`, `/readyz` | Health and readiness |
| `GET/POST` | `/profile` | List / create profiles (ID generated when omitted; a password is required to create) |
| `GET/PUT/DELETE` | `/profile/{id-or-alias}` | Read / update / delete (password-protected when set) |
| `GET` | `/profile/{id}/export` | Export a profile as JSON |
| `POST` | `/profile/import` | Import profiles from JSON (each needs a `password`, in the file or per profile) |
| `GET` | `/api/templates` | Built-in config templates |
| `GET` | `/api/search?q=` | Title search (TMDB-backed) |
| `GET` | `/api/trending` | Trending titles |
| `GET` | `/api/lookup?type=&id=` | TMDB ID → IMDb ID |
| `POST` | `/api/aiometadata/install` | One-click AIOMetadata setup |
| `GET` | `/api/admin/metrics`, `/api/admin/cache` | Runtime metrics, cache stats; `bySurface` splits the disk tier by poster, backdrop, thumbnail and logo † |
| `DELETE` | `/api/admin/cache[?surface=][?key=]` | Drop every render, one surface, or one by its `X-Cache-Key` † |
| `GET` | `/api/admin/sources` | Per-source health; `staleServes` flags a broken source, `uncounted` one refusing us with a status nothing classifies † |
| `POST` | `/api/admin/warm` | Pre-render IDs into the cache † |
| `GET/PUT/DELETE` | `/api/admin/settings` | Integration keys † |
| `POST` | `/api/admin/profile-password-reset` | Replace a profile's password and clear its provider keys, body `{"id":"<id or alias>","password":"<new>"}` † |
| `GET` | `/stremio/manifest.json`, `/stremio/meta/…` | Stremio addon, instance default look |
| `GET` | `/stremio/c/{config}/manifest.json`, `/stremio/c/{config}/meta/…` | Stremio addon bound to a saved profile |

† requires `Authorization: Bearer $XRDB_ADMIN_KEY` when configured.

## Migrating profiles from a previous install

```sh
go run ./cmd/migrate -input legacy-profiles.json
```

Converts v2 profiles to the v3 schema with a per-profile report — see the
[migration guide](docs/migrating-to-v3.md).

## Development

```sh
make test       # run all tests
make bench      # render benchmarks
make build-all  # web export + go build (embedded UI)
```

Releases are automated: conventional commits on `main` keep a release pull
request up to date, and merging it tags the version, publishes the release, and
builds the image.

See [CONTRIBUTING.md](CONTRIBUTING.md) for the local setup, the checks CI runs,
and what tends to come up in review.

## Attribution

XRDB reads from third-party data sources. Their terms ask for the following,
reproduced verbatim:

<img src="web/public/rating-logos/tmdb.svg" alt="TMDB" height="14">

> This product uses the TMDB API but is not endorsed or certified by TMDB.

> Information courtesy of [IMDb](https://www.imdb.com). Used with permission.

IMDb's dataset is licensed for personal and non-commercial use. Run your
instance on that basis.

> XRDB uses Trakt but is not endorsed or certified by Trakt.

Linking Trakt is optional and read-only: XRDB reads what a profile owner has
watched and paused to draw progress bars on their own posters, and never writes
to Trakt. Progress can come from MDBList instead, with the owner's own key. The configurator's `/privacy` page covers what XRDB stores and logs.

Ratings sourced from Rotten Tomatoes, Metacritic, Letterboxd, AlloCiné and
Filmweb are read from their public pages, as none of them publishes an API.
They are cached hard and fall back to the last known good value when a source
is unavailable, so XRDB reads each page far less often than once per render.

The bottom fade, bottom blur and bottom logo options were inspired by Posters+ by Umbra.

## Licence

XRDB is licensed under the [GNU Affero General Public License v3.0](LICENSE). If you run a modified version as a network service, you must offer its source to the people using it. Earlier releases were MIT licensed; see [NOTICE](NOTICE).

---

XRDB by [IbbyLabs](https://github.com/IbbyLabs) ·
[Support](https://kofi.ibbylabs.dev) ·
[Discord](https://discord.ibbylabs.dev)
