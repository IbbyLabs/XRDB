# XRDB v3 — Environment Variables

Every variable the server reads. All are optional unless noted; defaults suit
the single-container Docker setup. API keys set here can be overridden at
runtime from the **Integrations** page (values saved there live in the
settings store and take precedence on restart).

## Server

| Variable | Default | Description |
|---|---|---|
| `XRDB_ADDR` | `:8787` | Listen address for the combined UI + API server. |
| `XRDB_VERSION` | `dev` | Version label reported by `/healthz` and shown in the UI badge. Release images set this from the git tag. |
| `XRDB_DB` | `xrdb.db` | SQLite database path for profiles. Use `/data/xrdb.db` in Docker. A `<path>.settings` sidecar holds integration keys saved via the UI. |
| `XRDB_CACHE_DIR` | `xrdb-cache` | Directory for the rendered-image disk cache. Use `/data/cache` in Docker. |
| `XRDB_CACHE_TTL_HOURS` | `72` | Default time rendered images stay cached, in hours (fractions allowed). |
| `XRDB_SOURCE_ART_CACHE_MB` | `0` (off) | Keeps downloaded source images (logos, posters, backdrops, stills) on disk under `<XRDB_CACHE_DIR>/source-art/`, up to this many MB, least recently used first out. One title rendered under several configs then downloads its art once. Files are keyed by a hash of the source URL. Off by default; on the main instance source art is about 3% of render time, so this mainly helps self-hosters on slow links. |
| `XRDB_SOURCE_ART_CACHE_TTL` | `168h` | How long a stored source image is reused, as a Go duration (`24h`, `168h`). Only read when `XRDB_SOURCE_ART_CACHE_MB` is set. |
| `XRDB_DEGRADED_CACHE_TTL_MINUTES` | `20` | How long a render missing a rating badge stays cached, in minutes. A source that is rate-limited or erroring drops its badge from the render; the short window lets that render redo itself once the source recovers rather than holding the gap for the full cache TTL. Capped at `XRDB_CACHE_TTL_HOURS`; `0` disables it and leaves such renders on the normal TTL. |
| `XRDB_HELD_OUT_CACHE_TTL_HOURS` | `3` | How long a render stays cached when its only missing badge was held back by this instance rather than lost to a failure, in hours (fractions allowed). Covers the daily-allowance reserve and the request-pacing queues, where nothing went wrong and the render is complete apart from a source that was not asked. Such renders are stored and served with normal freshness headers; a render that lost a source to a refusal or an error is still never stored and carries `no-store`. Capped at `XRDB_CACHE_TTL_HOURS`. |
| `XRDB_QUEUE_HELD_CACHE_TTL_MINUTES` | `15` | How long a render stays cached when a badge was held back by one of this instance's request queues rather than by the daily allowance reserve, in minutes. A queue clears in seconds where the reserve stands for hours, so these are kept only long enough to spare the repeat work. A render that hit both takes this shorter window. Capped at `XRDB_CACHE_TTL_HOURS`. |
| `XRDB_RENDER_CAP_PER_MINUTE` | `30` | How many fresh posters one caller may ask for each minute. Counted against both the profile it names and the address it must receive the answer on, so minting a new profile does not buy a second allowance. A burst of twice the rate is allowed at once, so a page loading many posters passes while a sustained crawl does not. Cheaper surfaces cost less of it: a thumbnail is a quarter of a poster, because a grid of them is more tiles per screen while asking for less work. Size does not change the price, so a 4K caller is refused no sooner than anyone else. Cache hits are never counted. `0` disables the cap. |
| `XRDB_RENDER_BULK_CONFIG_SHARE_PERCENT` | `25` | The most of the render slots one config sweeping the catalogue may hold at a time, as a percentage. It always applies, even when the sweep is the only thing running, because a sweep holding every slot slows people's renders through the CPU it takes. A sweep past its share waits for its own renders to finish rather than being turned away, within the same `XRDB_RENDER_QUEUE_WAIT_BULK_SECONDS` bound. A sweep with no config, or a shared one, is counted by its address. People's renders are never held by it. `100` turns it off. |
| `XRDB_RENDER_QUEUE_WAIT_HEAVY_SECONDS` | `14` | How long a 4K poster or backdrop someone is looking at may wait for a render slot, in total. A 4K render costs as much of the budget as nine posters, so a row of them used to lose whatever the ordinary 8-second wait could not reach. Past that wait it keeps trying, joining the queue for at most 200 ms at a time, so lighter renders behind it are not held up. `0`, or a value no longer than `XRDB_RENDER_QUEUE_WAIT_SECONDS`, turns it off. |
| `XRDB_SHARED_PROFILE_ALIASES` | `aios,cimofam` | Comma-separated profiles that several unrelated people use. These are capped by address only, since a per-profile limit on a shared profile lands on a crowd rather than on one caller. |
| `XRDB_DEFAULT_PROFILE` | unset | The profile a request carrying no `config` of its own resolves to, given by id or alias. Unset serves the stock look. A `config` named in the URL still wins, so this changes only what a bare render returns. The profile is capped by address rather than as a profile, the way a shared alias is, so an instance does not hold all of its traffic in one allowance. Its provider keys answer every bare request, which is the point on an instance run for a group and is worth knowing before setting it. Pointing it at a different profile misses the cache for all unconfigured traffic at once. |
| `XRDB_CACHE_WARM_PROFILE` | unset | The profile, by id or alias, that scheduled cache warming renders with when a catalogue entry carries no XRDB artwork URL. An entry whose poster, background or logo is already an XRDB render URL, directly or inside a poster proxy's `url=`, is warmed as that exact URL and needs no profile. Unset warms the rest with `XRDB_DEFAULT_PROFILE`, and failing that the stock look. Warming itself needs `XRDB_CACHE_WARM_ENABLED=true` and at least one `XRDB_CACHE_WARM_*_URL`. |
| `XRDB_QUIET_HOURS` | unset | A daily window, `HH:MM-HH:MM` in the box's local time (the process time zone, `TZ`), that the heavy background jobs start in: scheduled cache warming, including the warm at startup, and the IMDb dataset refresh, which also carries the weekly top-rated rebuild. A job that falls due outside it waits for the next window start rather than being skipped, and one that starts inside may run past the end. `23:00-02:00` wraps midnight. A restart outside the window leaves the cache cold until the window opens. The folder writer schedule and the admin warm endpoint are not held. Unset keeps each job on its usual interval. A value that is not a valid window, or whose start and end are the same, is logged as a warning at startup and ignored. |
| `XRDB_CACHE_WARM_CONCURRENCY` | `4` | How many renders cache warming runs at once, for both the scheduled warm and the admin warm endpoint. Lower it on a small box so warming leaves CPU for viewers; `1` renders one title at a time. Anything below 1 or not a number keeps the default. |
| `XRDB_LABEL_LANGUAGES_DIR` | unset | A directory of genre label language files, so anyone can add a language without waiting for a release. One JSON file per language named for its code — `pt.json` — mapping each genre family id to its label; copy the shipped `en.json` for the full set of ids. A file need not be complete, since a family it does not name keeps its English label, so a partial translation is still worth adding. A file here replaces a shipped label of the same name. Labels are stored in their natural case and the badge's own casing control decides how they are drawn. |
| `XRDB_<SOURCE>_PROXY` | unset | Reach one source through a proxy, named after it: `XRDB_TMDB_PROXY`, `XRDB_MDBLIST_PROXY`. Takes a full URL, `http://host:port` or with credentials. Named per source rather than as one proxy with exclusions, because a proxy is worth its latency for a source that is blocked or limited by address and not for the rest, and an exclusion list needs editing every time a source is added. `HTTP_PROXY` and friends still apply to everything else; this overrides them for the named source, which gets its own connection pool. The URL is redacted wherever it is logged. |
| `XRDB_<SOURCE>_URL` | each source's own host | Point one source at a different base URL, named after it: `XRDB_TMDB_URL`, `XRDB_MDBLIST_URL`, `XRDB_MDBLIST_ALT_URL`, `XRDB_TRAKT_URL`, `XRDB_SIMKL_URL`, `XRDB_ANILIST_URL`, `XRDB_KITSU_URL`, `XRDB_FANART_MOVIES_URL`, `XRDB_FANART_TV_URL`, `XRDB_CINEMETA_URL`, `XRDB_PMDB_URL`, `XRDB_ALLOCINE_URL`, `XRDB_FILMWEB_URL`, `XRDB_OMDB_URL`, `XRDB_WIKIDATA_URL` (the SPARQL endpoint), `XRDB_IMDB_RATINGS_URL`, `XRDB_IMDB_BASICS_URL`, `XRDB_MEDIUX_GRAPHQL_URL` and `XRDB_MEDIUX_ASSETS_URL`. For something that answers the source's API in its place, such as a shared caching passthrough; a proxy keeps the source's host and changes only the route. Used exactly as given, so copy the trailing slash, or its absence, from the default it replaces. MAL keeps `XRDB_JIKAN_URL`. |
| `XRDB_<SOURCE>_MIN_INTERVAL_SECONDS` | per source | The smallest gap between two requests to one source, named after it: `XRDB_MAL_MIN_INTERVAL_SECONDS`, `XRDB_TRAKT_MIN_INTERVAL_SECONDS`. The built-in intervals protect the *host* a source talks to — MAL is held to one request a second because the public service bans on sustained overuse — and a host is movable: `XRDB_JIKAN_URL` points the MAL source at your own Jikan, where that reasoning does not apply. This is how the pacing follows. Sources with no built-in interval, TMDB among them, are unpaced by default and take one when set. Accepts `0.05` to `10`; a value outside that is logged and ignored, leaving the built-in one. |
| `XRDB_WIKIDATA_BATCH` | `20` | How many titles one Wikidata query may ask about. Titles waiting on the same paced slot go in one query, which Wikidata answers in about the time it takes for one, so the paced request rate carries many more titles. `1` asks for one title per query. Accepts `1` to `50`. |
| `XRDB_MDBLIST_BATCH` | `50` | How many titles one MDBList request may carry for a catalogue sweep or pre-warm. MDBList bills a batch as one request however many titles it holds, so a sweep of 1,000 titles costs about 20 requests rather than 1,000. Renders a person is waiting on, and renders using a profile's own MDBList key, still ask one title at a time. `1` turns batching off. Accepts `1` to `200`. |
| `XRDB_MDBLIST_BATCH_WINDOW_MS` | `250` | How long a sweep's batch waits for more titles before it is sent, in milliseconds. A full batch goes at once. Accepts `0` to `5000`. |
| `XRDB_MDBLIST_BULK_BATCHES` | `2` | How many of a catalogue sweep's MDBList batches may be in flight at once. A sweep past this waits for a free slot, and titles arriving meanwhile join the waiting batch, so a sweep cannot flood MDBList for everyone else. Renders a person is waiting on never batch and are not held by it; nor is a batch carrying a caller that sent no user agent. `0` lifts the cap. Accepts `0` to `50`. |
| `XRDB_MDBLIST_BULK_BATCH_WAIT_MS` | `1500` | How long a sweep's batch waits for one of those slots, in milliseconds. Kept short because the sweep's render holds its render slot meanwhile. Past it the titles are served the rating they were last given, or go without, as when MDBList is unavailable, and the source's health is not marked down for it. Accepts `0` to `30000`. |
| `XRDB_MDBLIST_BULK_QUIET_MINUTES` | `2` | How many minutes from the top of each UTC hour catalogue sweeps leave MDBList alone, from `:00:00` up to `:0N:00`. MDBList stalls before sending headers at the top of the hour. Inside the window a sweep's lookup is not sent: its titles are served the rating they were last given, or go without, and the source's health is not marked down for it. A render missing the badge this way is kept only as long as `XRDB_QUEUE_HELD_CACHE_TTL_MINUTES`. Only callers that name themselves as a sweep are held. Renders a person is waiting on, renders on the owner's own MDBList key, and callers that sent no user agent are not, unless `XRDB_UNNAMED_SWEEP_ENFORCE` paces them as a sweep. `0` turns it off. Accepts `0` to `10`. |
| `XRDB_UNNAMED_SWEEP_TITLES` | `120` | A caller that sends no user agent is logged once it asks for this many distinct titles within `XRDB_UNNAMED_SWEEP_WINDOW_MS` from one address (an IPv6 caller by its /64). With `XRDB_UNNAMED_SWEEP_ENFORCE=1` it is then also paced as a catalogue sweep. `0` turns this off. Accepts `0` to `10000`. |
| `XRDB_UNNAMED_SWEEP_WINDOW_MS` | `60000` | The window that count is taken over, in milliseconds. Accepts `1000` to `600000`. |
| `XRDB_UNNAMED_SWEEP_ENFORCE` | unset | `1` paces a caller past that rate as a catalogue sweep. Unset, the crossing is only logged. |
| `XRDB_MDBLIST_SWEEP_RESERVE_PCT` | `40` | The share of MDBList's daily allowance a catalogue sweep may not spend, as a percentage. A pre-warm of a large library can spend a day's allowance in one run and leave nothing for the renders people are waiting on; past the cut-off a sweep is served the rating it was last given rather than asking again, and interactive renders keep the remainder. `0` lets sweeps spend all of it. A render carrying the owner's own MDBList key is unaffected, since it has its own allowance. **Not the same as `XRDB_MDBLIST_RESERVE_PCT`**, which slows every caller as the allowance runs down; this one holds sweeps off it and leaves interactive renders at full speed. The default is deliberately higher than that one's, so sweeps stop while 40% of the allowance remains and the rate floor is a last resort at 25% rather than firing at the same moment. |
| `XRDB_MDBLIST_DAILY_LIMIT` | reported | MDBList's daily allowance, which the reserve above is a share of. Normally unset: every MDBList response carries `x-ratelimit-limit` and that is the only place your plan's number appears, so it is read from there and corrected whenever it changes. Set this only for an instance whose responses carry no allowance headers, where the reserve would otherwise hold against a placeholder. |
| `XRDB_RATINGS_CACHE_TTL_HOURS` | `24` | How long one rating source's answer for one title is reused, in hours (fractions allowed). Ratings depend on the title rather than the render config, so this spares a repeat lookup when the same title is rendered under a different config. `0` disables it. The value is the base term: older titles keep an answer for a multiple of it, and OMDb, MAL, Kitsu, AniList, Filmweb and the local IMDb dataset have longer multiples of their own (up to 30x for OMDb). The cache holds up to 600,000 answers, one per source per title, at about 1.1 KB each. `0` is the only way to bound it. |
| `XRDB_RATINGS_BACKFILL_QUEUE` | `256` | How many titles may wait for a background rating fetch after a person's render was held out of a paced source (AniList, MAL, Trakt, Wikidata and the like) because its queue was full. One worker fetches them one at a time, only while nobody else is queued for that source, and stores the answer in the ratings cache so the next render of that poster finds it. A title already waiting is not queued twice; past the limit new titles are dropped and counted in the log. Renders on the owner's own key for that source, and catalogue sweeps, are not queued. `0` turns it off. |
| `XRDB_STREAM_ADDON_URL` | `https://comet.stremio.ru` | Stremio stream addon asked which qualities a title is actually available in, so a quality badge stands for a release that exists rather than a label that was ticked. Takes a base URL or a full `/manifest.json` install link. Defaults to a public Comet instance so the check holds without configuration; point it at your own (`http://comet:2020`) to keep the lookups local, or set `off` to skip the check and draw the picked badges as they are. Comet aggregates Torrentio and its own sources, so it sees more than Torrentio alone — and because the check *drops* a badge it cannot find, a thinner source removes badges that are true. A configured link carrying a debrid token narrows the answer to that account, so it is treated as a secret and only its host is ever logged. The CAM badge needs an addon that returns camcorder and telesync copies; Comet hides them by default, so give it `{"removeTrash":false}` base64-encoded in the path (`http://comet:2020/eyJyZW1vdmVUcmFzaCI6ZmFsc2V9`). |
| `XRDB_STREAM_TIMEOUT_MS` | `4000` | How long to wait on the stream addon. The call runs alongside the rating sources, so this bounds the render rather than adding to it. Past it the picked badges are drawn unverified and the render takes the degraded TTL. |
| `XRDB_STREAM_CACHE_TTL_HOURS` | `24` | How long a title's detected qualities are reused, in hours (fractions allowed). What a title is available in moves over weeks, so only the first render of a title pays for the lookup. `0` disables it. |
| `XRDB_RENDER_CONCURRENCY` | `2x CPU cores` | Maximum simultaneous renders. Bounds memory when a client loads a full catalogue at once; lower it on memory-constrained hosts. |
| `XRDB_MEMORY_LIMIT_MB` | unset | Soft heap limit in MiB (`debug.SetMemoryLimit`). Set to roughly the container memory limit so the runtime GCs before a kernel OOM-kill. `GOMEMLIMIT` also works. It does not bound the ratings cache: a soft limit makes the GC work harder and cannot free entries the cache still references. |
| `XRDB_LOG_LEVEL` | `info` | Log verbosity: `debug`, `info`, `warn`, or `error`. Logs are structured JSON on stdout: startup config, per-request access lines, and provider/render warnings. `debug` adds per-request and per-provider detail. Sets the starting level only — the admin dashboard (Admin → Logs) changes it on the running server without a restart, and that choice persists and overrides this variable until cleared. |

## Security

| Variable | Default | Description |
|---|---|---|
| `XRDB_ADMIN_KEY` | _(unset)_ | Protects the Admin and Integrations areas and `/api/admin/*`. **Set this on any public instance** — without it, admin pages are open to everyone. |
| `XRDB_API_KEY` | _(unset)_ | When set, every render request must carry it (`Authorization: Bearer …` or `?key=`). Leave unset for public artwork URLs. |
| `XRDB_TRUSTED_PROXIES` | loopback + private ranges | Comma-separated CIDRs or addresses whose `X-Forwarded-*` headers are believed. Setting this replaces the defaults. `CF-Connecting-IP` is only believed when the hop that reached the proxy (or XRDB) is a Cloudflare edge address. |
| `XRDB_TRUST_PROXY_HEADERS` | `false` | Believe forwarded headers from any peer. Needed when the proxy address is unpredictable; makes the client address spoofable. |
| `XRDB_AIOM_ALLOW_PRIVATE` | `false` | Let the AIOMetadata one-click install reach a private or loopback address, such as `http://aiometadata:PORT` on the same Docker network. Off, it only reaches public addresses. |

Profile passwords are separate: set per profile in the configurator, they
protect editing that profile (rendering with a profile stays public).

## Providers

| Variable | Used for |
|---|---|
| `XRDB_TMDB_READ_TOKEN` | TMDB v4 read token (preferred). Artwork, metadata, genres, age ratings, watch providers, title search. |
| `XRDB_TMDB_API_KEY` | TMDB v3 key (legacy alternative to the read token). |
| `XRDB_MDBLIST_API_KEY` | MDBList — IMDb, Rotten Tomatoes, Metacritic, Letterboxd, Trakt scores in one call. |
| `XRDB_OMDB_API_KEY` | OMDB supplemental ratings. |
| `XRDB_FANART_API_KEY` | Fanart.tv HD artwork and logos. |
| `XRDB_TRAKT_CLIENT_ID` | Trakt community ratings, and the app owners link their Trakt account to for watched progress on their posters. Linking uses Trakt's device sign-in, so the app needs no redirect page; it also needs `XRDB_CONFIG_ENCRYPTION_KEY`, since the tokens are stored encrypted with the profile. |
| `XRDB_TRAKT_CLIENT_SECRET` | Optional. The secret of the same Trakt app, sent on sign-in and token refresh from the server only; never logged. Trakt treats it as optional for device sign-in. |
| `XRDB_TRAKT_REDIRECT_URI` | The redirect URI listed on that Trakt app, sent on token refresh. Default `urn:ietf:wg:oauth:2.0:oob`. |
| `XRDB_SIMKL_CLIENT_ID` | SIMKL community ratings. |
| `XRDB_SIMKL_V2_CLIENT_ID` | A SIMKL client id registered for auth v2, which refuses every request that lacks a user token. Once the account is linked it replaces `XRDB_SIMKL_CLIENT_ID`, which carries on until then (SIMKL is skipped if neither works); see [SIMKL v2](docs/setup/simkl-v2.md). A per-render SIMKL key supplied by an owner is sent as before, without a token. |
| `XRDB_SIMKL_V2_CLIENT_SECRET` | The secret that goes with `XRDB_SIMKL_V2_CLIENT_ID`. Needed to link and to refresh the token; never logged. |
| `XRDB_PMDB_API_KEY` | PMDB (PublicMetaDB) community ratings. Create a key in your PMDB account settings. |
| `XRDB_IMDB_DATASET_DIR` | Directory for the local IMDb ratings dataset; unset disables it. |

No key is required for: Cinemeta artwork (Stremio/metahub), MyAnimeList,
AniList, and Kitsu ratings — those work out of the box.

## Anime ID mapping

Anime ratings need the render ID (IMDb/TMDB) translated to MAL/AniList/Kitsu
IDs. XRDB downloads the community
[Fribb/anime-lists](https://github.com/Fribb/anime-lists) dataset (~6 MB) into
`XRDB_CACHE_DIR` on first use, refreshes it weekly, and keeps serving the
cached copy if the source is unreachable. Titles missing from the dataset fall
back to a live per-ID lookup.

| Variable | Default | Description |
|---|---|---|
| `XRDB_ANIME_MAP_URL` | Fribb anime-lists (GitHub raw, jsDelivr mirror) | Override the primary mapping dataset URL. **Note:** The mapper uses a hard-coded jsDelivr/GitHub raw mirror as fallback when the primary source is unreachable. For self-hosted or air-gapped deployments requiring full URL control, the mirror must be changed in the mapper source code. |
| `XRDB_ANIME_MAP_FALLBACK_URL` | `https://arm.haglund.dev/api/v2` | Live per-ID mapping API for titles the dataset misses. Set to `off` to disable. |
| `XRDB_ANIME_MAP_REFRESH_HOURS` | `168` (7 days) | How old the cached dataset may get before a background re-download. Refreshes never block renders; a failed refresh keeps the existing copy. |

## Rating badge bloom

| Variable | Default | Description |
|---|---|---|
| `ratingBadgeBorderGlow` | off | Config key, not an environment variable. Blooms the badge outline outward instead of drawing a hard edge, so an outline tinted per rating site reads as a halo around the badge. |
| `ratingBadgeBorderGlowStrength` | `0` | Config key. How far the bloom reaches and how strongly it reads, 1-100. `0` keeps the built-in default; reach and intensity move together, so a higher value is a wider halo rather than a denser one. |

## IMDb dataset refresh

| Variable | Default | Description |
|---|---|---|
| `XRDB_IMDB_REFRESH_HOURS` | `24` (daily) | How often the local IMDb ratings index is rebuilt while the process runs. The dataset's own age check is only consulted on the first lookup, so without this a long-running container serves whatever it downloaded at startup and drifts further from IMDb the longer uptime is good. The rebuild happens in the background and the live index is only swapped once the replacement has parsed; a failed refresh leaves the previous copy serving. `0` turns it off. |
| `XRDB_DRAIN_SECONDS` | `0` | How long a stopping container keeps serving while `/readyz` answers 503, so a load balancer that health-checks it moves traffic away before the listener closes. For running two copies during a deploy. Add the same time to the container's stop grace period. `0` turns it off. |

## Top-rated ranking

| Variable | Default | Description |
|---|---|---|
| `XRDB_IMDB_TOP_RATED` | `false` | Build a top-rated film ranking for the badge. Requires `XRDB_IMDB_DATASET_DIR`. Streams IMDb's title-basics dataset weekly, not on every ratings refresh, to restrict the ranking to films, so it costs a large download; the ranking is XRDB's own, not IMDb's published list. |

## Folder writing

Writes rendered artwork into the media library for clients that cannot take a
remote URL. Off unless enabled — this is the only feature that modifies files
on disk. See [docs/setup/folder-writing.md](docs/setup/folder-writing.md).

| Variable | Default | Description |
|---|---|---|
| `XRDB_FOLDER_WRITER` | `false` | Enable writing artwork into the library. |
| `XRDB_LIBRARY_ROOTS` | _(unset)_ | Comma-separated directories to walk. Required when the folder writer is on. |
| `XRDB_FOLDER_WRITER_PROFILE` | _(unset)_ | Profile id or alias whose look library artwork takes. Unset uses the defaults. |
| `XRDB_FOLDER_WRITER_SURFACES` | `poster,backdrop` | Which artwork to write. `poster` → `poster.jpg`, `backdrop` → `fanart.jpg`, `logo` → `clearlogo.png`. |
| `XRDB_FOLDER_WRITER_OVERWRITE` | `false` | Replace artwork already present. Off keeps posters curated by hand. |
| `XRDB_FOLDER_WRITER_PACE_MS` | `250` | Delay between titles, so a first pass does not saturate the rating sources. |
| `XRDB_FOLDER_WRITER_INTERVAL_H` | `0` | Re-run the pass every N hours. `0` disables the schedule; a manual trigger still works. |

A title is only written when a `.nfo` beside it carries an IMDb or TMDB id.
Anything else is reported and skipped rather than guessed at.

## MDBList daily allowance

MDBList meters by the day, not by the second. The allowance goes by plan —
1,000/day free, up to 250,000 on the top tier — and every response reports what
is left of it. XRDB reads those headers and paces itself to spend
what is left evenly over the rest of the day, holding a reserve back so an
unusual burst — a cache invalidation, a catalogue crawl — does not finish the
day's budget. Short bursts still go straight out; only a sustained flood is
paced. Once the reserve is reached the rate drops to a floor of 0.2/s rather
than stopping.

When `XRDB_MDBLIST_API_KEY` holds several keys, XRDB checks each key's daily
allowance at startup and when a key is added, and keeps the result for a day so
a restart does not ask again. A key that cannot be checked is counted at the
smallest allowance seen until it answers.

| Variable | Default | Description |
|---|---|---|
| `XRDB_MDBLIST_RESERVE_PCT` | `25` | Percentage of the daily allowance held back as headroom, governing the **rate** every caller is paced at: as the remainder approaches this share, requests slow toward a floor so the allowance lasts the day. On a 100,000/day plan that keeps 25,000 spare. **Not the same as `XRDB_MDBLIST_SWEEP_RESERVE_PCT`**, which holds catalogue sweeps off a share of the allowance and leaves interactive renders at full speed. Set that one if a pre-warm is spending what your renders need. |
| `XRDB_MDBLIST_MAX_RPS` | `5` | Ceiling on the paced rate. Self-imposed rather than published: MDBList documents a daily allowance and no per-second rate, but its edge protection answers a fast burst with a 429. |
| `XRDB_MDBLIST_BURST` | `30` | How many requests may go out at once before pacing applies, so a catalogue page of a few dozen titles is not spread over minutes. |
| `XRDB_MDBLIST_BULK_CEILING_WAIT_MS` | `1000` | How long a caller naming itself a catalogue sweep may wait for MDBList's per-second band before its badge is left empty, so a sweep cannot take the queue from people. `0` turns it off. |

## SIMKL daily allowance

SIMKL meters by the day against the application rather than the key, so every
caller draws on one pool and the badge disappears for all of them once it is
spent. XRDB keeps a reserve that only interactive callers may spend. A caller is
bulk only when it identifies itself as sweeping the catalogue; one that does not
identify itself counts as interactive, because overspending is visible and a
missing badge is not.

| Variable | Default | Description |
|---|---|---|
| `XRDB_SIMKL_DAILY_LIMIT` | `15000` | The day's allowance. |
| `XRDB_SIMKL_BULK_RESERVE` | `6000` | How much of the allowance is kept for interactive callers. Setting it to the limit holds bulk callers off SIMKL entirely. |

## Cache tuning

| Variable | Default | Description |
|---|---|---|
| `XRDB_TTL_<PROVIDER>` | global TTL | Per-provider cache TTL in hours. A render is cached for the *minimum* TTL among the providers that contributed to it. Providers: `TMDB`, `MDBLIST`, `OMDB`, `FANART`, `TRAKT`, `SIMKL`, `MAL`, `ANILIST`, `KITSU`, `IMDBLOCAL`, `ALLOCINE`, `FILMWEB`, `PMDB`. Example: `XRDB_TTL_MDBLIST=4`. |
| `XRDB_TTL_SURFACE_<SURFACE>` | unset | Cache TTL in hours for one artwork surface: `POSTER`, `BACKDROP`, `THUMBNAIL` or `LOGO`. Set, it replaces the per-provider minimum for that surface rather than capping it, so a surface can be kept longer than its rating sources would allow as well as shorter. Unset, the surface keeps the minimum. A render that lost a badge is still capped by the degraded TTLs whatever surface it is. |

## Web (build/dev only)

| Variable | Description |
|---|---|
| `NEXT_PUBLIC_API_BASE_URL` | API origin the web app calls. Unset in the single-container image (same origin). Set for split deployments or local dev (`http://localhost:8787`). |
| `XRDB_API_PORT` / `XRDB_WEB_PORT` | Ports used by `make dev` (defaults `8787` / `3001`). |

Migrating from v2? Variable names changed — see
[docs/migrating-to-v3.md](docs/migrating-to-v3.md) for the mapping.
