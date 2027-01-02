# Changelog

All notable changes to XRDB are documented here.

## [4.3.1](https://github.com/IbbyLabs/XRDB/compare/v4.3.0...v4.3.1) (2027-01-02)


### Fixed

* **artwork:** show save messages on top of the picker ([9ce0de1](https://github.com/IbbyLabs/XRDB/commit/9ce0de12ab41a51dc8b9d3b3dcff5dc6e429ec57))
* **fanart:** match Czech and Ukrainian artwork to its language ([35ae829](https://github.com/IbbyLabs/XRDB/commit/35ae8290528316d28aa4adf605a3af0b75c1d87a))
* **product-context:** write the summary the way release-please does ([08009bd](https://github.com/IbbyLabs/XRDB/commit/08009bd398eecf365f209fa9e1afddfb488d5ccc))
* **ratings:** count slow titles on people's own keys separately ([367f254](https://github.com/IbbyLabs/XRDB/commit/367f254ed501d05329b130679bed072083f3cc48))
* **trakt:** keep a link changed while another server was editing it ([de5481d](https://github.com/IbbyLabs/XRDB/commit/de5481dfaf2155b1fce08ec6d5548ccb8064a2c3))
* **watched:** draw the bar when MDBList has a paused title (FR-222) ([6e7343e](https://github.com/IbbyLabs/XRDB/commit/6e7343e24e5c3d6b14fdb5eca2a8746153b9b177))

## [4.3.0](https://github.com/IbbyLabs/XRDB/compare/v4.2.1...v4.3.0) (2027-01-02)


### Added

* **overlays:** studio badge and full service logos (FR-252, FR-253) ([e6f6029](https://github.com/IbbyLabs/XRDB/commit/e6f6029196047aaf22a8790f17d4eb0375f6b7e0))


### Fixed

* **artwork:** keep the message for a failed choice until it saves or is dismissed ([7b7c974](https://github.com/IbbyLabs/XRDB/commit/7b7c9741e566c298649bd398e1f327653f5b2de0))
* **artwork:** save each choice to the profile it was made on, and give up after 30 seconds ([d7b69d4](https://github.com/IbbyLabs/XRDB/commit/d7b69d4a4bf741059b182a030bfdb9bfaca28d0b))
* **artwork:** save one title's choice without resending the rest ([7a86cb6](https://github.com/IbbyLabs/XRDB/commit/7a86cb6504910938400d1f684335bedc532e9282))
* **compose:** lead Marvel, Pixar and Lucasfilm shows by name (FR-252) ([e84a6c3](https://github.com/IbbyLabs/XRDB/commit/e84a6c39e76d9a170661757353d07f9d378d2394))
* **compose:** retry a logo 30 seconds after an outage ([2ab72b3](https://github.com/IbbyLabs/XRDB/commit/2ab72b33c62df769a24b7ecc38241e0eeb3a8096))
* **ratings:** redraw a picture missing a slow title's badge sooner ([2672a9e](https://github.com/IbbyLabs/XRDB/commit/2672a9e2da570e7b456d11c72eea6650c98e71fa))

## [4.2.1](https://github.com/IbbyLabs/XRDB/compare/v4.2.0...v4.2.1) (2026-12-25)

Choosing artwork for one title could lose your other saved choices if they hadn't loaded yet. That's fixed, along with five smaller problems. If your server uses an API key, please update.


### Fixed

* **profiles:** guard artwork choices like the other profile routes ([347a952](https://github.com/IbbyLabs/XRDB/commit/347a9521ccf6b59f9f9a23ca4a6a35ba79b0fcf6))
* **configurator:** never save over artwork choices that did not load ([8a61f8d](https://github.com/IbbyLabs/XRDB/commit/8a61f8d8db68fe6fe20688f4f5bf4ea4b239439e))
* **artwork:** bound the choices cache and fall back from a broken pick ([39edb56](https://github.com/IbbyLabs/XRDB/commit/39edb565dc93d533cffbea939699494ffb076f22))
* **trakt:** keep a link when the refusal is not about its token ([6cf275e](https://github.com/IbbyLabs/XRDB/commit/6cf275e1ad20cc0eb936293daf0f4aa15467de73))
* **warm:** run a warm that outlasts quiet hours every day ([00059be](https://github.com/IbbyLabs/XRDB/commit/00059beea8ebe0017d733739853fbfc88c6df077))
* **server:** read CF-Worker only from a trusted proxy ([0f77d72](https://github.com/IbbyLabs/XRDB/commit/0f77d72b58a733111e9f57b4202be7fb80c39c76))

## [4.2.0](https://github.com/IbbyLabs/XRDB/compare/v4.1.0...v4.2.0) (2026-12-19)


### Added

* **web:** See It in Action tour in the Start section and README ([#580](https://github.com/IbbyLabs/XRDB/issues/580)) ([9e9a102](https://github.com/IbbyLabs/XRDB/commit/9e9a102b71e2cd2f4ecf4506bc99bc409886902c))


### Fixed

* **configurator:** stop calling MediUX artwork textless (FR-251) ([13ed7e5](https://github.com/IbbyLabs/XRDB/commit/13ed7e56b3f0da1c96cf1c7f4b6962843af6699b))

## [4.1.0](https://github.com/IbbyLabs/XRDB/compare/v4.0.1...v4.1.0) (2026-12-19)


### Added

* **configurator:** filter the artwork picker by language (FR-251) ([50ba0cf](https://github.com/IbbyLabs/XRDB/commit/50ba0cf9cf5dfd1716909fa7509e2672b652ef11))
* **install:** set AIOMetadata landscape artwork to XRDB backdrops ([014ed2c](https://github.com/IbbyLabs/XRDB/commit/014ed2c6420f86e2922480f3ca32889870bb8df0))
* **posters:** watched progress for series and from MDBList (FR-222) ([014ed2c](https://github.com/IbbyLabs/XRDB/commit/014ed2c6420f86e2922480f3ca32889870bb8df0))


### Fixed

* **configurator:** caption textless artwork as No text (FR-251) ([896212d](https://github.com/IbbyLabs/XRDB/commit/896212defcfb7f58df35ff8b7e1131602a74b5fc))


### Documentation

* **readme:** retake the sample and configurator images from v4 ([9bd7c97](https://github.com/IbbyLabs/XRDB/commit/9bd7c97abfa00fd9827bb93d09fd017c974b9a8d))
* **readme:** show a picked artwork and watch progress in the samples ([0199e5d](https://github.com/IbbyLabs/XRDB/commit/0199e5d9407c46a8d5f53eb68a8c295475710707))

## [4.0.1](https://github.com/IbbyLabs/XRDB/compare/v4.0.0...v4.0.1) (2026-12-17)


### Fixed

* **v4:** fit the preview title row at 320px ([7c202cc](https://github.com/IbbyLabs/XRDB/commit/7c202ccd03ff93dde9426d839779a1cec24cd705))


### Documentation

* **v4:** count the two v4-only artwork controls in the mapping summary ([cef0bff](https://github.com/IbbyLabs/XRDB/commit/cef0bffa88f4d34608d2f4f6e0f2ed97b597af5f))
* **v4:** tidy the mapping summary sentence ([2fe7a4b](https://github.com/IbbyLabs/XRDB/commit/2fe7a4bffe56a6619dba0a9e0a7a2e3bacf73579))

## [4.0.0](https://github.com/IbbyLabs/XRDB/compare/v3.158.0...v4.0.0) (2026-12-17)


### Chores

* release 4.0.0 ([409a3a3](https://github.com/IbbyLabs/XRDB/commit/409a3a3360e28682756e447e625a872260815320))

## [3.158.0](https://github.com/IbbyLabs/XRDB/compare/v3.157.0...v3.158.0) (2026-12-14)


### Added

* **mediux:** read artwork from MediUX's public API, films and series ([124be89](https://github.com/IbbyLabs/XRDB/commit/124be893db590bcf8cf42d095b3e7fea42e31bde))


### Fixed

* **mediux:** ask for series artwork when TMDB says the title is a series ([2767dab](https://github.com/IbbyLabs/XRDB/commit/2767dab4852ab8e6f23b7910004880e3cf8b0776))
* **web:** start new configs with the age rating badge on ([72968ec](https://github.com/IbbyLabs/XRDB/commit/72968ec7f602738dcd38c42589affc59d616f1ef))
* **web:** stop always sending ageRating now the defaults agree ([df95ec8](https://github.com/IbbyLabs/XRDB/commit/df95ec83831036165a2ae9d044d4c3e086c0daed))


### Documentation

* **product-context:** regenerate for MediUX ([8b19486](https://github.com/IbbyLabs/XRDB/commit/8b19486f3f54f30bcae9fc988a86ecfbbcec88c8))

## [3.157.0](https://github.com/IbbyLabs/XRDB/compare/v3.156.0...v3.157.0) (2026-12-12)


### Added

* **warm:** quiet hours for cache warming and the IMDb refresh (FR-248) ([415d0cc](https://github.com/IbbyLabs/XRDB/commit/415d0ccc0bf8d5761192b49cd1b71f1db11345fe))


### Fixed

* **tmdb:** a film has no episodes, so its thumbnail uses its own artwork ([0e243d7](https://github.com/IbbyLabs/XRDB/commit/0e243d7fa457c2e2abc924904f25880cf4c59316))


### Documentation

* **variables:** quiet hours hold the startup warm only ([167344f](https://github.com/IbbyLabs/XRDB/commit/167344f1528d30968158f673b0bffd0ee506cf26))

## [3.156.0](https://github.com/IbbyLabs/XRDB/compare/v3.155.1...v3.156.0) (2026-12-10)


### Added

* **ratings:** owner-key parking and background fetch for held titles ([52d7cc7](https://github.com/IbbyLabs/XRDB/commit/52d7cc730779072ebd3025915a3ec5307b8c451c))
* **server:** count no-UA callers per CF-Worker zone and log it ([86daf39](https://github.com/IbbyLabs/XRDB/commit/86daf391f036fbc400f14e6de47f2cce18c55532))
* **warm:** set how many renders cache warming runs at once (FR-248) ([981cefe](https://github.com/IbbyLabs/XRDB/commit/981cefe3d19fb26a8f5266adecc4d71eddd3cf19))


### Fixed

* **logging:** log no-rating empty badges and skipped suppliers at debug ([6411246](https://github.com/IbbyLabs/XRDB/commit/6411246759ced9298ea95dc2984e72f8d8d9a743))

## [3.155.1](https://github.com/IbbyLabs/XRDB/compare/v3.155.0...v3.155.1) (2026-12-04)


### Fixed

* **profiles:** rate-limit setting a password on a passwordless profile ([294c863](https://github.com/IbbyLabs/XRDB/commit/294c86358e38cdce938b2069f79d2f765794db92))
* **render:** keep cover resizes of extreme-aspect art to the crop ([be7f24f](https://github.com/IbbyLabs/XRDB/commit/be7f24f311e102c8d9ad9397db50977405bc7ac4))
* **server:** bound the unnamed sweep detector's per-caller state ([1ad4a8e](https://github.com/IbbyLabs/XRDB/commit/1ad4a8e5f47eece7dce42a0bb4a2380bd1293fe2))

## [3.155.0](https://github.com/IbbyLabs/XRDB/compare/v3.154.3...v3.155.0) (2026-12-03)


### Added

* **logos:** prefer the requested country, add logoCountryOnly (FR-249) ([f3a2bd3](https://github.com/IbbyLabs/XRDB/commit/f3a2bd3f1c84e3246e775bd52923bd8341a1a26d))

## [3.154.3](https://github.com/IbbyLabs/XRDB/compare/v3.154.2...v3.154.3) (2026-12-03)


### Fixed

* **ratings:** classify not-found and missing keys on empty badges ([54ed32f](https://github.com/IbbyLabs/XRDB/commit/54ed32f388f9e54d8c458745cc12da2c58bb6cbf))
* **ratings:** serve expired cached ratings during a source hold-out ([8367552](https://github.com/IbbyLabs/XRDB/commit/8367552dc3f1cd9845a6065907d0b7b7a4af7933))


### Documentation

* note that held-out badges show an expired score for 30 days ([9627589](https://github.com/IbbyLabs/XRDB/commit/9627589b0db1eacb2b4e069a2def6955b3f5e564))

## [3.154.2](https://github.com/IbbyLabs/XRDB/compare/v3.154.1...v3.154.2) (2026-12-02)


### Fixed

* **ratings:** log why each badge is empty and stop counting absences as lost ([2ba79c5](https://github.com/IbbyLabs/XRDB/commit/2ba79c592286102ed280d63eea7771c824872238))

## [3.154.1](https://github.com/IbbyLabs/XRDB/compare/v3.154.0...v3.154.1) (2026-12-02)


### Performance

* **render:** resample with a fixed-point Catmull-Rom kernel ([b1d6f64](https://github.com/IbbyLabs/XRDB/commit/b1d6f64de55789284374ad6b8656c08af54edc5a))

## [3.154.0](https://github.com/IbbyLabs/XRDB/compare/v3.153.1...v3.154.0) (2026-12-01)


### Added

* **render:** cap each bulk caller at a share of the render slots ([2cc0f5a](https://github.com/IbbyLabs/XRDB/commit/2cc0f5a315e756ee3367543b9a57e7875b241b18))

## [3.153.1](https://github.com/IbbyLabs/XRDB/compare/v3.153.0...v3.153.1) (2026-11-29)


### Fixed

* **warm:** page through catalogues that declare skip ([a06311f](https://github.com/IbbyLabs/XRDB/commit/a06311f6673b6e138d29b1e35131fae2b8c1537b))
* **warm:** stop paging on a page with no ids new to its catalogue ([e63798d](https://github.com/IbbyLabs/XRDB/commit/e63798d8845c6cca77939f460ddd5af246c9656f))
* **web:** name Ibby as the Discord contact on privacy (FR-222) ([9838cc6](https://github.com/IbbyLabs/XRDB/commit/9838cc602ab217f42e0a21a4932333c0e42478d1))

## [3.153.0](https://github.com/IbbyLabs/XRDB/compare/v3.152.0...v3.153.0) (2026-11-28)


### Added

* **web:** add a privacy page and the Trakt notice (FR-222) ([760e181](https://github.com/IbbyLabs/XRDB/commit/760e1812e7d3cbffd76b0c5c7dca6068366e913e))


### Fixed

* **server:** disconnect Trakt when a profile is deleted (FR-222) ([d809c56](https://github.com/IbbyLabs/XRDB/commit/d809c56bb53804d6700bf5879c50009a3d719901))


### Documentation

* point to the privacy page and add the Trakt notice (FR-222) ([28f2846](https://github.com/IbbyLabs/XRDB/commit/28f2846fdd4cd4d1b9ce0a327a2e547950266053))
* **web:** clarify retention, ID links and delete on privacy (FR-222) ([cf807ba](https://github.com/IbbyLabs/XRDB/commit/cf807ba718e6a840a9836abfd5ee9c3dec605689))

## [3.152.0](https://github.com/IbbyLabs/XRDB/compare/v3.151.0...v3.152.0) (2026-11-28)


### Added

* **profile:** store a sealed Trakt link per profile (FR-222) ([099eb68](https://github.com/IbbyLabs/XRDB/commit/099eb68101434ef68b6b8cd886513fb730032173))
* **server:** draw watched progress on owners' movie posters (FR-222) ([372e95e](https://github.com/IbbyLabs/XRDB/commit/372e95e111dbc01796c4c8d7a4082fa59bcdb816))
* **watchprogress:** read owners' movie progress from Trakt (FR-222) ([9259d26](https://github.com/IbbyLabs/XRDB/commit/9259d2647d744825d0952aef7f6acab32b3d8684))
* **web:** link Trakt from the configurator (FR-222) ([396f1b5](https://github.com/IbbyLabs/XRDB/commit/396f1b5cb296c6173d73b31163f528f77918a864))


### Fixed

* **watchprogress:** keep the last map through Trakt failures (FR-222) ([7db1eab](https://github.com/IbbyLabs/XRDB/commit/7db1eab445a57044cab4bab1ee9176710b371ed9))
* **watchprogress:** renew short tokens in last quarter (FR-222) ([5f51c26](https://github.com/IbbyLabs/XRDB/commit/5f51c2682e427b841821581303c0861e549f4527))

## [3.151.0](https://github.com/IbbyLabs/XRDB/compare/v3.150.0...v3.151.0) (2026-11-28)


### Added

* **mdblist:** skip sweep lookups in the first minutes of each hour ([fbfba41](https://github.com/IbbyLabs/XRDB/commit/fbfba419e1647a266b387e00d8e86a6f9b6c5590))


### Fixed

* **mdblist:** exempt callers with no user agent from the quiet window ([1ef2d2a](https://github.com/IbbyLabs/XRDB/commit/1ef2d2a2bb46bb75dd0f53e9f423650dc9217aee))
* **server:** do not store a warm render a gate held a badge back from ([2fa69d5](https://github.com/IbbyLabs/XRDB/commit/2fa69d58a2b7850438d281255722537a626a7c24))

## [3.150.0](https://github.com/IbbyLabs/XRDB/compare/v3.149.0...v3.150.0) (2026-11-28)


### Added

* **ratings:** age a series still airing as this year's title (FR-210) ([dd1357d](https://github.com/IbbyLabs/XRDB/commit/dd1357d63234e052af6939abdcb4ef5a719602b1))
* **ratings:** give each source its own cache term by age (FR-210) ([9033930](https://github.com/IbbyLabs/XRDB/commit/90339302f5e6a3c4baeac32656f72dad072739e3))

## [3.149.0](https://github.com/IbbyLabs/XRDB/compare/v3.148.0...v3.149.0) (2026-11-28)


### Added

* **ratings:** cap a sweep's MDBList batches in flight ([663917c](https://github.com/IbbyLabs/XRDB/commit/663917cedc357cc99e16e8f9ac06858a9c3c29ee))
* **ratings:** log callers with no user agent that ask at a sweep's rate ([36853c1](https://github.com/IbbyLabs/XRDB/commit/36853c1330bf960876211b1b0a46cee1efa1b2ba))

## [3.148.0](https://github.com/IbbyLabs/XRDB/compare/v3.147.0...v3.148.0) (2026-11-27)


### Added

* **ring:** diamond, seal, signal bars, fill pill and dial (FR-240) ([f443497](https://github.com/IbbyLabs/XRDB/commit/f443497a4a3fe5df016e3ee4ef98fd83973b08dd))
* **web:** offer the new rating ring shapes (FR-240) ([a4de7ef](https://github.com/IbbyLabs/XRDB/commit/a4de7efb283c3f56a726d13929a4b7d470c8a535))

## [3.147.0](https://github.com/IbbyLabs/XRDB/compare/v3.146.2...v3.147.0) (2026-11-27)


### Added

* **admin:** reset a profile's password and provider keys ([de1f761](https://github.com/IbbyLabs/XRDB/commit/de1f76124ab6aa5be06d2ef883b665e3833a625d))


### Fixed

* **admin:** set the new password in the same write as the reset ([231bceb](https://github.com/IbbyLabs/XRDB/commit/231bcebe13cdc804ca2e875bce51b0ace920577a))
* **aiom:** limit installs per /64 and refuse https-to-http redirects ([8f613e2](https://github.com/IbbyLabs/XRDB/commit/8f613e2cb3882db13d14759e6475c3c7a6c8021c))
* **logging:** redact the preview token from access logs ([04f5cf2](https://github.com/IbbyLabs/XRDB/commit/04f5cf246664c64a71d159ac308b5f5d0c1de1d5))
* **profiles:** charge imports per profile and validate before hashing ([a90c7e6](https://github.com/IbbyLabs/XRDB/commit/a90c7e62ce8ce9b8d23ccf7cbe5325293ad2959b))
* **server:** believe CF-Connecting-IP only from a Cloudflare hop ([6067947](https://github.com/IbbyLabs/XRDB/commit/60679473afd49792f491e18438e63cb4c654b19a))

## [3.146.2](https://github.com/IbbyLabs/XRDB/compare/v3.146.1...v3.146.2) (2026-11-27)


### Fixed

* **ratings:** the failure breaker needs a streak lasting 10s to trip ([8fe5ec8](https://github.com/IbbyLabs/XRDB/commit/8fe5ec83fb4fde5523ae01c41ebc82efc6943076))

## [3.146.1](https://github.com/IbbyLabs/XRDB/compare/v3.146.0...v3.146.1) (2026-11-24)


### Fixed

* **profiles:** a profile without a type is a bad request ([34f6b28](https://github.com/IbbyLabs/XRDB/commit/34f6b286a6e7bb6b737a80be355e5c9003cd8c8e))

## [3.146.0](https://github.com/IbbyLabs/XRDB/compare/v3.145.1...v3.146.0) (2026-11-24)


### Added

* **profiles:** new profiles and imports need a password ([8475078](https://github.com/IbbyLabs/XRDB/commit/84750783d6f0aa763ead8a612b9cf16ded1c8dfc))

## [3.145.1](https://github.com/IbbyLabs/XRDB/compare/v3.145.0...v3.145.1) (2026-11-15)


### Fixed

* **render:** logo surface never returns the poster (BUG-304) ([31386f8](https://github.com/IbbyLabs/XRDB/commit/31386f872bee5af7e7ec2ee42af3aaba3b5792b9))
* **render:** transparent placeholder for a missing logo (BUG-304) ([ed80377](https://github.com/IbbyLabs/XRDB/commit/ed80377bef6fc59931fa7e4f93ae7738077cf340))

## [3.145.0](https://github.com/IbbyLabs/XRDB/compare/v3.144.0...v3.145.0) (2026-11-14)


### Added

* **render:** stack the Where to watch chips in a column (FR-245) ([6a09cdd](https://github.com/IbbyLabs/XRDB/commit/6a09cdd171844192d17fd7bc2cfa77cd37c76fb3))

## [3.144.0](https://github.com/IbbyLabs/XRDB/compare/v3.143.1...v3.144.0) (2026-11-14)


### Added

* **web:** configurator in every poster language (FR-244) ([427ed66](https://github.com/IbbyLabs/XRDB/commit/427ed6662cd64349d034130adab38a7b0155d204))
* **web:** route configurator text through a translation layer (FR-244) ([3090974](https://github.com/IbbyLabs/XRDB/commit/3090974b192a792157c0e959e05031b532c71c8d))
* **web:** Traditional Chinese for Taiwan and Hong Kong (FR-244) ([0476c48](https://github.com/IbbyLabs/XRDB/commit/0476c48f5b450e45183d00df9fe42efbbd3a197f))

## [3.143.1](https://github.com/IbbyLabs/XRDB/compare/v3.143.0...v3.143.1) (2026-11-11)


### Fixed

* **render:** thumbnails draw on their own caller allowance ([bd48130](https://github.com/IbbyLabs/XRDB/commit/bd48130548d536f171e641dd4d81fcc1532564b2))

## [3.143.0](https://github.com/IbbyLabs/XRDB/compare/v3.142.0...v3.143.0) (2026-11-09)


### Added

* **compose:** FR-243 awards border width, scaled rating width ([f166739](https://github.com/IbbyLabs/XRDB/commit/f166739d4631586251993f5f46c6709fda75a21a))

## [3.142.0](https://github.com/IbbyLabs/XRDB/compare/v3.141.1...v3.142.0) (2026-11-04)


### Added

* **compose:** blur feather setting, stronger top end, top blur ([a7183fe](https://github.com/IbbyLabs/XRDB/commit/a7183fe473b435b0e8e777003950611f76f52b11))


### Fixed

* **compose:** blur feather keeps an 8% ramp so even has no seam ([03985a6](https://github.com/IbbyLabs/XRDB/commit/03985a64916e3003793e7852b69285d150d1b864))
* **compose:** strong blur bands use a finer grid, no hard-edged smears ([eb90196](https://github.com/IbbyLabs/XRDB/commit/eb901966bdd00cca914f5dd3c01ebe1ed3fabc2d))

## [3.141.1](https://github.com/IbbyLabs/XRDB/compare/v3.141.0...v3.141.1) (2026-11-03)


### Fixed

* **tmdb:** settle bare ids under both kinds by vote count (BUG-303) ([32cd54f](https://github.com/IbbyLabs/XRDB/commit/32cd54f9b38f158f9352d8eef9a2759adea2aee3))

## [3.141.0](https://github.com/IbbyLabs/XRDB/compare/v3.140.1...v3.141.0) (2026-11-01)


### Added

* **configurator:** preview the image as Nuvio crops it per row (FR-237) ([6d1baa1](https://github.com/IbbyLabs/XRDB/commit/6d1baa103d7006e21dca34ff37a8e6ef9e2c8cbe))
* **ratings:** custom rating source from the owner's endpoint (FR-239) ([568610c](https://github.com/IbbyLabs/XRDB/commit/568610c3c334f5c0ca5835eba005386796d411c4))


### Fixed

* **ratings:** pace custom rating hosts by registrable domain (FR-239) ([f0f9371](https://github.com/IbbyLabs/XRDB/commit/f0f9371f309af5aac3a20310e89645e49173392d))

## [3.140.1](https://github.com/IbbyLabs/XRDB/compare/v3.140.0...v3.140.1) (2026-10-30)


### Fixed

* bound dataset parses, Simkl misses and ring shape cost ([4b82950](https://github.com/IbbyLabs/XRDB/commit/4b829501055fc2d8b81ae4d6ede8de05e836069a))
* **ring:** per-source marks sized by area on a dark pill (FR-238) ([63764db](https://github.com/IbbyLabs/XRDB/commit/63764dbf0ed3e27a700b4dcd1a085a423cb1fadb))
* **ring:** per-source marks span the ring width (FR-238) ([00ee37f](https://github.com/IbbyLabs/XRDB/commit/00ee37f3b04c9ac82c00c1cad759eef7864710ab))

## [3.140.0](https://github.com/IbbyLabs/XRDB/compare/v3.139.1...v3.140.0) (2026-10-30)


### Added

* **ring:** one rating ring per source with its logo (FR-238) ([a3b429b](https://github.com/IbbyLabs/XRDB/commit/a3b429b9f61729011a23addd90f7277e4e15a5f6))

## [3.139.1](https://github.com/IbbyLabs/XRDB/compare/v3.139.0...v3.139.1) (2026-10-30)


### Fixed

* **compose:** place IMDb-numbered episodes TMDB merges (BUG-302) ([744533e](https://github.com/IbbyLabs/XRDB/commit/744533e5f7a57cbbdf5783474b63705bac959045))

## [3.139.0](https://github.com/IbbyLabs/XRDB/compare/v3.138.0...v3.139.0) (2026-10-29)


### Added

* **ring:** disc, chip, hexagon, shield and verdict shapes (FR-240) ([5f8f6ea](https://github.com/IbbyLabs/XRDB/commit/5f8f6eaf89f955e00e1a125deb34b7c3d9297e61))
* **simkl:** use a v2 client id without a linked account ([e6d6316](https://github.com/IbbyLabs/XRDB/commit/e6d631650ac7469e4536dc61bb7d762c09140e5e))


### Fixed

* **compose:** keep real seasons out of the one-season fallback (BUG-302) ([a5bf3c4](https://github.com/IbbyLabs/XRDB/commit/a5bf3c428490a74a27cb23424f93ecef2fe50bbd))
* **ratings:** give wikidata a 6 h answer freshness window ([75a0215](https://github.com/IbbyLabs/XRDB/commit/75a0215a5d94b1cca9bf83e8c3ccfc1dca0ae8d1))
* **ring:** outlined hexagon and a pointed shield (FR-240) ([85e9fdb](https://github.com/IbbyLabs/XRDB/commit/85e9fdb92ed7896e639391e906c37f742207be48))
* **simkl:** map IMDb ids through /redirect, which needs no user token ([0f0caa4](https://github.com/IbbyLabs/XRDB/commit/0f0caa492e9191eb83634bc441b19815acd7a1ef))

## [3.138.0](https://github.com/IbbyLabs/XRDB/compare/v3.137.0...v3.138.0) (2026-10-24)


### Added

* **badges:** let rating badge Scale grow posters up to 600 (FR-237) ([3f58032](https://github.com/IbbyLabs/XRDB/commit/3f5803262c155cf4902d6d928c614e1d8c450191))

## [3.137.0](https://github.com/IbbyLabs/XRDB/compare/v3.136.0...v3.137.0) (2026-10-23)


### Added

* **imdb:** refresh IMDb ratings daily, keep top-rated weekly ([c3ade21](https://github.com/IbbyLabs/XRDB/commit/c3ade21ee745bffd1e267fd2c95040c2712b3c6a))

## [3.136.0](https://github.com/IbbyLabs/XRDB/compare/v3.135.0...v3.136.0) (2026-10-23)


### Added

* **thumbnail:** add a safe side inset for apps that crop (FR-237) ([6ed1817](https://github.com/IbbyLabs/XRDB/commit/6ed1817dcdc12dc0deb36071f7674b6a3fd870ea))


### Fixed

* **provider:** drop a probed limit once its key has left the ring ([685cb65](https://github.com/IbbyLabs/XRDB/commit/685cb6577f671cc767437ec693884cd7d03cdc74))


### Documentation

* **license:** license XRDB under AGPL-3.0 ([1329e2c](https://github.com/IbbyLabs/XRDB/commit/1329e2caa31e6e59eaae76502dd45a6d8ca0ba8c))

## [3.135.0](https://github.com/IbbyLabs/XRDB/compare/v3.134.0...v3.135.0) (2026-10-23)


### Added

* **compose:** bottom fade, bottom blur and a bottom logo margin ([2d27ba5](https://github.com/IbbyLabs/XRDB/commit/2d27ba50070b26299b6f35d44333ecc2fe69c738))


### Fixed

* **compose:** measure the logo margin from the top of a bottom ratings row ([4f37382](https://github.com/IbbyLabs/XRDB/commit/4f37382989e3b0c58786b006fc5f01eb965f2bb6))

## [3.134.0](https://github.com/IbbyLabs/XRDB/compare/v3.133.0...v3.134.0) (2026-10-23)


### Added

* **provider:** measure each MDBList key's daily allowance (FR-186) ([a0e9e5d](https://github.com/IbbyLabs/XRDB/commit/a0e9e5df323e004c1cec37ba9f3a3d798007dd33))


### Fixed

* **compose:** keep absences across restarts and key Wikidata's without type ([e745856](https://github.com/IbbyLabs/XRDB/commit/e745856d7611b2d6aa2a9a7ff9057c77988118e5))
* **docker:** point the sample compose at releases rather than dev builds ([e450619](https://github.com/IbbyLabs/XRDB/commit/e450619bf7517e0ccd6d063e5f3135f6db94cc85))

## [3.133.0](https://github.com/IbbyLabs/XRDB/compare/v3.132.0...v3.133.0) (2026-10-23)


### Added

* **compose:** report what happens to empty ratings answers ([9f8f074](https://github.com/IbbyLabs/XRDB/commit/9f8f07490da8869b4457a4825abc10b017cba885))

## [3.132.0](https://github.com/IbbyLabs/XRDB/compare/v3.131.4...v3.132.0) (2026-10-23)


### Added

* **compose:** disc releases on the release status badge (FR-236) ([af11e43](https://github.com/IbbyLabs/XRDB/commit/af11e436854d6198cf7416e534dc0ad839147c02))

## [3.131.4](https://github.com/IbbyLabs/XRDB/compare/v3.131.3...v3.131.4) (2026-10-20)


### Fixed

* bound request-keyed state in providersCountry, TMDB kind misses, upcoming regions and absence streaks ([cbc1d1f](https://github.com/IbbyLabs/XRDB/commit/cbc1d1f8588c8a86044780931fcb4bd9e6f8a803))
* **compose:** bound the logo shadow mask so spread and offsets cannot grow it past 4M cells ([d92e088](https://github.com/IbbyLabs/XRDB/commit/d92e08811a5c2a3ced9d5b5d383607292ed19586))
* **compose:** recover panics in render goroutines and in ratings fetches ([2e423a3](https://github.com/IbbyLabs/XRDB/commit/2e423a3b80e44947d55d9971dfae092efe8bcc35))
* **config:** accept only language codes for language and fallbackLanguage ([9ff99b3](https://github.com/IbbyLabs/XRDB/commit/9ff99b3f74662951984928906f27af791498f438))
* **provider:** charge only instance-keyed calls to a source's shared daily budget ([7708e09](https://github.com/IbbyLabs/XRDB/commit/7708e09c833eb5181211d32bfcb01eab3865518b))
* **render:** refuse media ids that are not one path segment and escape ids in provider URLs ([67093ec](https://github.com/IbbyLabs/XRDB/commit/67093ec281c47fd77765d50af4fc27738503fb2f))
* **server:** cap an IPv6 caller by its /64 ([d69013f](https://github.com/IbbyLabs/XRDB/commit/d69013f1f08a8d1382ad0f5b64e9ac5b1d60a160))
* **server:** write render-placeholder ids as valid JSON strings ([316a454](https://github.com/IbbyLabs/XRDB/commit/316a454f8f57e2241bc5f776a34a0edf6e6a92d1))
* **warm:** recover a panic in an in-process warm render and count it as failed ([4826d57](https://github.com/IbbyLabs/XRDB/commit/4826d57cb83b8d01766c330071c6e7660da07396))

## [3.131.3](https://github.com/IbbyLabs/XRDB/compare/v3.131.2...v3.131.3) (2026-10-20)


### Fixed

* **aiometadata:** answer a refused private address with 400 so the reason reaches the browser ([355fb35](https://github.com/IbbyLabs/XRDB/commit/355fb355a341849fc90126f03039a470eb1805be))
* **aiometadata:** limit the install proxy to public addresses unless XRDB_AIOM_ALLOW_PRIVATE is set ([2b76b4d](https://github.com/IbbyLabs/XRDB/commit/2b76b4d43a938e8fecd5783e21145a9fc3043cdc))
* **aiometadata:** name XRDB_AIOM_ALLOW_PRIVATE when the install refuses a private address ([39098bb](https://github.com/IbbyLabs/XRDB/commit/39098bb13b4b042001e0cedc97a423704478f164))
* **profiles:** assign new profile ids server-side and refuse ids that shadow an alias or uuid ([1632ff4](https://github.com/IbbyLabs/XRDB/commit/1632ff45434ee6a4b368f527459913c259e15af5))
* **profiles:** leave v2 credential keys out of passwordless profile reads and exports ([3a56814](https://github.com/IbbyLabs/XRDB/commit/3a56814ee5be9320517ec89a1b5b2d559b28c4ae))

## [3.131.2](https://github.com/IbbyLabs/XRDB/compare/v3.131.1...v3.131.2) (2026-10-19)


### Performance

* **ratings:** hold repeated absences on a 30m, 6h, 1d, 1w ladder ([1ba8f44](https://github.com/IbbyLabs/XRDB/commit/1ba8f44119e7a062513dfa7d9df293f781f790c5))
* **ratings:** keep absence streaks across evictions and restarts ([d536196](https://github.com/IbbyLabs/XRDB/commit/d5361967df510fcb5de6caa779ed8f901b731411))

## [3.131.1](https://github.com/IbbyLabs/XRDB/compare/v3.131.0...v3.131.1) (2026-10-19)


### Fixed

* **tmdb:** stop old films reading as in cinemas (BUG-301) ([47af414](https://github.com/IbbyLabs/XRDB/commit/47af4143f3f6d03b3a8f8040f02b8c628fb39c26))

## [3.131.0](https://github.com/IbbyLabs/XRDB/compare/v3.130.0...v3.131.0) (2026-10-19)


### Added

* **web:** group display settings under section headings ([b8b7580](https://github.com/IbbyLabs/XRDB/commit/b8b7580ddd636de74977672945a44bb54e399464))
* **web:** pin a small preview on narrow screens once the main one scrolls away ([8658443](https://github.com/IbbyLabs/XRDB/commit/86584431357a2183f99444296adf66830b34dccd))


### Fixed

* **web:** hide the pinned preview while the footer is on screen ([6c0d288](https://github.com/IbbyLabs/XRDB/commit/6c0d288c8e0dbb909f7d700485f1604c7445b69c))
* **web:** label configurator switches and mark their groups as headings ([b5f7056](https://github.com/IbbyLabs/XRDB/commit/b5f705621f464f961819cf2361183877d22503af))
* **web:** name the fine tuning switch by its visible label ([b0b5b17](https://github.com/IbbyLabs/XRDB/commit/b0b5b172921a70bc4a37924977837ccd1972a74c))
* **web:** outline off switches and keep colour fades under reduced motion ([36e9405](https://github.com/IbbyLabs/XRDB/commit/36e94051fa1163e302b7d0ec2f5c1ebfc6c61fe2))
* **web:** shrink the pinned preview and leave room below the last controls ([62ee68e](https://github.com/IbbyLabs/XRDB/commit/62ee68e12c950481be9371218f359368452b6603))

## [3.130.0](https://github.com/IbbyLabs/XRDB/compare/v3.129.2...v3.130.0) (2026-10-19)


### Added

* **compose:** rate and draw an anime season by its own entry (FR-233) ([d5cf837](https://github.com/IbbyLabs/XRDB/commit/d5cf8371453c9d5bc2485c18a3076fdc842cf565))


### Fixed

* **animemap:** count only a numbered season as earlier (FR-233) ([513ea7a](https://github.com/IbbyLabs/XRDB/commit/513ea7a48a6bbfa9f40370ae8172abbd1f69d501))
* **compose:** keep the series age rating on a later season (FR-233) ([a67a83e](https://github.com/IbbyLabs/XRDB/commit/a67a83e1d9d02b00442a6420aa73c8bb73c9f580))
* **tmdb:** sweep expired season episode-number cache entries ([0e758b1](https://github.com/IbbyLabs/XRDB/commit/0e758b14d872b504a9979bf9638d1bc762aa2843))

## [3.129.2](https://github.com/IbbyLabs/XRDB/compare/v3.129.1...v3.129.2) (2026-10-19)


### Fixed

* **mal:** fall back only for an entry with no season field (BUG-300) ([cf6a436](https://github.com/IbbyLabs/XRDB/commit/cf6a43616f6ee086ccb408f877e6109de5949580))
* **mal:** score episodes of a sole seasonless anime entry (BUG-300) ([f1a428d](https://github.com/IbbyLabs/XRDB/commit/f1a428d07dd457de3938cd079f1db6f0fb564338))

## [3.129.1](https://github.com/IbbyLabs/XRDB/compare/v3.129.0...v3.129.1) (2026-10-19)


### Fixed

* **compose:** rate a located episode at its TMDB numbers (BUG-299) ([3badfde](https://github.com/IbbyLabs/XRDB/commit/3badfde78abd33e0e54ea3f0d557bfca841d66a2))

## [3.129.0](https://github.com/IbbyLabs/XRDB/compare/v3.128.3...v3.129.0) (2026-10-19)


### Added

* **compose:** no badges on an episode with no ratings yet (FR-234) ([0a7c886](https://github.com/IbbyLabs/XRDB/commit/0a7c8865123907e6e85740213a02a9c87b2bb4aa))


### Fixed

* **compose:** place episodes TMDB numbers on across seasons (BUG-299) ([c7accfe](https://github.com/IbbyLabs/XRDB/commit/c7accfef1dc1b9b8e6c0b5867067f0a1f6a5f7e6))
* **server:** cap an unaired episode's render below the default (FR-234) ([a918aa1](https://github.com/IbbyLabs/XRDB/commit/a918aa1dc2bdb5a5bd5c25dbfa8002d2db49d4f4))
* **tmdb:** cache season episode numbers and keep filed ones (BUG-299) ([9f2e5b1](https://github.com/IbbyLabs/XRDB/commit/9f2e5b16a49e2547b2a047b876b8528f03ab3dfd))

## [3.128.3](https://github.com/IbbyLabs/XRDB/compare/v3.128.2...v3.128.3) (2026-10-19)


### Fixed

* **compose:** place an aired anime season TMDB packs into one (BUG-298) ([fd6f3c0](https://github.com/IbbyLabs/XRDB/commit/fd6f3c065d0e24fcb61cf260e2ba30ac71e2ff75))

## [3.128.2](https://github.com/IbbyLabs/XRDB/compare/v3.128.1...v3.128.2) (2026-10-18)


### Fixed

* **server:** revalidate browser previews of inline configs (BUG-296) ([0d52f7d](https://github.com/IbbyLabs/XRDB/commit/0d52f7d63f8011323704933d8c3264117f471df7))

## [3.128.1](https://github.com/IbbyLabs/XRDB/compare/v3.128.0...v3.128.1) (2026-10-17)


### Fixed

* **badges:** draw the hanging rank tab before the corner plates ([0f2724f](https://github.com/IbbyLabs/XRDB/commit/0f2724fc505438ab33a05a6bb82a440302b1fd2c))

## [3.128.0](https://github.com/IbbyLabs/XRDB/compare/v3.127.0...v3.128.0) (2026-10-17)


### Added

* **badges:** best-resolution quality mode, 1080p/720p/CAM (FR-232) ([ab7aefe](https://github.com/IbbyLabs/XRDB/commit/ab7aefeb99fa87841ea65e4d323222d81e668565))


### Fixed

* **badges:** recheck tierless quality answers, PreDVD is CAM (FR-232) ([b87a3ea](https://github.com/IbbyLabs/XRDB/commit/b87a3ea31211dd7e72009200ea679ba949862fcf))
* **ratings:** judge MAL episode scores on the episode numbers (FR-220) ([49601ab](https://github.com/IbbyLabs/XRDB/commit/49601ab61c101c1fdfcb7aa8b12a13026b2dedc5))

## [3.127.0](https://github.com/IbbyLabs/XRDB/compare/v3.126.0...v3.127.0) (2026-10-16)


### Added

* **admin:** count ratings stage cuts per source (FR-217) ([d36eb77](https://github.com/IbbyLabs/XRDB/commit/d36eb776409c3282ea42019b4c429aa0d1e8cfe9))
* **admin:** Sources tab with success rate and timeouts (FR-217) ([1cca4e2](https://github.com/IbbyLabs/XRDB/commit/1cca4e218af68887a60d6993736104f652e96182))
* **badges:** choose the genre and rating badge font (FR-216) ([ae6f45c](https://github.com/IbbyLabs/XRDB/commit/ae6f45c6e86842042eceacabc3640ee3dcea9b71))
* **badges:** frosted-glass blur behind badges and the logo (FR-225) ([df3f08b](https://github.com/IbbyLabs/XRDB/commit/df3f08b8bf76802c1562562be99669ee725ec446))
* **badges:** option to hide the digital release status (FR-231) ([5fcf15f](https://github.com/IbbyLabs/XRDB/commit/5fcf15fda3f82e29bc60329d6f42aeb8a0d228de))
* **badges:** pill borders and title case for release and rank (FR-231) ([162f29f](https://github.com/IbbyLabs/XRDB/commit/162f29f5509e7d487458eb0bbdef14a275444d0b))
* **badges:** pill style and date format for release status (FR-231) ([70f36a7](https://github.com/IbbyLabs/XRDB/commit/70f36a782a59f6955fc5c6717453d8c8edbcb895))
* **badges:** trending rank position and pill style (FR-231, BUG-295) ([9150bf5](https://github.com/IbbyLabs/XRDB/commit/9150bf58222018716d55952e44f2b495195c5f53))
* **compose:** log the caller class on an artwork stage cut ([cfe6d6b](https://github.com/IbbyLabs/XRDB/commit/cfe6d6b5d37e76a7920c1169aa20ae5553db0d67))
* **compose:** opt-in disk cache for source artwork (FR-229) ([44d8f60](https://github.com/IbbyLabs/XRDB/commit/44d8f60087e5fb983e0c8ff094435a3b7db53fb1))
* **configurator:** remember the instance key on a device (FR-215) ([3810524](https://github.com/IbbyLabs/XRDB/commit/3810524463e347d21b841390b348b3edb157443b))
* **ratings:** adjustable gap between badge logo and score (FR-230) ([7d9147f](https://github.com/IbbyLabs/XRDB/commit/7d9147fa4840679977d3e6df26704d16f6a5bd65))
* **ratings:** custom rating source icons and icon pack import (FR-227) ([fd42b17](https://github.com/IbbyLabs/XRDB/commit/fd42b17cd43bf645789f56f41f739d1b69b3911e))
* **ratings:** option to keep RT certified and rotten marks (FR-227) ([1d02a0b](https://github.com/IbbyLabs/XRDB/commit/1d02a0b2edf211bda2a921d04d64e0226a00c32d))
* **ratings:** per-episode MAL scores on anime episode artwork (FR-220) ([b11ad3f](https://github.com/IbbyLabs/XRDB/commit/b11ad3f3fb69dab8d6e767fc635619260924a51d))
* **simkl:** link a SIMKL auth v2 account and send its token ([50d1f6b](https://github.com/IbbyLabs/XRDB/commit/50d1f6ba60ec515c644caca49ea7e1a246d1e4c6))
* **warm:** warm a catalogue's own XRDB artwork URLs through the handler ([d73529c](https://github.com/IbbyLabs/XRDB/commit/d73529cd1b38abada6f8b72f966f9a4d2ec9c3dd))
* **warm:** warm under the key a render URL uses, with a chosen profile ([83982f8](https://github.com/IbbyLabs/XRDB/commit/83982f8285bbe02889a3b9c2f6bd572ff84c96b2))


### Fixed

* **badges:** fit a single row to the full poster width (BUG-292) ([01db4b3](https://github.com/IbbyLabs/XRDB/commit/01db4b3b880ff4f575e04af15967023035cb3982))
* **badges:** rank pill takes the release pill's size and inset (FR-231) ([3972231](https://github.com/IbbyLabs/XRDB/commit/39722315272260803e74931f1611981a3d6bcb84))
* **configurator:** import pack icons for selected sources only (FR-227) ([e5d3a1f](https://github.com/IbbyLabs/XRDB/commit/e5d3a1fe3fb8c6c7fd17491e4c26a2c69055a7dd))
* **genre:** bold, tight, shadowed label for the clean style (FR-213) ([c0a5fcb](https://github.com/IbbyLabs/XRDB/commit/c0a5fcba36f19fba23f071eb9868fff333a72c0c))
* **genre:** give a bottom-centre clean label its own band (FR-213) ([132eb95](https://github.com/IbbyLabs/XRDB/commit/132eb959636c6982960181ac84391c4b9ddaecd3))
* **genre:** size the clean label to the frame like v2 (FR-213) ([8810d53](https://github.com/IbbyLabs/XRDB/commit/8810d53fedfdc5d8c758870228fb7c69c0b4bc09))
* **genre:** v2's grotesque grey label for the clean style (FR-213) ([fa2f10a](https://github.com/IbbyLabs/XRDB/commit/fa2f10af1ab2a0389334b23fec053c5ecf3580d2))
* **mdblist:** give sweeps a 2.5s header bound, keep 1s for people ([7704ab0](https://github.com/IbbyLabs/XRDB/commit/7704ab08e6fc5f8129651345f8dcc556059eb011))
* **ratings:** cache renders with a failed custom icon briefly (FR-227) ([1292e32](https://github.com/IbbyLabs/XRDB/commit/1292e322659b86764d77ea5593b5bede538904ba))
* **ratings:** cap custom mark size and bound decodes (FR-227) ([aa3e17e](https://github.com/IbbyLabs/XRDB/commit/aa3e17e1a679e48ce071d3bc01167a1847878dbe))
* **ratings:** match MAL episode titles for every profile language (FR-220) ([97d1904](https://github.com/IbbyLabs/XRDB/commit/97d1904405b8ea6f842d6044340ad7706169799e))
* **ratings:** read batched Letterboxd from its score (BUG-297) ([418bf9e](https://github.com/IbbyLabs/XRDB/commit/418bf9e63cc6d85f9e6ada97b129789a03e651cd))
* **simkl:** log only a bare OAuth error code ([3976b9d](https://github.com/IbbyLabs/XRDB/commit/3976b9d72bb4131bb345e88ec027ea9ef6c27736))

## [3.126.0](https://github.com/IbbyLabs/XRDB/compare/v3.125.0...v3.126.0) (2026-10-13)


### Added

* **compose:** name the source an artwork stage cut was waiting on ([c51a55d](https://github.com/IbbyLabs/XRDB/commit/c51a55df81cae398ea44894df97b56469d60d575))
* **trending:** hang the rank tab from the top edge, sized (FR-226) ([5b89d5b](https://github.com/IbbyLabs/XRDB/commit/5b89d5b4cee6f7949be4dddc4e19b83d42ec17c1))
* **trending:** set the tile colour of the tag and rank tab (FR-226) ([1931c9a](https://github.com/IbbyLabs/XRDB/commit/1931c9ae5496cde7886a08bddb95d71af59d1114))
* **trending:** show today's trending rank as a tab (FR-226) ([58f741d](https://github.com/IbbyLabs/XRDB/commit/58f741dde08b08c551b9f873a9cffd5dcdcd53b1))


### Fixed

* **trending:** key ranks by kind and by the list's day (FR-226) ([80e7c5b](https://github.com/IbbyLabs/XRDB/commit/80e7c5bd6d4527f68e2bb2f6eb743fb8f9922a48))
* **trending:** match the trending list by film or series ([527e68c](https://github.com/IbbyLabs/XRDB/commit/527e68c4443a8b5e02b69d706edb609a0e898c40))

## [3.125.0](https://github.com/IbbyLabs/XRDB/compare/v3.124.0...v3.125.0) (2026-10-13)


### Added

* **mdblist:** learn a key's batch cap from a refused or cut batch ([c255add](https://github.com/IbbyLabs/XRDB/commit/c255addb7b9622a1875335ab6126af584d149562))
* **server:** give a 4K render a longer wait that leaves the queue alone ([2722701](https://github.com/IbbyLabs/XRDB/commit/272270118cb9139f430b2c37f61cd5fd28debe1e))


### Fixed

* **mdblist:** name the refusal status when the batch size drops ([a1d4be1](https://github.com/IbbyLabs/XRDB/commit/a1d4be10117ea71fb7960cb320d3c1d3e00e3b29))
* **server:** let one 4K render at a time join the queue's head ([3938e83](https://github.com/IbbyLabs/XRDB/commit/3938e83a6a0f8f804703150b2a4763ddd24ba12a))


### Documentation

* **variables:** give the ratings cache its real entry cap (FR-201) ([252caba](https://github.com/IbbyLabs/XRDB/commit/252cabafb1605be9a86a1a0ef3fe6c4dc96695bb))

## [3.124.0](https://github.com/IbbyLabs/XRDB/compare/v3.123.0...v3.124.0) (2026-10-13)


### Added

* **mdblist:** batch a sweep's lookups into one request ([6fb1979](https://github.com/IbbyLabs/XRDB/commit/6fb1979b6a7e688bf7136d8d2b0c83450d74a336))
* **providers:** choose which services show, and how many (FR-223) ([5bec1cf](https://github.com/IbbyLabs/XRDB/commit/5bec1cfe17b9d84250a1ef394cdf0da4f3fa441e))


### Documentation

* **env:** list the MDBList batch settings in the template ([726c298](https://github.com/IbbyLabs/XRDB/commit/726c2981cc1752fc8ffacf9438a7612e18744bae))
* **stremio:** install the addon above Cinemeta ([1e05f39](https://github.com/IbbyLabs/XRDB/commit/1e05f39aac6a717d13f09fb33353c52eaac7bbc4))

## [3.123.0](https://github.com/IbbyLabs/XRDB/compare/v3.122.2...v3.123.0) (2026-10-13)


### Added

* **badges:** choose the score text colour on rating badges (FR-224) ([ba71e2b](https://github.com/IbbyLabs/XRDB/commit/ba71e2b162b23bbf89fe171e464ecc59a6036c3d))
* **badges:** set the space between rating badges (FR-221) ([095f8be](https://github.com/IbbyLabs/XRDB/commit/095f8be5fbd8c288cc3517eee7a010d7384c5882))
* **metaline:** toggle the line's genre apart from the badge (BUG-290) ([0ae36d8](https://github.com/IbbyLabs/XRDB/commit/0ae36d8fd429520634dd0168ee158eae3659b74e))
* **provider:** take a base URL override for six more sources (FR-218) ([0be8085](https://github.com/IbbyLabs/XRDB/commit/0be8085f2a666491fef6a046b7b741814a32dfb8))


### Fixed

* **badges:** count the edge offset when fitting the strip (BUG-292) ([f4c22c8](https://github.com/IbbyLabs/XRDB/commit/f4c22c880d3a7f6cd78d65b2633fd8bc1190501f))
* **badges:** fit a single-row strip to the poster width (BUG-292) ([e4e6146](https://github.com/IbbyLabs/XRDB/commit/e4e6146eb62429d1a845a5c73b619ace3fa5359f))
* **configurator:** name the profile a save goes to (BUG-289) ([5a584aa](https://github.com/IbbyLabs/XRDB/commit/5a584aa6219cf230462f0e7cef208af80dc49d29))
* **configurator:** stack the other-profile notice (BUG-289) ([de99348](https://github.com/IbbyLabs/XRDB/commit/de99348892124166de197448302328b5a561a60c))
* **metaline:** keep existing cache keys for the genre toggle (BUG-290) ([9ae39de](https://github.com/IbbyLabs/XRDB/commit/9ae39de798506abd1d0a06656b474620f3a8f5b0))
* **provider:** drop the OMDb Metacritic label's denominator (BUG-288) ([415492b](https://github.com/IbbyLabs/XRDB/commit/415492bba1a4131d53589cdd1c36b99948441934))
* **trakt:** rate episodes of tmdb:tv: series ([f1e3de6](https://github.com/IbbyLabs/XRDB/commit/f1e3de6381578be388ab31130b3967abdc3c85ce))


### Performance

* **cache:** keep recognised sweep renders out of the render cache ([8ba7716](https://github.com/IbbyLabs/XRDB/commit/8ba771676e33d18ff3f38c9dd88d1a40858d3e3f))


### Documentation

* **variables:** list the per-source base URL overrides (FR-218) ([e3a697e](https://github.com/IbbyLabs/XRDB/commit/e3a697e2bf1504bd730d7b6313dc35df76cbd54a))

## [3.122.2](https://github.com/IbbyLabs/XRDB/compare/v3.122.1...v3.122.2) (2026-10-10)


### Fixed

* **cache:** keep a rate-limited render only until the source's Retry-After ([e413ac9](https://github.com/IbbyLabs/XRDB/commit/e413ac909bb7ff67c38eebe937b69e8866fe6ccd))

## [3.122.1](https://github.com/IbbyLabs/XRDB/compare/v3.122.0...v3.122.1) (2026-10-10)


### Fixed

* **trakt:** rate episodes from one season request instead of two empty lookups ([86e7e5d](https://github.com/IbbyLabs/XRDB/commit/86e7e5d4ab3c31b3c7a3d98a8015015346b337c2))


### Documentation

* **context:** Trakt rates episodes ([faa09a4](https://github.com/IbbyLabs/XRDB/commit/faa09a4e4081a6d8bf521ed49a70ac402a860e83))

## [3.122.0](https://github.com/IbbyLabs/XRDB/compare/v3.121.0...v3.122.0) (2026-10-10)


### Added

* **server:** report not ready for a set time before shutting down ([fa0ec88](https://github.com/IbbyLabs/XRDB/commit/fa0ec88c4c3ef0efc374f18712cd05c8f8d286d0))


### Fixed

* **cache:** write cache files and snapshots atomically ([fa32a90](https://github.com/IbbyLabs/XRDB/commit/fa32a9033c28b2d07a641f2d34f2db3d3d126957))

## [3.121.0](https://github.com/IbbyLabs/XRDB/compare/v3.120.4...v3.121.0) (2026-10-10)


### Added

* **compose:** longer rating terms for older titles and settled Wikidata scores ([5a88d17](https://github.com/IbbyLabs/XRDB/commit/5a88d17d14c4223e3bef6797198a2802ab0d6ce6))
* **provider:** log in-flight count and refusal text on a throttle ([999088b](https://github.com/IbbyLabs/XRDB/commit/999088b8dcce659328883a40df34bc8a5b8fc390))

## [3.120.4](https://github.com/IbbyLabs/XRDB/compare/v3.120.3...v3.120.4) (2026-10-09)


### Fixed

* **docker:** pull base images from the GCR mirror ([4b05898](https://github.com/IbbyLabs/XRDB/commit/4b0589881af8f66fd88e5a5683c2bbd8160ab4f8))

## [3.120.3](https://github.com/IbbyLabs/XRDB/compare/v3.120.2...v3.120.3) (2026-10-09)


### Fixed

* **compose:** fill release status from TMDB under Fanart art (BUG-293) ([7fa7d77](https://github.com/IbbyLabs/XRDB/commit/7fa7d77154ebd003a49be9e118fddd593db33263))
* **compose:** fill the info line from TMDB under Fanart art (BUG-293) ([b81c679](https://github.com/IbbyLabs/XRDB/commit/b81c6791c947bb7bfffc562c9229ae7082332d7c))

## [3.120.2](https://github.com/IbbyLabs/XRDB/compare/v3.120.1...v3.120.2) (2026-10-09)


### Fixed

* **wikidata:** bound the body read once headers arrive ([9c4bd46](https://github.com/IbbyLabs/XRDB/commit/9c4bd46c0a90e180d1b2a401cd3de55da273543b))
* **wikidata:** time a request from its paced slot, not from the queue ([84bcaf9](https://github.com/IbbyLabs/XRDB/commit/84bcaf9baa7edf25d0b7ab163de394edc5d21128))

## [3.120.1](https://github.com/IbbyLabs/XRDB/compare/v3.120.0...v3.120.1) (2026-10-05)


### Fixed

* **wikidata:** end a batch query once no caller is waiting on it ([87aace6](https://github.com/IbbyLabs/XRDB/commit/87aace66f9cc4761b0b37c8b163146d691236815))

## [3.120.0](https://github.com/IbbyLabs/XRDB/compare/v3.119.7...v3.120.0) (2026-10-05)


### Added

* **wikidata:** ask about every waiting title in one query ([621f2da](https://github.com/IbbyLabs/XRDB/commit/621f2da8f81abe55771825997fc66c6748ad0799))


### Fixed

* **ratings:** say on the answered line whether the source was called ([fec4513](https://github.com/IbbyLabs/XRDB/commit/fec451302806aaa3cbd6dcc108f562c0273782d7))
* **wikidata:** the first caller still waiting carries a batch failure ([3c54a81](https://github.com/IbbyLabs/XRDB/commit/3c54a819d469fee09b6ad4fdbf050c38e4e6ca3f))

## [3.119.7](https://github.com/IbbyLabs/XRDB/compare/v3.119.6...v3.119.7) (2026-10-04)


### Fixed

* **ratelimit:** give a sweep a true quarter of the queue on slow sources ([66b97cd](https://github.com/IbbyLabs/XRDB/commit/66b97cd3608321e000dfe1b75412470b0590d0a4))

## [3.119.6](https://github.com/IbbyLabs/XRDB/compare/v3.119.5...v3.119.6) (2026-10-04)


### Fixed

* **ratings:** remember empties on renders with no content type ([59c85dd](https://github.com/IbbyLabs/XRDB/commit/59c85dd2d921e564378495e7aefdda10f73b4881))

## [3.119.5](https://github.com/IbbyLabs/XRDB/compare/v3.119.4...v3.119.5) (2026-10-04)


### Fixed

* **ratings:** log whether an empty answer was remembered ([6948a60](https://github.com/IbbyLabs/XRDB/commit/6948a608d10bedc82d34b5a11f19510fe030976c))

## [3.119.4](https://github.com/IbbyLabs/XRDB/compare/v3.119.3...v3.119.4) (2026-10-04)


### Fixed

* **provider:** give wikidata, anilist and mal a 4s queue ceiling ([5d53b72](https://github.com/IbbyLabs/XRDB/commit/5d53b72608bfe3aecb4dac0b8a3898d8dc78cbe5))

## [3.119.3](https://github.com/IbbyLabs/XRDB/compare/v3.119.2...v3.119.3) (2026-10-04)


### Fixed

* **logging:** name the pacer branch and warn on source errors ([4ee9299](https://github.com/IbbyLabs/XRDB/commit/4ee929925ff302d61b863a9abfed8bc64a6f39fb))

## [3.119.2](https://github.com/IbbyLabs/XRDB/compare/v3.119.1...v3.119.2) (2026-10-03)


### Fixed

* **configurator:** stop autosave retrying a refused profile save ([7f0dcec](https://github.com/IbbyLabs/XRDB/commit/7f0dcec826b88ca030fc950a11e8843995a02900))


### Performance

* **ratings:** read Filmweb scores from its rating endpoint ([5f4fcf3](https://github.com/IbbyLabs/XRDB/commit/5f4fcf3bda22817ac44ee86031d524f8fda17994))

## [3.119.1](https://github.com/IbbyLabs/XRDB/compare/v3.119.0...v3.119.1) (2026-09-27)


### Fixed

* **ratings:** draw the PMDB badge mark as its wordmark ([9822339](https://github.com/IbbyLabs/XRDB/commit/9822339707e435a6bc2bc392661a2fc6ea77688c))

## [3.119.0](https://github.com/IbbyLabs/XRDB/compare/v3.118.1...v3.119.0) (2026-09-27)


### Added

* **provider:** add PMDB community ratings ([ae62e32](https://github.com/IbbyLabs/XRDB/commit/ae62e325324552e8c5e553210ff46cc86b84a2b3))


### Fixed

* **ratings:** leave the thin-vote mark off by default and describe it as a dash ([2e072b9](https://github.com/IbbyLabs/XRDB/commit/2e072b906c50b58abe231019ca359719fdeb76cf))

## [3.118.1](https://github.com/IbbyLabs/XRDB/compare/v3.118.0...v3.118.1) (2026-09-27)


### Fixed

* **simkl:** simplify client id handling ([f664ca9](https://github.com/IbbyLabs/XRDB/commit/f664ca9f7a102e8efa1fea12e5d3f009dafaa69b))

## [3.118.0](https://github.com/IbbyLabs/XRDB/compare/v3.117.0...v3.118.0) (2026-09-26)


### Added

* **provider:** configurable rotation across a key list ([c24c019](https://github.com/IbbyLabs/XRDB/commit/c24c01963926af11365825db81e0ec588bc30ca7))


### Fixed

* **provider:** keep the key ring cursor in range after a key list shrinks ([1f7573f](https://github.com/IbbyLabs/XRDB/commit/1f7573f2051ca59f196d6776f288dff564278267))

## [3.117.0](https://github.com/IbbyLabs/XRDB/compare/v3.116.2...v3.117.0) (2026-09-25)


### Added

* **provider:** keep MDBList's per-second band for interactive callers ([ae2b345](https://github.com/IbbyLabs/XRDB/commit/ae2b34530b8368a57ed7c57abeeac91ed6c357d9))


### Fixed

* **provider:** bound only named sweeps in MDBList's per-second band ([c69fee5](https://github.com/IbbyLabs/XRDB/commit/c69fee509c95408dbc7b8423826772cffbac0976))

## [3.116.2](https://github.com/IbbyLabs/XRDB/compare/v3.116.1...v3.116.2) (2026-09-24)


### Fixed

* **server:** derive the ETag from the served bytes (FR-219) ([fb923a3](https://github.com/IbbyLabs/XRDB/commit/fb923a38381d83a828591f755f8184cdf0fe2cff))

## [3.116.1](https://github.com/IbbyLabs/XRDB/compare/v3.116.0...v3.116.1) (2026-09-23)


### Fixed

* **provider:** skip MDBList and OMDb for episode-shaped ids ([588561e](https://github.com/IbbyLabs/XRDB/commit/588561ecd114ca7197cb4adf83a0598926e4af7b))

## [3.116.0](https://github.com/IbbyLabs/XRDB/compare/v3.115.3...v3.116.0) (2026-09-20)


### Added

* open the configurator preview on an upcoming title ([5c53cb5](https://github.com/IbbyLabs/XRDB/commit/5c53cb5e46942fc03ed3065b0755af576c785c44))
* **provider:** let a waiting caller take a sweep's paced slot ([0e24c61](https://github.com/IbbyLabs/XRDB/commit/0e24c61ccab21fbe183c280b23e65b6e74b7cd8a))
* **provider:** report a credential counted at an assumed allowance ([fa595b4](https://github.com/IbbyLabs/XRDB/commit/fa595b4d14f83c9a171ef0b580faa9c933c4cf2e))


### Fixed

* **compose:** bound the ratings stage to the queue window (BUG-291) ([126ceab](https://github.com/IbbyLabs/XRDB/commit/126ceab731681ef5d223b28bf1a3888dde93791d))
* **provider:** bound MDBList's wait for headers and retry a stall once ([4d47c82](https://github.com/IbbyLabs/XRDB/commit/4d47c82c1a9a5f5a2bf236ae072f4b23b3ee9a6e))
* **provider:** drop the Wikidata label's denominator (BUG-288) ([4482a2d](https://github.com/IbbyLabs/XRDB/commit/4482a2dd395fdac5c06bc00587879f5e9efa0af3))


### Documentation

* **provider:** say what the header-timeout check does not tell you ([6ee41bc](https://github.com/IbbyLabs/XRDB/commit/6ee41bc6d914576ac2e3a9c28e2b807d6b55e366))
* record the Provider country fix under 3.115.2 ([e8e6add](https://github.com/IbbyLabs/XRDB/commit/e8e6add62e10a65e88825f920713be30b82cd262))

## [3.115.3](https://github.com/IbbyLabs/XRDB/compare/v3.115.2...v3.115.3) (2026-09-15)


### Fixed

* **web:** let the preview actions size to their labels on phones ([8a6000a](https://github.com/IbbyLabs/XRDB/commit/8a6000a88f284e0eb2ade4db61e1f7bf9d36478c))

## [3.115.2](https://github.com/IbbyLabs/XRDB/compare/v3.115.1...v3.115.2) (2026-09-14)


### Fixed

* **provider:** ask Cinemeta about the series for an episode id ([727f1eb](https://github.com/IbbyLabs/XRDB/commit/727f1ebbcce976bf673b080a0c966d4439be6cea))
* **provider:** pace Wikidata at three seconds, not one ([aeac6c8](https://github.com/IbbyLabs/XRDB/commit/aeac6c83fea2fe0c367d8c614580eec2590e1935))
* **web:** show Provider country with the release badge ([9bc8e71](https://github.com/IbbyLabs/XRDB/commit/9bc8e718c80b6ed0c97dfa5faba026970661e03b))

## [3.115.1](https://github.com/IbbyLabs/XRDB/compare/v3.115.0...v3.115.1) (2026-09-12)


### Fixed

* **web:** keep the preview actions on one row on phones and repair the browser suite ([78824dd](https://github.com/IbbyLabs/XRDB/commit/78824dde9a9e879a748c79d2b2bfee1d86eabe92))

## [3.115.0](https://github.com/IbbyLabs/XRDB/compare/v3.114.0...v3.115.0) (2026-09-12)


### Added

* **web:** grey the Top rated control when the instance reports the feature off ([dd969dd](https://github.com/IbbyLabs/XRDB/commit/dd969dd0bf1dac559a96467915c41af75a8143a8))

## [3.114.0](https://github.com/IbbyLabs/XRDB/compare/v3.113.0...v3.114.0) (2026-09-12)


### Added

* **provider:** count answers with a status nothing classifies on the admin sources surface ([8e04142](https://github.com/IbbyLabs/XRDB/commit/8e0414209e36b12d216b8e64334b88b6c2cd20ca))

## [3.113.0](https://github.com/IbbyLabs/XRDB/compare/v3.112.2...v3.113.0) (2026-09-12)


### Added

* **compose:** FR-210 rotate the score movement file at its bound ([8860eb5](https://github.com/IbbyLabs/XRDB/commit/8860eb5093ed0d901fa50fc797e9647b5a7ae632))
* **compose:** mark where score-movement recording restarted ([de5d176](https://github.com/IbbyLabs/XRDB/commit/de5d176cc25f2b4411fd4663c58c1b4c93301b07))
* **server:** FR-210 report the recorder's written and dropped counts ([1306eb4](https://github.com/IbbyLabs/XRDB/commit/1306eb4451059fe9f62e894a3fed02ab280d3232))
* **server:** report process memory and what is held in it every minute ([f98724d](https://github.com/IbbyLabs/XRDB/commit/f98724dd3154fa8405aae74f70d329431a9e8f81))

## [3.112.2](https://github.com/IbbyLabs/XRDB/compare/v3.112.1...v3.112.2) (2026-09-09)


### Fixed

* **web:** point six rating logos at the files that actually ship ([#436](https://github.com/IbbyLabs/XRDB/issues/436)) ([b5d147a](https://github.com/IbbyLabs/XRDB/commit/b5d147a42ab6a0f3ebf8ae2f269f36d379579635))

## [3.112.1](https://github.com/IbbyLabs/XRDB/compare/v3.112.0...v3.112.1) (2026-09-08)


### Fixed

* **web:** show the public-instance card on our own host only ([b1efc20](https://github.com/IbbyLabs/XRDB/commit/b1efc201ce07f15843b1eae75d51ede3e24c86e2))

## [3.112.0](https://github.com/IbbyLabs/XRDB/compare/v3.111.0...v3.112.0) (2026-09-08)


### Added

* **web:** point new users at the ElfHosted public instance ([8e7ac18](https://github.com/IbbyLabs/XRDB/commit/8e7ac18db3c3bbdf800a90c0fb9a4d68d64494b5))

## [3.111.0](https://github.com/IbbyLabs/XRDB/compare/v3.110.0...v3.111.0) (2026-09-08)


### Added

* **profile:** optional postgres backend for the profile store ([#430](https://github.com/IbbyLabs/XRDB/issues/430)) ([15b154c](https://github.com/IbbyLabs/XRDB/commit/15b154c30b512d463747b4d54f4f3dbf5779c0a7))
* **provider:** reach a source at a different base URL ([#429](https://github.com/IbbyLabs/XRDB/issues/429)) ([e08f494](https://github.com/IbbyLabs/XRDB/commit/e08f494883b9965ab01ff3704c1d271cdf6c642d))


### Documentation

* **context:** base URL overrides and the Postgres profile store ([ebb5bdf](https://github.com/IbbyLabs/XRDB/commit/ebb5bdfb373335d11f62044cc9b04d5dc0f49ca3))

## [3.110.0](https://github.com/IbbyLabs/XRDB/compare/v3.109.0...v3.110.0) (2026-09-07)


### Added

* **web:** FR-214 reorder sources in per-type pickers ([9ed3ef0](https://github.com/IbbyLabs/XRDB/commit/9ed3ef048775428a15b76806d251b83e8b6c4822))

## [3.109.0](https://github.com/IbbyLabs/XRDB/compare/v3.108.2...v3.109.0) (2026-09-07)


### Added

* **provider:** give trakt its own 5s queue ceiling ([89222b4](https://github.com/IbbyLabs/XRDB/commit/89222b478f6e819a11cde42b60315bee50dfc315))


### Documentation

* **provider:** state the trakt queue ceiling as arithmetic, not one window's rate ([94e3c84](https://github.com/IbbyLabs/XRDB/commit/94e3c84fc7a810725b0264e119bae6f650566509))

## [3.108.2](https://github.com/IbbyLabs/XRDB/compare/v3.108.1...v3.108.2) (2026-09-06)


### Fixed

* **provider:** FR-186 hold the sweep reserve against the whole key ring ([e57aa8e](https://github.com/IbbyLabs/XRDB/commit/e57aa8eb499fda265ce5e1a0a3bf741405f60a09))


### Documentation

* **context:** FR-186 the sweep reserve covers the whole key ring ([931b86b](https://github.com/IbbyLabs/XRDB/commit/931b86b6539784b2d973d1059bcc47443c8b90f8))

## [3.108.1](https://github.com/IbbyLabs/XRDB/compare/v3.108.0...v3.108.1) (2026-09-05)


### Fixed

* **compose:** BUG-286 place an episode in a series' only season ([b48b5ef](https://github.com/IbbyLabs/XRDB/commit/b48b5ef6eff411b53993d72ea3352e94abff84c4))
* **compose:** BUG-286 treat a TMDB 404 as an episode absence ([6780cbf](https://github.com/IbbyLabs/XRDB/commit/6780cbffeba514797c1358840eab177fd8031deb))


### Documentation

* **compose:** BUG-286 say the season fallback costs two requests ([92e121e](https://github.com/IbbyLabs/XRDB/commit/92e121e033701ee3d974bcc73df0b9b56c38a777))
* **context:** BUG-286 and BUG-287 episode artwork answers ([5835e71](https://github.com/IbbyLabs/XRDB/commit/5835e71127e55185dcb2bfafbc9b7c270e208c4e))
* **context:** BUG-286 say where an unplaceable episode lands ([90e4126](https://github.com/IbbyLabs/XRDB/commit/90e4126d68e4f0855b5e537a6954de2bad267a18))

## [3.108.0](https://github.com/IbbyLabs/XRDB/compare/v3.107.1...v3.108.0) (2026-09-04)


### Added

* **compose:** FR-210 record how far a score moves over a known interval ([b948486](https://github.com/IbbyLabs/XRDB/commit/b9484861d9f7b79240c09d2c56347fde80609f40))
* **config:** FR-210 record score movement only when asked ([a56bb8a](https://github.com/IbbyLabs/XRDB/commit/a56bb8a17967b4f02922df6fa26ddedca7c1a140))


### Changed

* **compose:** let the recorder own whether it records ([809f0dc](https://github.com/IbbyLabs/XRDB/commit/809f0dce5d97489bd6a67159bf3c12062d3e06c1))

## [3.107.1](https://github.com/IbbyLabs/XRDB/compare/v3.107.0...v3.107.1) (2026-09-04)


### Fixed

* **compose:** BUG-286 place a seasonless sole anime entry in season one ([fede03b](https://github.com/IbbyLabs/XRDB/commit/fede03b99e72b5c6f197a9fd6171a437574cab49))
* **compose:** BUG-286 place an episode from a stated TMDB season ([7638dd3](https://github.com/IbbyLabs/XRDB/commit/7638dd3f00ea58e0e3cdb9494ef67f2256500d7b))

## [3.107.0](https://github.com/IbbyLabs/XRDB/compare/v3.106.2...v3.107.0) (2026-09-04)


### Added

* **compose:** say why an anime season slot was left alone ([adb08b9](https://github.com/IbbyLabs/XRDB/commit/adb08b90e069ab79bf02d3a46d57e5380f8f224f))


### Fixed

* **compose:** BUG-287 fall back to the series artwork for an episode id ([5efa8ce](https://github.com/IbbyLabs/XRDB/commit/5efa8ce874fc62aa200f54449e49a45c54df73e6))

## [3.106.2](https://github.com/IbbyLabs/XRDB/compare/v3.106.1...v3.106.2) (2026-09-04)


### Fixed

* **imageconfig:** re-render for the BUG-285 badge scale ([960a774](https://github.com/IbbyLabs/XRDB/commit/960a774df1937d5f17e0c36c551e37d1dd69e136))

## [3.106.1](https://github.com/IbbyLabs/XRDB/compare/v3.106.0...v3.106.1) (2026-09-04)


### Fixed

* **compose:** BUG-285 scale the rating strip and bar from the frame too ([2dccc34](https://github.com/IbbyLabs/XRDB/commit/2dccc340e0ac41613914476377fbe3b2255c4883))
* **mal:** classify a per-title gateway error by its body, not our clock ([1b80c28](https://github.com/IbbyLabs/XRDB/commit/1b80c28f51867eae741a024f55526a01aff73d72))
* **mal:** complete a Jikan base URL that names the API root ([f005c41](https://github.com/IbbyLabs/XRDB/commit/f005c41ba8f9c699ab1ee7fa650f8f54afe4436e))
* **server:** say when the status panel is off and why ([4f69cad](https://github.com/IbbyLabs/XRDB/commit/4f69cad18d4dc03126e75ff2b819815ff00fee29))
* **server:** say which condition switched an optional subsystem off ([23c9949](https://github.com/IbbyLabs/XRDB/commit/23c9949ace71eae2a00391efe9f04cb124531f6f))

## [3.106.0](https://github.com/IbbyLabs/XRDB/compare/v3.105.0...v3.106.0) (2026-09-04)


### Added

* **animemap:** map an aired anime season onto its TMDB season ([ec77e49](https://github.com/IbbyLabs/XRDB/commit/ec77e49d1c9aa621506336c725cbf05e718b3154))
* **animemap:** resolve an anime id sitting in a season position ([9905d64](https://github.com/IbbyLabs/XRDB/commit/9905d6473c4ea8a3fff25748bbecabc0e1288a9d))
* **compose:** report which rating badges any source can still serve ([270b813](https://github.com/IbbyLabs/XRDB/commit/270b81398d36c0ce9e14949def6b31754786f5cb))
* **compose:** serve a held-out source from the ratings cache ([d0aecb2](https://github.com/IbbyLabs/XRDB/commit/d0aecb2307a6b15e91f777e7e8b54f33324483cb))
* **mdblist:** answer from the second host when the first is unreachable ([3465fc5](https://github.com/IbbyLabs/XRDB/commit/3465fc5d4b40d66d26eca10c3e32cf445bb8e719))
* **profile:** FR-208 remember the title a profile was previewing ([8087324](https://github.com/IbbyLabs/XRDB/commit/8087324714412068d3e317033acd2bef30be1ce0))
* **server:** keep a public panel naming what a render cannot reach ([4d853dd](https://github.com/IbbyLabs/XRDB/commit/4d853dd0482cb40054afefceb25c8aa294087c07))


### Fixed

* **animemap:** require the series key a recovery is checked against ([a77a845](https://github.com/IbbyLabs/XRDB/commit/a77a84592d087023289f84db17ade6ef578c4378))
* **compose:** BUG-284 convert an anime id sitting in the season slot ([0cf7e1c](https://github.com/IbbyLabs/XRDB/commit/0cf7e1c014489242ffe725dab923527a345d2fef))
* **compose:** BUG-284 keep the episode on a kitsu episode id ([81271da](https://github.com/IbbyLabs/XRDB/commit/81271da45d516bfc34e08100251281c7eab248dd))
* **compose:** BUG-285 scale badges from the frame that arrived ([41bacf9](https://github.com/IbbyLabs/XRDB/commit/41bacf9acc6ef4a11aa33380dc06556ac5834994))
* **compose:** FR-209 stop marking a source that was held out ([41f8083](https://github.com/IbbyLabs/XRDB/commit/41f8083e8875e2a7107406f4443b0f2c677e334f))
* **provider:** read a source as failing between its holds, not only inside them ([174427a](https://github.com/IbbyLabs/XRDB/commit/174427a41175f073874bc73dd6f12b5a2b78173e))
* **provider:** time a queue wait from before the pacer, not after it ([0047733](https://github.com/IbbyLabs/XRDB/commit/0047733fc8d005031b08c3501dcefdc974fb2cd8))
* **server:** count a degraded source by its hold, not its health flag ([9bdd29c](https://github.com/IbbyLabs/XRDB/commit/9bdd29cfdca35b2ffe8269f2bc77724844f80b27))
* **web:** capitalise a rating label's qualifier consistently ([f5e52ae](https://github.com/IbbyLabs/XRDB/commit/f5e52ae6e26d2bee5b65267d40b98d97adb6f370))


### Documentation

* **compose:** state the measured share of age-scaled ratings terms ([ea30c47](https://github.com/IbbyLabs/XRDB/commit/ea30c472591421c9a1b4714dfd8699cdf598a5b9))
* **context:** the second MDBList host and the public status channel ([ef901ca](https://github.com/IbbyLabs/XRDB/commit/ef901cad2aa5eeb517bd54e8e738736d213f71d2))

## [3.105.0](https://github.com/IbbyLabs/XRDB/compare/v3.104.0...v3.105.0) (2026-09-03)


### Added

* **provider:** expose the failure breaker's trip count ([2613abd](https://github.com/IbbyLabs/XRDB/commit/2613abd0334c419ce3ea13269d35ebf563ed257a))
* **server:** serve v2's two-segment episode thumbnail URL ([8aa6121](https://github.com/IbbyLabs/XRDB/commit/8aa6121d4ccb5dcf3d17ff814eb730d72d363be5))


### Fixed

* **compose:** BUG-282 drop an absolute anime episode number ([31cefbb](https://github.com/IbbyLabs/XRDB/commit/31cefbb646813a237cc9385486f5ac962b00ea7b))
* **provider:** let an empty answer reset the failure breaker ([89ae856](https://github.com/IbbyLabs/XRDB/commit/89ae856ee9606ff4af81d2401c52092c272ab3bf))

## [3.104.0](https://github.com/IbbyLabs/XRDB/compare/v3.103.0...v3.104.0) (2026-09-03)


### Added

* **artwork:** let a language's region choose the country's posters ([f1ed0b3](https://github.com/IbbyLabs/XRDB/commit/f1ed0b38df1840b6799d6790fe9c500d37dc5323))
* **compose:** remember a rating source's absence for a short term ([19cc825](https://github.com/IbbyLabs/XRDB/commit/19cc825ab1798f29443c9b1ead23f445ce462329))
* **ratelimit:** report a refusal body no quota phrase matches ([8b4ee8e](https://github.com/IbbyLabs/XRDB/commit/8b4ee8e2ed7a683761426cecf11cd7ce3f9e2a8c))
* **ring:** let the centre disc be made invisible ([b7f46d6](https://github.com/IbbyLabs/XRDB/commit/b7f46d6ea63c335f4b28002750a461908e0a11f0))
* **tmdb:** record the country asked for beside the one delivered ([c00c579](https://github.com/IbbyLabs/XRDB/commit/c00c579c564f494621a20c657fa61a701e717f74))


### Fixed

* **compose:** age a title by its release date, not just the year ([4d9f7cd](https://github.com/IbbyLabs/XRDB/commit/4d9f7cde38c9da6578556c7d14ff70d7f1856bdc))
* **compose:** BUG-282 an episode id's series part must name a title ([e96fde2](https://github.com/IbbyLabs/XRDB/commit/e96fde2045d2f2891ec443c7cf52f1a52d53bd2a))
* **compose:** BUG-283 ask series-level sources about the series id ([3dba33b](https://github.com/IbbyLabs/XRDB/commit/3dba33b4926e1bc1bdbf6be467b02486fffe4175))
* **compose:** fall back to the cache's own logger when load is given none ([df2fdd1](https://github.com/IbbyLabs/XRDB/commit/df2fdd15d7d8867bfe832a0d0c74aff9011466a8))
* **compose:** FR-201 scale the ratings term by the title's own year ([54f67bd](https://github.com/IbbyLabs/XRDB/commit/54f67bd0811063b733886fffa01f6bbe5c684c9d))
* **compose:** keep serving a cache hit before the degraded fallback ([bdbd5cc](https://github.com/IbbyLabs/XRDB/commit/bdbd5ccdcb0487d51b660d0e33458652de92d2fa))
* **compose:** record source health only when the source was asked ([b9badc6](https://github.com/IbbyLabs/XRDB/commit/b9badc67a8d3a7f60d0eaec30166b1908ff2a2d7))
* **config:** warn on a TTL variable nothing reads ([3e13a97](https://github.com/IbbyLabs/XRDB/commit/3e13a9756743acd20a2a858f5430781a8f63bc4a))
* **imageconfig:** bound ageRatingBorderWidth like the two controls it copies ([2c1814c](https://github.com/IbbyLabs/XRDB/commit/2c1814c22b90df2fc61a03b2b24a14168a12b237))
* **logging:** scope the JSON redactor's comment to what it reads ([167e50a](https://github.com/IbbyLabs/XRDB/commit/167e50a1ab2e32eb43e58da4b88ad8be87db8bc3))
* **provider:** keep the full release date from Kitsu and Cinemeta ([2ad182b](https://github.com/IbbyLabs/XRDB/commit/2ad182b71ae393daef643993c99bbaf461ff565c))
* **provider:** record an empty answer without marking the source healthy ([56a9b0d](https://github.com/IbbyLabs/XRDB/commit/56a9b0de1b64893d16c31eefb1a1227ac937bb23))
* **provider:** record the answered-for signal under an empty content type ([3c8de26](https://github.com/IbbyLabs/XRDB/commit/3c8de26b5c016f801d7b23ce0ee1d335b99680a3))
* **ratelimit:** give AlloCine a built-in pace ([09b92e4](https://github.com/IbbyLabs/XRDB/commit/09b92e464390e04ccac5c46485d18a5737ed69e5))
* **ratelimit:** redact credential-named fields from a logged refusal body ([8dfde76](https://github.com/IbbyLabs/XRDB/commit/8dfde76a9b7b16f70bcfd5132f5ef62d3b4e09f6))
* **ratelimit:** say when an env interval shadows the built-in one ([e65c7ef](https://github.com/IbbyLabs/XRDB/commit/e65c7ef7db0307e0a04e1d3e7e438c322c30dd38))
* **ratings:** take the refresh window from the entry's own term ([5364451](https://github.com/IbbyLabs/XRDB/commit/536445174daa27c051f980a0abcc95b66a8edc1b))
* **ratings:** warn on a configured source nothing answers for ([0eb47c1](https://github.com/IbbyLabs/XRDB/commit/0eb47c17f638a38590b97e6d30767bd33d2af77a))
* **server:** write the ratings snapshot before draining ([8a45c10](https://github.com/IbbyLabs/XRDB/commit/8a45c106ef0b4894c486b1608e66704d4de491df))
* **tmdb:** bound the country substitution line per country pair ([6fe5cd0](https://github.com/IbbyLabs/XRDB/commit/6fe5cd06bfcfb07a1e2317f63e2db558270cc701))


### Changed

* **compose:** drop ContributingProviders, which nothing reads ([599432a](https://github.com/IbbyLabs/XRDB/commit/599432a8fdcc537ed863c76c23d7b5b55eec82e3))


### Documentation

* **compose:** note that absences are evicted first at the cap ([cbab023](https://github.com/IbbyLabs/XRDB/commit/cbab02363c912bc0efb4246e2e8c29ba40df6de4))
* **config:** name what the bounds guard does not compare ([e0c0f2e](https://github.com/IbbyLabs/XRDB/commit/e0c0f2e2581658cf81b2bd6272f42eeb0584b9c6))
* **context:** say where a v2 rating source name is translated ([e0fc627](https://github.com/IbbyLabs/XRDB/commit/e0fc6277f1610cc8ffbede5b4f344dc109662b2d))

## [3.103.0](https://github.com/IbbyLabs/XRDB/compare/v3.102.0...v3.103.0) (2026-09-02)


### Added

* **logging:** name the caller class on the access log line ([9a08a1a](https://github.com/IbbyLabs/XRDB/commit/9a08a1aca1e7cfbef7abf9b94b22469134cc96a2))
* **profiles:** accept several keys per metered provider (FR-186) ([00fe066](https://github.com/IbbyLabs/XRDB/commit/00fe066f7bc3b44468558e449fcda0d7845e490a))


### Fixed

* **artwork:** use an episode's own still when named by IMDb id (BUG-279) ([fbe7ece](https://github.com/IbbyLabs/XRDB/commit/fbe7ece94f1be62c6eb74ce72ae79b66e2e745f2))
* **profiles:** bound the spent-key store and refuse a list that cannot rotate ([f47edf7](https://github.com/IbbyLabs/XRDB/commit/f47edf7ce27b0b3cd2e8640c2b672c7288cb8b13))
* **ratelimit:** keep a sweep's floor under the shared ceiling ([f3c6bf4](https://github.com/IbbyLabs/XRDB/commit/f3c6bf48a27bc39e59b1d71300c7c1775a10b3de))
* **ratelimit:** let a sweep wait one slot on a slowly paced source ([d6e8399](https://github.com/IbbyLabs/XRDB/commit/d6e839914720cca2fd6067a0a93f467f6795bd6f))
* **ratings:** discard remembered Wikidata answers (BUG-281) ([e55b7be](https://github.com/IbbyLabs/XRDB/commit/e55b7becc31ba50c72f7cb85872699d6e75747f2))
* **ratings:** keep Wikidata's display score for the badge (BUG-281) ([a039b38](https://github.com/IbbyLabs/XRDB/commit/a039b3831866d6eb5e0708555c7b35bb89126945))
* **ratings:** rate the episode on every badge in series mode (BUG-279) ([de78fdb](https://github.com/IbbyLabs/XRDB/commit/de78fdb3271f9501bc9eeab45bc92eac83622bee))
* **ratings:** take Wikidata's tomatometer, not its average (BUG-281) ([43f8892](https://github.com/IbbyLabs/XRDB/commit/43f889278dd47909be2f1cb17240136e2c7d2fbf))


### Performance

* **profiles:** keep the spent-key sweep off the render path ([0d04500](https://github.com/IbbyLabs/XRDB/commit/0d04500bb54b1236f1bf83c4daff05b009f75cd6))


### Documentation

* **provider:** note NewTMDBAt is a test seam ([c377e4f](https://github.com/IbbyLabs/XRDB/commit/c377e4f857fa2820ba5c14ef45603ba83ccb5f5d))
* **ratelimit:** a held-out source gives an empty badge, not a late one ([dacaf3d](https://github.com/IbbyLabs/XRDB/commit/dacaf3d485b6d95968a98bbf1b68268c0c0593d0))
* **ratings:** name what two unqualified Wikidata scores resolve to ([d47b4b7](https://github.com/IbbyLabs/XRDB/commit/d47b4b74ed8c005147be424b0799612cdb4aa668))

## [3.102.0](https://github.com/IbbyLabs/XRDB/compare/v3.101.0...v3.102.0) (2026-09-01)


### Added

* **cache:** set a render TTL per artwork surface (FR-202) ([a9fc104](https://github.com/IbbyLabs/XRDB/commit/a9fc10437e5a1853a3d8b3d05042383249a58eee))
* **providers:** rotate to the next key when a daily allowance is spent (FR-186) ([916bc02](https://github.com/IbbyLabs/XRDB/commit/916bc023a59be33f4bfddc0afeea6b5c88052397))
* **ratings:** colour the empty rating ring placeholder (FR-206) ([e8407de](https://github.com/IbbyLabs/XRDB/commit/e8407de29adaaf4e5d75e131ed8233c8a96d91ef))
* **ratings:** keep an older title's ratings for longer (FR-201) ([a205c14](https://github.com/IbbyLabs/XRDB/commit/a205c142770d396398012e26c52943150f924f6c))


### Fixed

* **badges:** rule only the badge a placeholder filled (FR-205) ([1e90f19](https://github.com/IbbyLabs/XRDB/commit/1e90f199790bafaedb97c17c844efae31d58e5ee))
* **configurator:** declare the empty ring colour on the config type ([c2aa4fa](https://github.com/IbbyLabs/XRDB/commit/c2aa4faea857b44c2a148922e5415926d3bfdb7a))
* **ratings:** exempt the source ids a rating carries ([c588f8a](https://github.com/IbbyLabs/XRDB/commit/c588f8af8d338d3a66ae182248eac5588a5e4140))
* **ratings:** let a catalogue sweep yield the source queue ([17e036f](https://github.com/IbbyLabs/XRDB/commit/17e036f98b08177c3bce4404e7f2ba2c05712a48))
* **ratings:** log a refresh that did not answer ([ab43a65](https://github.com/IbbyLabs/XRDB/commit/ab43a65699e2def2671c010c74c636b511e36509))
* **render:** accept the v2 query parameters live clients still send ([cb8c067](https://github.com/IbbyLabs/XRDB/commit/cb8c067ec695bc6dccc987f158d1bec6cd5929ab))


### Documentation

* **ratings:** describe source pacing as an interval, not a concurrency limit ([310fa58](https://github.com/IbbyLabs/XRDB/commit/310fa58d8aa8f192ed1bc5b150f53b3ccedd68b0))
* **ratings:** say the age rule compares years, not dates ([8424f32](https://github.com/IbbyLabs/XRDB/commit/8424f32490272e205d25d077f4fd18bedf93d8ae))

## [3.101.0](https://github.com/IbbyLabs/XRDB/compare/v3.100.0...v3.101.0) (2026-09-01)


### Added

* **badges:** a hatched N/A placeholder style (FR-205) ([97b4bc7](https://github.com/IbbyLabs/XRDB/commit/97b4bc7f35638e27d0baa81a69c1896b8be135bf))
* **badges:** genre labels in other languages (FR-149) ([bc73dfb](https://github.com/IbbyLabs/XRDB/commit/bc73dfb653750effb2536598938b5e7b96516945))
* **badges:** give the digital date while in cinemas (FR-189) ([0f2ba84](https://github.com/IbbyLabs/XRDB/commit/0f2ba8418c7e04b1bfcd7411802b397f3d0c7d54))
* **badges:** placeholders for a title with nothing to show (FR-204) ([d54022c](https://github.com/IbbyLabs/XRDB/commit/d54022ce8dc6474d610ac96ff1c8241da4fa793d))
* **badges:** show the next release date on an unreleased title (FR-189) ([d31c7e6](https://github.com/IbbyLabs/XRDB/commit/d31c7e6e449714119bf144b1b0ed04f1764817a7))
* **badges:** the contributed awards and wordmarks (FR-149) ([a03c69a](https://github.com/IbbyLabs/XRDB/commit/a03c69aab6305a47db73b3ce58812c88487f983c))
* **cache:** take the render TTL from the rating sources alone (FR-202) ([02dd74c](https://github.com/IbbyLabs/XRDB/commit/02dd74c8e7ccdd6a8d47ed9ad1a21ea48b07c434))
* **config:** XRDB_DEFAULT_PROFILE styles bare requests (FR-199) ([1b2c62c](https://github.com/IbbyLabs/XRDB/commit/1b2c62c6a071db01122098afe776cf03777c490c))
* **limits:** price the render cap by surface (FR-179) ([a5e6c9f](https://github.com/IbbyLabs/XRDB/commit/a5e6c9f7f71e5d301689235560cf8122e1e720c1))
* **logging:** name the surface on a cap refusal (FR-179) ([e9c3444](https://github.com/IbbyLabs/XRDB/commit/e9c3444977f48f7bc3829ac3eb84f727c3dfe466))
* **mdblist:** hold sweeps off a share of the allowance (FR-186) ([10bcead](https://github.com/IbbyLabs/XRDB/commit/10bcead58d3a48a424c168ecca23e2c6eb0cce7b))
* **providers:** per-source request intervals (FR-192, FR-177) ([3a09c56](https://github.com/IbbyLabs/XRDB/commit/3a09c5619a38f7cb3d11e643622069938e436e94))
* **providers:** reach one source through a proxy (FR-190) ([be17cd5](https://github.com/IbbyLabs/XRDB/commit/be17cd5dd0d133b67d5c0a0c99a7304959795d58))
* **ratings:** a refresher for the Certified Fresh file (FR-158, FR-161) ([3619f74](https://github.com/IbbyLabs/XRDB/commit/3619f745dbd776fafc541ca12ee53f1d67917d33))
* **ratings:** let a native-scale score drop its denominator (FR-198) ([7a36fc6](https://github.com/IbbyLabs/XRDB/commit/7a36fc62d8fddb80ab002d50c12942cc63c57fed))
* **ratings:** make the aggregate bar's thickness configurable (FR-203) ([a42e8aa](https://github.com/IbbyLabs/XRDB/commit/a42e8aac49459d0932f29afb46493b92eb7d7996))
* **ratings:** read Certified Fresh from a dataset (FR-158, FR-161) ([98d8d25](https://github.com/IbbyLabs/XRDB/commit/98d8d25c5fb49b196d06988e8fecb96e48959408))
* **ratings:** refresh a remembered answer before it expires (FR-201) ([4577ec8](https://github.com/IbbyLabs/XRDB/commit/4577ec826c2c145ef017862a4c4b2574c93f1d48))
* **ratings:** seed the Certified Fresh file (FR-158, FR-161) ([6b02d8a](https://github.com/IbbyLabs/XRDB/commit/6b02d8a792f7e7fdd0950b3bb6d70df1feabf532))
* **ratings:** Wikidata for Rotten Tomatoes and Metacritic (FR-187) ([c5b8523](https://github.com/IbbyLabs/XRDB/commit/c5b85235992e688b057bb84f32eaeaea8b3caf57))
* **server:** accept language= alongside lang= on a render URL (FR-191) ([17ae951](https://github.com/IbbyLabs/XRDB/commit/17ae9517d50811f9eac4d5d200c0943a0d49a1ac))
* **server:** let a render URL override the profile language (FR-191) ([85d3263](https://github.com/IbbyLabs/XRDB/commit/85d3263991e74ff27f82ac70a793fcf4cf950aa7))
* **tmdb:** prefer artwork published for the render's country (FR-197) ([42c137a](https://github.com/IbbyLabs/XRDB/commit/42c137a92b7c4c31187deebbfa88a4527ed62329))


### Fixed

* **artwork:** use MAL's own image for an unmapped mal id (BUG-278) ([9f13578](https://github.com/IbbyLabs/XRDB/commit/9f13578780f21a2f88a56ce2f90c43a8dd21f462))
* **badges:** draw the content kind the caller named ([25079cc](https://github.com/IbbyLabs/XRDB/commit/25079cc72a6cd310ba27b9b164861ddd8f77ab42))
* **badges:** give the age badge a glass branch (FR-154) ([5f5744d](https://github.com/IbbyLabs/XRDB/commit/5f5744d197e450ef521f5326ee8267095252f4dc))
* **badges:** give the quality badges the genre glass ([0ed3e22](https://github.com/IbbyLabs/XRDB/commit/0ed3e223f6ffc5ad4ef2c59cf08073473093bdc8))
* **badges:** keep a contributor's label beside the short form (FR-149) ([a3fb14c](https://github.com/IbbyLabs/XRDB/commit/a3fb14c0c56029d7528d29a60b3645fbab42c133))
* **badges:** no placeholder that is also a genre label (FR-205) ([e552d19](https://github.com/IbbyLabs/XRDB/commit/e552d197274e591abbbe23093f5984b2feda7acc))
* **badges:** restore the accents in a Portuguese note (FR-149) ([d061253](https://github.com/IbbyLabs/XRDB/commit/d061253554b57c7513bb0364164ec7271be71f1d))
* **configurator:** gate the score colours on their own readers (BUG-280) ([f9fa2b0](https://github.com/IbbyLabs/XRDB/commit/f9fa2b00a61c29de61f253514ca10aa4e1db2bcf))
* **configurator:** keep the genre family list uppercase (FR-149) ([66e38b6](https://github.com/IbbyLabs/XRDB/commit/66e38b621fb5ae619d27814294741d08f405989c))
* **configurator:** let the ring reach the score stops field (BUG-280) ([f8890b0](https://github.com/IbbyLabs/XRDB/commit/f8890b0d80010d6039109852fca8f809bdba0d5b))
* **imdb:** wait for the refresh scheduler before a test's directory goes ([b8157d9](https://github.com/IbbyLabs/XRDB/commit/b8157d9983c8332244fbefb736f0571d2a891faa))
* **mdblist:** hold sweeps off before the rate floor engages (FR-186) ([081f2bb](https://github.com/IbbyLabs/XRDB/commit/081f2bba51b6e4493315c8d1dd5328ac1d238d83))
* **mdblist:** name the sweep reserve so it stops colliding (FR-186) ([16bd601](https://github.com/IbbyLabs/XRDB/commit/16bd601fa3ff1de48066a7d0aa860e79ac699692))
* **product-context:** publish templated variable names ([1a9d4b1](https://github.com/IbbyLabs/XRDB/commit/1a9d4b18c36f9210459821c1df77f1130e221043))
* **tmdb:** resolve an episode id to the series it belongs to (BUG-279) ([554d9cf](https://github.com/IbbyLabs/XRDB/commit/554d9cfa469d473ff4204ada49beac4666f18f5b))
* **wikidata:** identify and pace the client (FR-187) ([8cc2132](https://github.com/IbbyLabs/XRDB/commit/8cc2132c9610270ff33fabd483c50e74d89d94d0))


### Changed

* **providers:** hold the running version outside one source's file ([6d7e044](https://github.com/IbbyLabs/XRDB/commit/6d7e044891988b51337a5d0361e6369389017155))


### Documentation

* **cache:** the per-surface count and delete (FR-184) ([81f479c](https://github.com/IbbyLabs/XRDB/commit/81f479c00c89d088b9d8bf1d443391bf91b11666))

## [3.100.0](https://github.com/IbbyLabs/XRDB/compare/v3.99.0...v3.100.0) (2026-08-31)


### Added

* **configurator:** label the largest render size Largest ([7ff624a](https://github.com/IbbyLabs/XRDB/commit/7ff624a624b2fd88eb64c4ec552571137eabd494))
* **ratings:** widen the aggregate bar offset range (FR-203) ([ae9dd75](https://github.com/IbbyLabs/XRDB/commit/ae9dd7514d4706f9004b05cffa675acfa07fe37c))
* **server:** require an admin key on every admin route ([ca9fa42](https://github.com/IbbyLabs/XRDB/commit/ca9fa42732280a2f1942cdf821a97f31d42487d0))
* **tmdb:** decode the artwork country and count discarded regions ([0971276](https://github.com/IbbyLabs/XRDB/commit/0971276fff4ef1a66b12785f905c058bd3dcdd4e))


### Fixed

* **configurator:** offer the small render size ([e902b58](https://github.com/IbbyLabs/XRDB/commit/e902b58721dcbc28c5eb0561e458c341b4e9c16c))
* **server:** refuse admin routes when no admin key is configured ([bf47d29](https://github.com/IbbyLabs/XRDB/commit/bf47d290c018327336c511b582ebd8487286a9ec))


### Documentation

* **configurator:** describe ALWAYS_SEND only where it is defined ([13d712e](https://github.com/IbbyLabs/XRDB/commit/13d712e1eeb676f05f218ececfed9ce295b81b1a))

## [3.99.0](https://github.com/IbbyLabs/XRDB/compare/v3.98.1...v3.99.0) (2026-08-30)


### Added

* **mdblist:** flag a refusal that spends the daily allowance ([d54b2cc](https://github.com/IbbyLabs/XRDB/commit/d54b2cc2dbb25ed1af6a84e5c1e127fdfa8222ee))


### Fixed

* **compose:** cap 4K and Large renders to the source resolution ([91f9a2a](https://github.com/IbbyLabs/XRDB/commit/91f9a2a57a36d3ff754c8805db56701a406a2e2b))
* **compose:** use a tagged switch on the media type ([d094f5b](https://github.com/IbbyLabs/XRDB/commit/d094f5be8f660f44ffe98df43d5af45d05d00134))
* **configurator:** default the render size to small ([f96be2c](https://github.com/IbbyLabs/XRDB/commit/f96be2cafa61e72abcd5ca647b06389c6d6aa576))
* **configurator:** stop sending size explicitly now the defaults agree ([1e4ac98](https://github.com/IbbyLabs/XRDB/commit/1e4ac9888c11964b907360ef62615952209b52f4))


### Documentation

* **ratings:** give the measured sources-per-title and when it was counted ([f84c9d8](https://github.com/IbbyLabs/XRDB/commit/f84c9d8882aad9f2bec4143889e7c0b590cb708d))

## [3.98.1](https://github.com/IbbyLabs/XRDB/compare/v3.98.0...v3.98.1) (2026-08-26)


### Fixed

* **server:** gate the profile list behind the admin key ([137cbab](https://github.com/IbbyLabs/XRDB/commit/137cbab8003b4105537efca8b9e963e165f0736c))

## [3.98.0](https://github.com/IbbyLabs/XRDB/compare/v3.97.0...v3.98.0) (2026-08-26)


### Added

* **compose:** log the render size on the timing line ([f65332b](https://github.com/IbbyLabs/XRDB/commit/f65332b1ab4b50ad8cc20a84dac90450e9020af1))
* **server:** serve the config defaults the configurator should start from ([ffc081a](https://github.com/IbbyLabs/XRDB/commit/ffc081a05b9f11cc5b3fc3da74c1b15a46b939fe))


### Changed

* **provider:** take the cooldown hold set from TreatedAsBulk ([f5839bb](https://github.com/IbbyLabs/XRDB/commit/f5839bb1320d8026abfbce704debc04d81cc761a))


### Documentation

* **logging:** say which credentials the query redactor is guarding ([e50da20](https://github.com/IbbyLabs/XRDB/commit/e50da20900c8f2a2f3c271f01162210f7377f2d6))
* **provider:** say an unidentified caller is held to a sweep's limits ([3a6e86c](https://github.com/IbbyLabs/XRDB/commit/3a6e86c9e11b6385e9bbf9121d46000b17732625))
* **server:** say the configurator does not read the defaults endpoint yet ([e07f4c8](https://github.com/IbbyLabs/XRDB/commit/e07f4c8fef7c3b227f2d8437d5e8491cd4e4aa33))

## [3.97.0](https://github.com/IbbyLabs/XRDB/compare/v3.96.0...v3.97.0) (2026-08-25)


### Added

* **compose:** record the caller class on a completed render ([829ca12](https://github.com/IbbyLabs/XRDB/commit/829ca1293deeb72461b3c50e83defc920652f05c))
* **server:** report what the render budget was holding on a shed line ([19d7848](https://github.com/IbbyLabs/XRDB/commit/19d7848035ae5c97132e50b5635c1f77cb8f81e8))


### Fixed

* **server:** log the render weight on a shed line (BUG-275) ([8b21942](https://github.com/IbbyLabs/XRDB/commit/8b21942fe9981594dd2b1ce6fd9714533dedf58d))
* **server:** price renders by surface as well as size (BUG-275) ([5bf39b0](https://github.com/IbbyLabs/XRDB/commit/5bf39b0b3f3afddf8b746971d73fb56b171bfbc5))
* **startup:** name only the sources no keyed provider covers ([be154a7](https://github.com/IbbyLabs/XRDB/commit/be154a7bf75901ead822a3b75363718512f430b9))


### Performance

* **configurator:** preload the preview poster on a first visit ([0e84a31](https://github.com/IbbyLabs/XRDB/commit/0e84a316129bf344c4119d080804a21567cf7010))


### Documentation

* **server:** say what the occupancy figure can miss ([be585ad](https://github.com/IbbyLabs/XRDB/commit/be585ad0d9ddebf6104494cc6dda93f2ccca4746))

## [3.96.0](https://github.com/IbbyLabs/XRDB/compare/v3.95.4...v3.96.0) (2026-08-23)


### Added

* **compose:** give the info line's age rating its own switch (BUG-273) ([53016af](https://github.com/IbbyLabs/XRDB/commit/53016af0316570eebf2c2882ff1bff2b3ffeda77))

## [3.95.4](https://github.com/IbbyLabs/XRDB/compare/v3.95.3...v3.95.4) (2026-08-23)


### Fixed

* **admin:** report an environment-supplied provider key as set (BUG-272) ([8e1a171](https://github.com/IbbyLabs/XRDB/commit/8e1a1713a81982f753f547096efb4467c0aed77e))
* **compose:** draw the info line without the age rating badge (BUG-271) ([9dcf588](https://github.com/IbbyLabs/XRDB/commit/9dcf5882f216c73d27ca100418071c7754125574))

## [3.95.3](https://github.com/IbbyLabs/XRDB/compare/v3.95.2...v3.95.3) (2026-08-23)


### Fixed

* **tmdb:** resolve a bare id held under both kinds (BUG-270) ([f9b507c](https://github.com/IbbyLabs/XRDB/commit/f9b507ce25b6b23cb4946cc5296304efa7dfd4c7))


### Documentation

* **setup:** add an Authelia and auth-proxy bypass guide ([8e687ed](https://github.com/IbbyLabs/XRDB/commit/8e687ed1418cdeeba35f204e431ac77c5c285c99))
* **setup:** cover AIOMetadata's poster cache on a self-hosted domain ([1e203da](https://github.com/IbbyLabs/XRDB/commit/1e203da93246b230175daaeac8f55c505117c557))
* **setup:** require two_factor on the Authelia admin rule ([8a2def5](https://github.com/IbbyLabs/XRDB/commit/8a2def50fc312149b5b23c37e851bbcd1ce1fca3))

## [3.95.2](https://github.com/IbbyLabs/XRDB/compare/v3.95.1...v3.95.2) (2026-08-23)


### Fixed

* **ratings:** hold enough remembered answers to cover a catalogue ([f0de8f6](https://github.com/IbbyLabs/XRDB/commit/f0de8f697b70b3383aa02c64978551a0211b147d))


### Documentation

* **product-context:** say what a poster does when a title has no id ([aee864c](https://github.com/IbbyLabs/XRDB/commit/aee864c51e914cac21878f925f7dbe0e4dd3ac62))
* **product-context:** say when a self-hosted XRDB needs to be reachable ([8f959a4](https://github.com/IbbyLabs/XRDB/commit/8f959a47093a91e93ecc07afa4914006d8796d98))
* **product-context:** stop naming a port XRDB may not be listening on ([d9889c9](https://github.com/IbbyLabs/XRDB/commit/d9889c9b112fa0007d655f9d42e0da5d97eeca2f))
* **ratings:** say what the cache cap and the default TTL actually bind ([be647c0](https://github.com/IbbyLabs/XRDB/commit/be647c038031c6dd2c7d9d8fb008ffdbc4fb8648))
* **variables:** say how large the ratings cache can get and what will not cap it ([0f556df](https://github.com/IbbyLabs/XRDB/commit/0f556df6bda447641248e4f5ce9529068bf64e23))

## [3.95.1](https://github.com/IbbyLabs/XRDB/compare/v3.95.0...v3.95.1) (2026-08-23)


### Fixed

* **compose:** hold an unidentified caller out of a source's daily reserve ([5c58013](https://github.com/IbbyLabs/XRDB/commit/5c5801388574023fb5dcd71c7433d45cf4eb4201))
* **compose:** serve a placeholder for adult-flagged titles (BUG-260) ([570a069](https://github.com/IbbyLabs/XRDB/commit/570a069a5049099c80fb3dd50a34dc96da254078))
* **health:** cool an unidentified caller off with the sweeps ([54b9849](https://github.com/IbbyLabs/XRDB/commit/54b984922a0ebb621c2320d7c2c6b2161aed247e))
* **ratelimit:** pace Trakt under the rate that earns a refusal ([b5534a2](https://github.com/IbbyLabs/XRDB/commit/b5534a208352abfb0ed682e0304ebb56a52c4503))
* **server:** queue and shed an unidentified caller as a sweep ([4fa34dd](https://github.com/IbbyLabs/XRDB/commit/4fa34dded0145255a9da4ddb23554c4b6779e8f9))


### Documentation

* **env:** document the Trakt minimum interval setting ([71bf98b](https://github.com/IbbyLabs/XRDB/commit/71bf98b5e1c5bf2b16906b0154900ca12424b5cd))
* **server:** mark the render cap as the site a class rule must skip ([96e871c](https://github.com/IbbyLabs/XRDB/commit/96e871c71cee70770eccc4c79446940667de5203))

## [3.95.0](https://github.com/IbbyLabs/XRDB/compare/v3.94.1...v3.95.0) (2026-08-22)


### Added

* **logging:** count a caller that sent no user agent separately ([a57605e](https://github.com/IbbyLabs/XRDB/commit/a57605e862d3b1b33f32c85d403d39ffd17ac70a))
* **logging:** name the caller class on a shed render (FR-196) ([573c479](https://github.com/IbbyLabs/XRDB/commit/573c4792fc2890363a9bc14cfee3575b20f92e0b))
* **logging:** name the caller's agent where a cooldown opens ([bda271e](https://github.com/IbbyLabs/XRDB/commit/bda271ee60d754fb59230f3239dbd0703e6d67da))
* **logging:** say how far over budget a governor refusal was ([f2e8716](https://github.com/IbbyLabs/XRDB/commit/f2e87169945b7814c64aca97ed5cb1706135911f))


### Fixed

* **ci:** drop attribution trailers from dev build Discord posts ([d2f8686](https://github.com/IbbyLabs/XRDB/commit/d2f86867c823d38178d39073c652d4ad9041bb4b))
* **ci:** match the attribution scan pattern in the dev build strip ([eb2b3cc](https://github.com/IbbyLabs/XRDB/commit/eb2b3ccc81c77eb8ef5a767c1779d5b8f2c3d501))
* **configurator:** ask for the password when a recent profile needs one (BUG-268) ([9b5f91d](https://github.com/IbbyLabs/XRDB/commit/9b5f91d96577b4d3699a450b2d365e074b913212))
* **configurator:** keep the loaded profile across a page reload (BUG-267) ([bc12176](https://github.com/IbbyLabs/XRDB/commit/bc121763461a535d47f1701fe09ae852d366b04b))
* **logging:** record 499 when a caller abandons a render (BUG-265) ([1ae2394](https://github.com/IbbyLabs/XRDB/commit/1ae239479dda5338e8e4c0cc90582b42a1b04163))
* **profiles:** skip a re-imported profile that also collides on its alias (BUG-266) ([71824b8](https://github.com/IbbyLabs/XRDB/commit/71824b834803a22d807ee42d7b5f709cd21d24ac))

## [3.94.1](https://github.com/IbbyLabs/XRDB/compare/v3.94.0...v3.94.1) (2026-08-21)


### Fixed

* **render:** exempt a recognised sweep from the caller cap (BUG-263) ([fc52bbd](https://github.com/IbbyLabs/XRDB/commit/fc52bbdaac641b6e030e93c6a165941c531f760c))

## [3.94.0](https://github.com/IbbyLabs/XRDB/compare/v3.93.1...v3.94.0) (2026-08-21)


### Added

* **logging:** name the caller class on a cap refusal (FR-195) ([738b70a](https://github.com/IbbyLabs/XRDB/commit/738b70ac8afebea6524b8b77e2f13cb2e6f44faa))
* **render:** report the source image a render drew (FR-194) ([debfb8b](https://github.com/IbbyLabs/XRDB/commit/debfb8b9d39abc0dead24461f49f580dcd7d5986))

## [3.93.1](https://github.com/IbbyLabs/XRDB/compare/v3.93.0...v3.93.1) (2026-08-21)


### Fixed

* **render:** bump renderVersion to clear stale artwork (BUG-262) ([fb9359e](https://github.com/IbbyLabs/XRDB/commit/fb9359e462053ce4cb8b0c775e27597995fa1389))
* **render:** give an over-cap caller the normal queue ceiling (BUG-261) ([9caa8d8](https://github.com/IbbyLabs/XRDB/commit/9caa8d88b9224951a9a830c79b0e8d66667f779c))

## [3.93.0](https://github.com/IbbyLabs/XRDB/compare/v3.92.0...v3.93.0) (2026-08-21)


### Added

* **logging:** name the artwork language a render resolved ([aaa7c5a](https://github.com/IbbyLabs/XRDB/commit/aaa7c5a389b757a0a008a8ffdfb4a5cf279ff47c))
* **logging:** name which ceiling turned a shed render away ([01981cc](https://github.com/IbbyLabs/XRDB/commit/01981ccf5c4401c821492382636c0ca373e3e493))
* **metrics:** cross route with status in the snapshot ([6578731](https://github.com/IbbyLabs/XRDB/commit/6578731be4a811f4b449c8c77f4cd4e5fd67d366))


### Fixed

* **compose:** pass an id's own kind to the artwork fetch (BUG-260) ([2dd2893](https://github.com/IbbyLabs/XRDB/commit/2dd2893b1393be298d1af132337ac749a56ae025))
* **logging:** name the gate and caller class on hold-out transitions ([497516d](https://github.com/IbbyLabs/XRDB/commit/497516d9f3d706b24ab95f58cf1a721f4fb03dca))
* **logging:** say which artwork step failed, not always the metadata ([1d37677](https://github.com/IbbyLabs/XRDB/commit/1d37677a646b83865da5b7484d1acb4bcfcdf9f5))
* **server:** key a bare TMDB id's render by the requested kind (BUG-259) ([4660c15](https://github.com/IbbyLabs/XRDB/commit/4660c154c510087146388bc3b493afb7749ade38))
* **server:** record a capped caller's refusal in metrics ([b6300a8](https://github.com/IbbyLabs/XRDB/commit/b6300a89d383965fdf553c40fb8b8850eea21250))
* **tmdb:** try the other kind when a bare id's record has no artwork (BUG-258) ([ac74dd6](https://github.com/IbbyLabs/XRDB/commit/ac74dd650ac324bcee1182c58aa07b945874296f))

## [3.92.0](https://github.com/IbbyLabs/XRDB/compare/v3.91.0...v3.92.0) (2026-08-20)


### Added

* **logging:** carry the render queue wait on the access line ([68f6507](https://github.com/IbbyLabs/XRDB/commit/68f650798e2fe8a3afbea89c1a8badb0246df5e9))


### Fixed

* **ci:** keep angle brackets that are not blockquote markers ([b1aed1c](https://github.com/IbbyLabs/XRDB/commit/b1aed1c2429ada38ea0287428e8d0f9fd471fad2))
* **logging:** omit the queue wait when the request never queued ([154912f](https://github.com/IbbyLabs/XRDB/commit/154912f2e36a8d2167f9289f04ade26a57b06b89))
* **logging:** omit the render queue wait when nothing queued ([ee7a93a](https://github.com/IbbyLabs/XRDB/commit/ee7a93aa7518e5cd27554bad639a7483157dc87e))

## [3.91.0](https://github.com/IbbyLabs/XRDB/compare/v3.90.0...v3.91.0) (2026-08-18)


### Added

* **logging:** report the render queue wait bounds at startup ([07a87e9](https://github.com/IbbyLabs/XRDB/commit/07a87e93ee7da76607f0bc0fcc2a0ffefb9de6bd))


### Fixed

* **ci:** keep a wrapped commit body in one bullet ([0291acd](https://github.com/IbbyLabs/XRDB/commit/0291acd0189a3aa956b98fa31496987fd7d4ab88))
* **compose:** strip the type prefix before providers (BUG-257) ([75f5443](https://github.com/IbbyLabs/XRDB/commit/75f5443305a45c1fb6608add3c16b045a2841f98))

## [3.90.0](https://github.com/IbbyLabs/XRDB/compare/v3.89.2...v3.90.0) (2026-08-18)


### Added

* **render:** add a shorter queue wait for a bursting caller ([140028b](https://github.com/IbbyLabs/XRDB/commit/140028bcb2c4357a0fbd430d8dafc358ebf2f0b5))
* **stremio:** say where the addon's badges appear (FR-193) ([76fdddf](https://github.com/IbbyLabs/XRDB/commit/76fdddf66e704b394c13ef95720ee7b4f81fe3bf))


### Fixed

* **ci:** escape commit text in the dev build notification ([93bc2a2](https://github.com/IbbyLabs/XRDB/commit/93bc2a2f688539fe63a714924d64bdc0378c0317))
* **ci:** escape the dev build body once, in the payload builder ([f5cd5ac](https://github.com/IbbyLabs/XRDB/commit/f5cd5acacb3485c6db883592208d99166eb2cd97))
* **ci:** keep underscores in release notes instead of deleting them ([6306aa2](https://github.com/IbbyLabs/XRDB/commit/6306aa293bebb524758c146e6db87f5bdf231572))
* **cinemeta:** ask the endpoint the content type names (BUG-256) ([aec34a5](https://github.com/IbbyLabs/XRDB/commit/aec34a531ae05fc8e96c1c81a3087df61c3db63e))
* **stremio:** describe what the addon serves (FR-193) ([5238dee](https://github.com/IbbyLabs/XRDB/commit/5238dee91140f24b1f161276af80558699b52596))
* **stremio:** serve the full upstream meta, not artwork alone (FR-193) ([74b85c4](https://github.com/IbbyLabs/XRDB/commit/74b85c47ecd8e7de99abcd397cc94e9dc11e9e95))

## [3.89.2](https://github.com/IbbyLabs/XRDB/compare/v3.89.1...v3.89.2) (2026-08-16)


### Fixed

* **imdb:** read the top-rated rank live, not from cache (BUG-253) ([8e0d939](https://github.com/IbbyLabs/XRDB/commit/8e0d93910200a2d982a0a60f3539692dba523f43))

## [3.89.1](https://github.com/IbbyLabs/XRDB/compare/v3.89.0...v3.89.1) (2026-08-15)


### Fixed

* **imdb:** build the top-rated ranking off the request that triggered it ([e1b77de](https://github.com/IbbyLabs/XRDB/commit/e1b77debdd118f249dc6459013cba7ff636af1f7))

## [3.89.0](https://github.com/IbbyLabs/XRDB/compare/v3.88.2...v3.89.0) (2026-08-15)


### Added

* **healthz:** report which optional features the process enabled ([0d8273f](https://github.com/IbbyLabs/XRDB/commit/0d8273fdc68002e923c046f8e28dfc2529bd7bf1))


### Fixed

* **governor:** name the clamped budget rate apart from the band ([1c03b95](https://github.com/IbbyLabs/XRDB/commit/1c03b95628845e142ed77b10dd7d4fb037063fdf))

## [3.88.2](https://github.com/IbbyLabs/XRDB/compare/v3.88.1...v3.88.2) (2026-08-15)


### Fixed

* **cache:** carry the shed mark in the entry header so it survives a restart ([2a54e63](https://github.com/IbbyLabs/XRDB/commit/2a54e632ae3720c890bdd74ab0d34a50bc2b1671))
* **cache:** index at startup without enforcing the volume bounds ([14d17bf](https://github.com/IbbyLabs/XRDB/commit/14d17bf93ac250148373d6911b7ed4ff4c3590e8))
* **cache:** keep the startup pass out of the term estimate and name it in the log ([7fac7a6](https://github.com/IbbyLabs/XRDB/commit/7fac7a6a84fa2031f2153f1d89bc2692d9bd33ef))
* **cache:** name the sweep counts by when they are sampled ([d35c50c](https://github.com/IbbyLabs/XRDB/commit/d35c50c91ccef880070c4609b9e80469408e3512))
* **cache:** shed a sweep's large renders before anything else ([486f0de](https://github.com/IbbyLabs/XRDB/commit/486f0dedbed2d3eddf26a62d9938d25636b0dde0))

## [3.88.1](https://github.com/IbbyLabs/XRDB/compare/v3.88.0...v3.88.1) (2026-08-15)


### Fixed

* **cache:** evict never-read entries before ones people came back to ([7b99110](https://github.com/IbbyLabs/XRDB/commit/7b991102eb754b9f550f4339754438d578b527f3))
* **cache:** keep the index entry of a write that lands during a sweep ([a26fe37](https://github.com/IbbyLabs/XRDB/commit/a26fe370ba1cd0089893ff74665a2fe60c8ef4af))
* **cache:** order eviction by when an entry was last read, not whether ([3f77395](https://github.com/IbbyLabs/XRDB/commit/3f77395f7b4ad9fadf03b41f1fc8902891774ba2))


### Documentation

* **cache:** describe the eviction order the comparator implements ([e07e4a0](https://github.com/IbbyLabs/XRDB/commit/e07e4a08a8071093a4d86f1fccb57d74b331415a))

## [3.88.0](https://github.com/IbbyLabs/XRDB/compare/v3.87.0...v3.88.0) (2026-08-15)


### Added

* **cache:** attribute the sweep time to its phases ([b707e4d](https://github.com/IbbyLabs/XRDB/commit/b707e4d358dee7dcda3ea47b699fcc656b831e5b))
* **cache:** report the term entries are actually getting ([fdedb8d](https://github.com/IbbyLabs/XRDB/commit/fdedb8d9a6b711a13f04ecaa7befdcfce2e5d9a2))


### Fixed

* **anime:** move the Jikan default off the instance that is closing ([ef0e792](https://github.com/IbbyLabs/XRDB/commit/ef0e792920f974e402303c51c8bdb8c32342bc87))
* **cache:** constrain the cold-cache test to linux ([2075e54](https://github.com/IbbyLabs/XRDB/commit/2075e5469c9ee49bf404e396bf869c0783cf81d2))
* **cache:** derive the effective term from recent sweeps, not the latest ([3662e2f](https://github.com/IbbyLabs/XRDB/commit/3662e2fb9a0d53ac7293ae97e38c8b24beae22da))
* **cache:** drop index keys the sweep finds no file for ([044610a](https://github.com/IbbyLabs/XRDB/commit/044610a6afe20b0e18afed13cab60d80e8f7657c))
* **cache:** report the effective term from four sweeps, and say how many ([f30ea26](https://github.com/IbbyLabs/XRDB/commit/f30ea26dc3b3c7e8c8d4efecba099fc17b69c65e))


### Performance

* **cache:** hold entry expiry in memory so a sweep opens nothing ([7e2523f](https://github.com/IbbyLabs/XRDB/commit/7e2523f4341a9531d10359e2b4fcf48553143df6))

## [3.87.0](https://github.com/IbbyLabs/XRDB/compare/v3.86.0...v3.87.0) (2026-08-14)


### Added

* **cache:** report how long a sweep took ([84f1e88](https://github.com/IbbyLabs/XRDB/commit/84f1e88d79f5c6464a79fe46e5e1c584b92d7732))

## [3.86.0](https://github.com/IbbyLabs/XRDB/compare/v3.85.0...v3.86.0) (2026-08-14)


### Added

* **logging:** report a sample of render phase timings at info ([397f6f7](https://github.com/IbbyLabs/XRDB/commit/397f6f793a568a4bd1b89170163b7fa8b3362889))


### Fixed

* **logging:** draw the timing sample at random rather than every nth ([bc9d7c6](https://github.com/IbbyLabs/XRDB/commit/bc9d7c68a935a04a2ada92b78cfbaca5791a7663))


### Performance

* **quality:** stop a render waiting out an addon scrape ([6b83f3c](https://github.com/IbbyLabs/XRDB/commit/6b83f3ca7cb95d50b6b9f54a0c5a1de72f2579cd))
* **render:** make a catalogue sweep yield to interactive traffic ([4d7e051](https://github.com/IbbyLabs/XRDB/commit/4d7e051386711ba2726cc062879007779175a88c))

## [3.85.0](https://github.com/IbbyLabs/XRDB/compare/v3.84.0...v3.85.0) (2026-08-14)


### Added

* **health:** count renders that lost a rating, per gate ([d5cf7dd](https://github.com/IbbyLabs/XRDB/commit/d5cf7ddfb3a3284db1a2e4809254cb61bd2cd67c))


### Fixed

* **mdblist:** size the budget burst from the unspent surplus ([28150d9](https://github.com/IbbyLabs/XRDB/commit/28150d9acab53a063bb61ce0f98237217cf580b1))


### Documentation

* **health:** say staleServes counts rescues, not losses ([5a496d2](https://github.com/IbbyLabs/XRDB/commit/5a496d24e3fa575e4b9ecc10949d1208ee741c60))

## [3.84.0](https://github.com/IbbyLabs/XRDB/compare/v3.83.0...v3.84.0) (2026-08-12)


### Added

* **ratings:** hide a score backed by too few votes (FR-178) ([80f1780](https://github.com/IbbyLabs/XRDB/commit/80f178032df707c6ef36c67dc30df702e9752ffd))


### Fixed

* **ratings:** carry AlloCine and Filmweb rating counts (BUG-249) ([1a594f2](https://github.com/IbbyLabs/XRDB/commit/1a594f204741bee0e4e8cb4c71a180e4a7744693))
* **ratings:** carry MAL and AniList vote counts (BUG-249) ([d55260f](https://github.com/IbbyLabs/XRDB/commit/d55260f83e68d25af1ec9de765a93b1a8321f431))
* **ratings:** carry the IMDb vote count from OMDb (FR-178) ([05c433c](https://github.com/IbbyLabs/XRDB/commit/05c433caf7cd25f038246c57f970e604ced0e413))
* **ratings:** carry Trakt and SIMKL vote counts (FR-178) ([7d71b8e](https://github.com/IbbyLabs/XRDB/commit/7d71b8eae8713e0c3509cb8c79f8df9bc42e3984))
* **ratings:** mark a withheld score apart from a failed one (FR-178) ([4688dcd](https://github.com/IbbyLabs/XRDB/commit/4688dcd581ea4391b8c860465ff06840927253eb))


### Documentation

* **product-context:** describe the thin-rating threshold (FR-178) ([cb32971](https://github.com/IbbyLabs/XRDB/commit/cb3297198b5b09a2ceca78a6a6d14e1635f7f0fc))

## [3.83.0](https://github.com/IbbyLabs/XRDB/compare/v3.82.3...v3.83.0) (2026-08-12)


### Added

* **anime:** draw a title that only has a Kitsu id (FR-182) ([15a7536](https://github.com/IbbyLabs/XRDB/commit/15a75360715b91ce35da357da9b96bd5f228c04e))


### Fixed

* **anime:** try Kitsu artwork for a Kitsu-only title (FR-182) ([ed37d05](https://github.com/IbbyLabs/XRDB/commit/ed37d05e6cae8434c8047a2c8500fb529e6c8bfa))

## [3.82.3](https://github.com/IbbyLabs/XRDB/compare/v3.82.2...v3.82.3) (2026-08-12)


### Fixed

* **ratings:** say whose key a hold-out spent on every gate ([34dbe60](https://github.com/IbbyLabs/XRDB/commit/34dbe60794aebf83d097c2a59b8c85281a0868e4))

## [3.82.2](https://github.com/IbbyLabs/XRDB/compare/v3.82.1...v3.82.2) (2026-08-12)


### Fixed

* **tmdb:** render a bare id that turns out to be a series (BUG-265) ([454a7ff](https://github.com/IbbyLabs/XRDB/commit/454a7ff4ac49007b6e78e1c4538d5fad2720c26f))

## [3.82.1](https://github.com/IbbyLabs/XRDB/compare/v3.82.0...v3.82.1) (2026-08-12)


### Fixed

* **ratings:** mark the crossing hour only when the crossing is seen ([2064ddc](https://github.com/IbbyLabs/XRDB/commit/2064ddc64878457cfb8a7905dfc0859bb1e743c3))

## [3.82.0](https://github.com/IbbyLabs/XRDB/compare/v3.81.0...v3.82.0) (2026-08-12)


### Added

* **ratings:** keep a fortnight of daily allowance totals ([453b8b2](https://github.com/IbbyLabs/XRDB/commit/453b8b28bf7e71678b8fb2588ac698323a94e9fe))
* **ratings:** record when a day crosses its allowance thresholds ([68bb443](https://github.com/IbbyLabs/XRDB/commit/68bb44320b0f37c01cccc6f4c597b78a5170710e))


### Fixed

* **ratings:** let a media type show no ratings (BUG-247) ([6afac2f](https://github.com/IbbyLabs/XRDB/commit/6afac2ff20e8e55f4b56846a401c1082976a9a11))
* **release:** keep every section in the Discord announcement ([96dc1cd](https://github.com/IbbyLabs/XRDB/commit/96dc1cdeb9813674794f001ea98216f5d5aaa7f7))

## [3.81.0](https://github.com/IbbyLabs/XRDB/compare/v3.80.0...v3.81.0) (2026-08-12)


### Added

* **genre:** let a genre family use a chosen colour ([58f695c](https://github.com/IbbyLabs/XRDB/commit/58f695c6bb36f37c9314cd6e8df0d71583566ae1))


### Fixed

* **genre:** cover the family colour key in the effect guard (FR-181) ([7e2f1dc](https://github.com/IbbyLabs/XRDB/commit/7e2f1dc71e44ff9daaea7b2bfba145561a7feb9f))
* **ratings:** report the allowance from every spend, not the bulk gate ([079d051](https://github.com/IbbyLabs/XRDB/commit/079d051837f6c30a533cf2c986d426e68cc3e68d))


### Performance

* **ratings:** build the allowance fields only when logging ([9812803](https://github.com/IbbyLabs/XRDB/commit/9812803d9b20ff2494c432caf264487dce70cb20))


### Changed

* **server:** drop the unread degraded-sources header ([a0dd038](https://github.com/IbbyLabs/XRDB/commit/a0dd038561829595bbd1bf6b87535fa07d1d21b9))

## [3.80.0](https://github.com/IbbyLabs/XRDB/compare/v3.79.0...v3.80.0) (2026-08-11)


### Added

* **ratings:** report what is left of a daily allowance on a clock ([5b8de6b](https://github.com/IbbyLabs/XRDB/commit/5b8de6bc9909d0f90eb7afbdd7e9103a8a8c9e0f))


### Fixed

* **ratings:** say what a hold-out did, not what it might have ([2426012](https://github.com/IbbyLabs/XRDB/commit/24260128614af61f1aecf2f5b475045d64edf0b7))


### Documentation

* **ratings:** name both routes that leave the remembered store empty ([c7c1b7c](https://github.com/IbbyLabs/XRDB/commit/c7c1b7c4b57f4d070b0780830f17f950086a2834))

## [3.79.0](https://github.com/IbbyLabs/XRDB/compare/v3.78.0...v3.79.0) (2026-08-11)


### Added

* **badges:** add the badge drop shadow switch (FR-168) ([6273d7c](https://github.com/IbbyLabs/XRDB/commit/6273d7c16bf0779c876d2552c496f717aedc045a))
* **badges:** let the drop shadow be turned off (FR-168) ([a9d575b](https://github.com/IbbyLabs/XRDB/commit/a9d575be40f0fa214f98c0283d229e95c8772c23))
* **configurator:** add the badge drop shadow switch (FR-168) ([4ec15e1](https://github.com/IbbyLabs/XRDB/commit/4ec15e130ca42f97687717cc440b4fd53d4b013c))


### Fixed

* **anime:** reduce a prefixed id to the bare one the API takes (BUG-244) ([a3d8439](https://github.com/IbbyLabs/XRDB/commit/a3d843935f8ca3cd45fb040874a64f17e886cc19))


### Documentation

* **anime:** say what a skipped lookup actually costs (BUG-244) ([e3e3606](https://github.com/IbbyLabs/XRDB/commit/e3e36069f2c51bbdddbc0618488471e1e879dfcb))

## [3.78.0](https://github.com/IbbyLabs/XRDB/compare/v3.77.0...v3.78.0) (2026-08-11)


### Added

* **logs:** say where each render was answered from ([856e4f1](https://github.com/IbbyLabs/XRDB/commit/856e4f1c7b1e852f818a8d63747c5dc6004ef654))
* **ratings:** report what is left of a source's daily allowance (FR-180) ([5df56c4](https://github.com/IbbyLabs/XRDB/commit/5df56c4c0c200540466f41985c3f26abb31f10de))
* **ratings:** say on a hold-out which constraint set the rate (FR-180) ([5327217](https://github.com/IbbyLabs/XRDB/commit/53272173b7c748515c3118e518c1a084b48afe17))
* **ratings:** say whether a paced refusal carried an owner key (BUG-246) ([c00741c](https://github.com/IbbyLabs/XRDB/commit/c00741c8fff135a0b0e02b16d91eaa767002de67))


### Fixed

* **anime:** pick the endpoint from the id, not its type (BUG-244) ([199f95d](https://github.com/IbbyLabs/XRDB/commit/199f95d5db0b99eddadf08051d89cf0dc7f16bdc))
* **compose:** bound the whole artwork stage, not each fetch (BUG-242) ([00d3a6a](https://github.com/IbbyLabs/XRDB/commit/00d3a6ad4afa2fc6d3950d6143aa24bcb4ad845c))
* **compose:** hold the artwork stage inside the queue window (BUG-242) ([d8aee68](https://github.com/IbbyLabs/XRDB/commit/d8aee68333809caaf639eefd9fb19f1ba7a2bdd1))
* **ratings:** pace an owner-keyed call by the ceiling, not our quota (BUG-246) ([4f161f1](https://github.com/IbbyLabs/XRDB/commit/4f161f1287628545733c48d8ac13b35111d6670f))
* **ratings:** refuse a budget already too small to use (BUG-245) ([1f5186e](https://github.com/IbbyLabs/XRDB/commit/1f5186e890ed4c253bb5c77ee4702ff22c35f526))
* **ratings:** stop the pacer spending the call's own timeout (BUG-245) ([545550f](https://github.com/IbbyLabs/XRDB/commit/545550f34e91a643f4807a435f46ae7884078530))
* **server:** retry a placeholder we caused ourselves (BUG-243) ([5f58fe5](https://github.com/IbbyLabs/XRDB/commit/5f58fe5d52f48b91f4aaf7a35062bc1f813447e9))
* **server:** share a render between identical requests (BUG-241) ([923e07f](https://github.com/IbbyLabs/XRDB/commit/923e07f0f31140ffeb26ac846332d084f4a039dd))

## [3.77.0](https://github.com/IbbyLabs/XRDB/compare/v3.76.0...v3.77.0) (2026-08-09)


### Added

* **logs:** say what became of a held-out source ([4ad64d7](https://github.com/IbbyLabs/XRDB/commit/4ad64d7d45da484f87cd63b0177dd16474929158))


### Fixed

* **badges:** blur the drop shadow on every side (BUG-239) ([6bd1b2a](https://github.com/IbbyLabs/XRDB/commit/6bd1b2a7fb019fe918e542f6b4acfb587e7dd1d7))
* **compose:** resolve a bare TMDB id for per-type overrides (BUG-232) ([9c60ec3](https://github.com/IbbyLabs/XRDB/commit/9c60ec399b2adb1c5fd80e6244a1e1e874ed2a0d))
* **genre:** draw the family glyph on the clean and tile styles (BUG-238) ([dd91bed](https://github.com/IbbyLabs/XRDB/commit/dd91bede3301ec976f11ef99e4bbeb72dc567460))

## [3.76.0](https://github.com/IbbyLabs/XRDB/compare/v3.75.0...v3.76.0) (2026-08-09)


### Added

* **profiles:** land the save button on the register form (FR-171) ([9c859de](https://github.com/IbbyLabs/XRDB/commit/9c859de8ceacba1e5cd81a0e524648ef3fb4ae1e))
* **profiles:** reach save from the preview, name the ID path (FR-171) ([a1030de](https://github.com/IbbyLabs/XRDB/commit/a1030de5206eb6b1c77965e334deb0ea2bcf1c0b))
* **profiles:** sign in first, one username, no unused name (FR-171) ([e050268](https://github.com/IbbyLabs/XRDB/commit/e050268dd078261ad197df303c8be15c72dae1a5))
* **ratings:** let the unavailable mark be turned off (FR-174) ([3777583](https://github.com/IbbyLabs/XRDB/commit/377758317627010839d25bb8cbc5ed9105114304))
* **ratings:** pad every badge to the widest so they line up (FR-176) ([1bfb055](https://github.com/IbbyLabs/XRDB/commit/1bfb055628ee66bd57056aa6e092460a61e7585e))


### Fixed

* **logs:** a held-out source may still have a remembered badge (BUG-237) ([0494614](https://github.com/IbbyLabs/XRDB/commit/0494614ad8cba1efd02a0ff43aa9d09faf6e3e27))

## [3.75.0](https://github.com/IbbyLabs/XRDB/compare/v3.74.3...v3.75.0) (2026-08-09)


### Added

* **health:** log the decision not to count an error (BUG-236) ([3517678](https://github.com/IbbyLabs/XRDB/commit/351767843cf849579c90db54b41167c9be81b567))


### Fixed

* **health:** count only a classified fault against a source (BUG-236) ([f66d6fb](https://github.com/IbbyLabs/XRDB/commit/f66d6fbfa0becbe6cdcf7905ec7156e9fac9a120))
* **render:** turn the caller cap off by default (BUG-230) ([4ab8826](https://github.com/IbbyLabs/XRDB/commit/4ab8826743667ebef8a472f988861335aa03cefc))

## [3.74.3](https://github.com/IbbyLabs/XRDB/compare/v3.74.2...v3.74.3) (2026-08-09)


### Fixed

* **anime:** share one mapping lookup across sources (BUG-228) ([0dc0b05](https://github.com/IbbyLabs/XRDB/commit/0dc0b05aabb5ad4fd3da4a2aab0fee39fa0e1a79))
* **compose:** read the content kind from the front of the id (BUG-234) ([8a9a926](https://github.com/IbbyLabs/XRDB/commit/8a9a926f1e74a2af47c337faad16d0d6f81cd1a0))
* **mediux:** treat a per-title refusal as a miss (BUG-235) ([4f35bea](https://github.com/IbbyLabs/XRDB/commit/4f35bea30b38a0b29a250171028479ccd6408b9d))
* **profiles:** send the profile password when exporting (BUG-229) ([394b8a3](https://github.com/IbbyLabs/XRDB/commit/394b8a3a9d0e13808eca983543172fbee0f41a65))


### Performance

* **anime:** reclaim expired mapping entries before clearing ([8f4648b](https://github.com/IbbyLabs/XRDB/commit/8f4648b1d8df767c93db58ce9178f084a1804140))


### Documentation

* **compose:** say why a kind-less tmdb id has no kind (BUG-232) ([6228941](https://github.com/IbbyLabs/XRDB/commit/6228941deef2712ac6a48ae34e2659dd87935117))

## [3.74.2](https://github.com/IbbyLabs/XRDB/compare/v3.74.1...v3.74.2) (2026-08-09)


### Fixed

* **ratings:** ask title lookups for the series id (BUG-233) ([2640684](https://github.com/IbbyLabs/XRDB/commit/2640684d2ccbeedcb8429e1e86dc52489d3681bd))
* **ratings:** read an episode id as a series (BUG-231) ([03420d3](https://github.com/IbbyLabs/XRDB/commit/03420d34b1bd9d1d731f9265021fdd9c32fc60f4))
* **ratings:** stop counting a per-title miss as the source failing ([f20d8d0](https://github.com/IbbyLabs/XRDB/commit/f20d8d0b7859fe6d5d1685059249af97249f8379))

## [3.74.1](https://github.com/IbbyLabs/XRDB/compare/v3.74.0...v3.74.1) (2026-08-08)


### Fixed

* **artwork:** log the remembered poster swap ([9d8e7f4](https://github.com/IbbyLabs/XRDB/commit/9d8e7f407753f6bdd554a95e1a94e516723b9c57))
* **artwork:** pick the better of Kitsu's two poster files ([f886596](https://github.com/IbbyLabs/XRDB/commit/f886596ce0c400c9c8eaa4ee56199a146491c852))
* **ratings:** decide applicability before availability ([a64ea3e](https://github.com/IbbyLabs/XRDB/commit/a64ea3e3d69879331f941230cea2d2fca4c349f4))
* **ratings:** log the free supplier like every other ([9e1b42f](https://github.com/IbbyLabs/XRDB/commit/9e1b42f8aa0dea187c2de9b3acb3944be590c232))
* **ratings:** prefer the dedicated source over the aggregator ([e2601a6](https://github.com/IbbyLabs/XRDB/commit/e2601a651b8d4974b11c66ac24dfb8b6f2db9ffa))

## [3.74.0](https://github.com/IbbyLabs/XRDB/compare/v3.73.1...v3.74.0) (2026-08-08)


### Added

* **cache:** give a queue-held render a shorter window than the reserve ([f1a344b](https://github.com/IbbyLabs/XRDB/commit/f1a344befb3c8843e4fd8f41741174b706536d55))
* **configurator:** link self-hosting from the Install tab ([4dbfa20](https://github.com/IbbyLabs/XRDB/commit/4dbfa20ed10b52043822d025b22b0a003b552c33))
* **ratings:** time the queue wait and a shared fetch separately ([1b7aae5](https://github.com/IbbyLabs/XRDB/commit/1b7aae5947b0bd79cefb529fd340382b7ce8e3a6))
* **server:** add a per-caller render rate limiter ([caab23e](https://github.com/IbbyLabs/XRDB/commit/caab23eaff381a763ece6e277f2b6e2fecc40147))
* **server:** cap fresh renders per caller by profile and address ([201e99a](https://github.com/IbbyLabs/XRDB/commit/201e99ae51966ca6bac02f83d814bf85fddff5e4))


### Fixed

* **render:** copy the artwork metadata at the provider boundary ([2ddd0bc](https://github.com/IbbyLabs/XRDB/commit/2ddd0bcc580cf9485a5f79d69428eab2c696b324))
* **render:** give each render its own copy of the artwork metadata ([1b39cb7](https://github.com/IbbyLabs/XRDB/commit/1b39cb7238beda41de37af511260b598e05451c3))
* **server:** key the render cap on the address without its port ([c6051e9](https://github.com/IbbyLabs/XRDB/commit/c6051e9ff5aeaa6732e1ed259e73cdc1eafdc0ab))

## [3.73.1](https://github.com/IbbyLabs/XRDB/compare/v3.73.0...v3.73.1) (2026-08-08)


### Fixed

* **anime:** rank a shared IMDb id by entry type (BUG-222) ([2203388](https://github.com/IbbyLabs/XRDB/commit/2203388b1a45696cc3ffccdcfbc6c0553d4833a3))

## [3.73.0](https://github.com/IbbyLabs/XRDB/compare/v3.72.1...v3.73.0) (2026-08-08)


### Added

* **ratings:** log which Jikan instance is in use at startup ([a64ceb4](https://github.com/IbbyLabs/XRDB/commit/a64ceb4a419d9fc1eeeb0734b7c1c03f486f187b))


### Fixed

* **ratings:** only read an instant gateway refusal as a title fact ([f88bef8](https://github.com/IbbyLabs/XRDB/commit/f88bef81441937754199d3b4118cb33ff4fdba8b))

## [3.72.1](https://github.com/IbbyLabs/XRDB/compare/v3.72.0...v3.72.1) (2026-08-08)


### Fixed

* **ratings:** treat a per-title gateway refusal as a title fact ([c0f4ca4](https://github.com/IbbyLabs/XRDB/commit/c0f4ca40137bae5bef56ddff88526693e6e0170e))

## [3.72.0](https://github.com/IbbyLabs/XRDB/compare/v3.71.0...v3.72.0) (2026-08-08)


### Added

* **ratings:** log a gateway error from a source ([ad118f9](https://github.com/IbbyLabs/XRDB/commit/ad118f9bb52d294ad39882edaa19e67d3a058e08))

## [3.71.0](https://github.com/IbbyLabs/XRDB/compare/v3.70.0...v3.71.0) (2026-08-08)


### Added

* **cache:** cache renders whose only gap is a quota or pacing hold-out ([c296dd6](https://github.com/IbbyLabs/XRDB/commit/c296dd69cd5af7790ac56b143180bb93fbc14789))

## [3.70.0](https://github.com/IbbyLabs/XRDB/compare/v3.69.6...v3.70.0) (2026-08-08)


### Added

* **ratings:** log the pacer interval on a queue hold-out ([ba65ab0](https://github.com/IbbyLabs/XRDB/commit/ba65ab080cb3cdd950dbb36297eedf1b5f816ad2))

## [3.69.6](https://github.com/IbbyLabs/XRDB/compare/v3.69.5...v3.69.6) (2026-08-08)


### Fixed

* **ratings:** do not record our own queue refusals against a source ([dfcfef7](https://github.com/IbbyLabs/XRDB/commit/dfcfef7c1f8a81c4cefce9c64b04e117af3bf038))

## [3.69.5](https://github.com/IbbyLabs/XRDB/compare/v3.69.4...v3.69.5) (2026-08-08)


### Fixed

* **ratings:** refuse a budget queue wait the request cannot outlive ([7ac0c50](https://github.com/IbbyLabs/XRDB/commit/7ac0c50fb8a05c8e44601eaf3f6f3322697e24a1))

## [3.69.4](https://github.com/IbbyLabs/XRDB/compare/v3.69.3...v3.69.4) (2026-08-08)


### Fixed

* **ratings:** separate the failure breaker from a rate-limit cooldown ([5dacca6](https://github.com/IbbyLabs/XRDB/commit/5dacca66ba60c900adafa39acda67fd927d69154))

## [3.69.3](https://github.com/IbbyLabs/XRDB/compare/v3.69.2...v3.69.3) (2026-08-08)


### Fixed

* **ratings:** stop counting a remembered rating as a source answering ([7ec1ad3](https://github.com/IbbyLabs/XRDB/commit/7ec1ad30a8e9a093fcd8baf1b01edf1b8914a036))

## [3.69.2](https://github.com/IbbyLabs/XRDB/compare/v3.69.1...v3.69.2) (2026-08-08)


### Fixed

* **ratings:** name the gate that held a source out of a render ([0b3fb47](https://github.com/IbbyLabs/XRDB/commit/0b3fb4777fbf380f3c62ea02c876d1d95e71e25e))

## [3.69.1](https://github.com/IbbyLabs/XRDB/compare/v3.69.0...v3.69.1) (2026-08-08)


### Fixed

* **configurator:** ungate the shared outline controls (BUG-225) ([a4264a7](https://github.com/IbbyLabs/XRDB/commit/a4264a70fdc76600abd31a81c88f56b5b4d1c061))

## [3.69.0](https://github.com/IbbyLabs/XRDB/compare/v3.68.0...v3.69.0) (2026-08-08)


### Added

* **ci:** post release and dev-build notices as Components V2 panels ([8161b1c](https://github.com/IbbyLabs/XRDB/commit/8161b1c1205b52427fd5a62fc2f15d337b512bd1))


### Fixed

* **badges:** composite translucent badge fills instead of writing them ([59a9682](https://github.com/IbbyLabs/XRDB/commit/59a96820f25539a5fa1eb3b768e4404e6563496e))
* **badges:** fade out the tile drop shadow (BUG-224) ([8968185](https://github.com/IbbyLabs/XRDB/commit/89681852a90f9ce8806100f4937cdfd1a9607380))
* **badges:** fade the tile shadow to nothing at every alpha (BUG-224) ([4bcbbe5](https://github.com/IbbyLabs/XRDB/commit/4bcbbe5e5bc9dfa14625ea8b450e10d1914d2400))
* **badges:** keep the tile shadow weight even as tiles scale (BUG-224) ([8c6fa75](https://github.com/IbbyLabs/XRDB/commit/8c6fa75eedfa652d3c80f877d0f31335c9c32136))
* **ratings:** composite the rating badge plate over the poster ([cff6a6b](https://github.com/IbbyLabs/XRDB/commit/cff6a6b83b6e86b0e0be918d8fb435c6e69861fd))

## [3.68.0](https://github.com/IbbyLabs/XRDB/compare/v3.67.1...v3.68.0) (2026-08-06)


### Added

* **logging:** record a ratings source that answered at info ([1be863e](https://github.com/IbbyLabs/XRDB/commit/1be863ec0ceec775399c17f87d5f59365f0d419a))


### Fixed

* **imdb:** say whether the dataset refresh was scheduled (FR-167) ([2876bf1](https://github.com/IbbyLabs/XRDB/commit/2876bf19ba7444c8622c6adcab9c54a8bc16f123))

## [3.67.1](https://github.com/IbbyLabs/XRDB/compare/v3.67.0...v3.67.1) (2026-08-05)


### Performance

* **simkl:** move the id cache to its own SQLite store ([43cb986](https://github.com/IbbyLabs/XRDB/commit/43cb9862fcb2ed20eccafe1b47a7d4668ebd66f4))

## [3.67.0](https://github.com/IbbyLabs/XRDB/compare/v3.66.0...v3.67.0) (2026-08-05)


### Added

* **age-badge:** expose background, border and label styling (FR-164) ([d654068](https://github.com/IbbyLabs/XRDB/commit/d6540685bfdcd5821b7c64d080d3bd8109a5df13))
* **rating-badge:** add a bloom strength dial (FR-156) ([42a53f6](https://github.com/IbbyLabs/XRDB/commit/42a53f6d12e1d64e406a1f3f9c99ceea4bc9e690))
* **rating-badge:** bloom the badge outline (FR-156) ([1657158](https://github.com/IbbyLabs/XRDB/commit/1657158b676e2036c5ac0bf6fcc64276f17e630b))
* **ratings:** a held-out source keeps a dimmed badge (FR-162) ([6dd29d5](https://github.com/IbbyLabs/XRDB/commit/6dd29d5cdcaa9ecc49064485ad235d79b5536f59))
* **ratings:** the average ring follows the colour stops (FR-166) ([52490f7](https://github.com/IbbyLabs/XRDB/commit/52490f72c33aedd4b4eb10f9081ce911b97bf133))
* **ratings:** whiten the Roger Ebert thumbs (FR-165) ([1985949](https://github.com/IbbyLabs/XRDB/commit/1985949846ded68211af517989c1f52c6b6079d2))


### Fixed

* **configurator:** ring controls follow per-type sources (BUG-216) ([5cb82dc](https://github.com/IbbyLabs/XRDB/commit/5cb82dc6d7d7b2e147e89debc4dc6f91dcf65a8e))
* **health:** cool a source off per caller class ([71287f6](https://github.com/IbbyLabs/XRDB/commit/71287f686e00017a2ac58a224984fbcc02c0d8a5))
* **imdb:** rebuild the dataset index while running (FR-167) ([40ab1df](https://github.com/IbbyLabs/XRDB/commit/40ab1df41c4cceab9b667800aa29c0bc1c3e1b9b))
* **omdb:** report a spent allowance as a rate limit ([28c359c](https://github.com/IbbyLabs/XRDB/commit/28c359cc5adfffc33e24c23035cf7b8dce83516e))
* **rating-badge:** honour the outline glow setting (FR-156) ([2f5f822](https://github.com/IbbyLabs/XRDB/commit/2f5f822195119f781b18f58b25453a812f059362))
* **ratings:** expand held-out providers to their rating sources (FR-162) ([0e1387a](https://github.com/IbbyLabs/XRDB/commit/0e1387aa5565afc7eba9228aeab9605d10b9a84d))
* **ratings:** hold a SIMKL reserve for interactive callers (BUG-215) ([496de0f](https://github.com/IbbyLabs/XRDB/commit/496de0f69f7279961d5a92fca79004405c67b317))
* **simkl:** keep resolved ids and misses across restarts (BUG-215) ([63a6f7b](https://github.com/IbbyLabs/XRDB/commit/63a6f7baa07bb90a52fc832a2cdf3621071e8cb6))
* **simkl:** raise the default interactive reserve to 6000 ([d015fad](https://github.com/IbbyLabs/XRDB/commit/d015fad160a4460e6fa572efe5bb7d3e303d8b8b))
* **simkl:** resume the day's allowance count after a restart ([91d420b](https://github.com/IbbyLabs/XRDB/commit/91d420b7c69422434af4ffecbb658cd7e3cd26bf))
* **simkl:** send app identity, drop extended, cache a miss for a day ([618eaec](https://github.com/IbbyLabs/XRDB/commit/618eaec5f0b56a8aff6e90915fcc135deb0bf488))


### Changed

* **simkl:** persist the allowance count independently (BUG-215) ([78e54e4](https://github.com/IbbyLabs/XRDB/commit/78e54e4a61d46ff64df76a68a1b8f592d448f050))


### Documentation

* **configurator:** the ring hint names the score colours ([5747ae5](https://github.com/IbbyLabs/XRDB/commit/5747ae58b1d1612deff89a15bacdb2a0ae1d716b))

## [3.66.0](https://github.com/IbbyLabs/XRDB/compare/v3.65.1...v3.66.0) (2026-08-05)


### Added

* **genres:** Sci-Fantasy family for the unsettled compound (FR-163) ([42fae72](https://github.com/IbbyLabs/XRDB/commit/42fae723e403cab48913ca659b117bb7c6745fa0))
* **genres:** the sword-rocket glyph for Sci-Fantasy (FR-163) ([4362ebc](https://github.com/IbbyLabs/XRDB/commit/4362ebc3707c39f68bb4d3ec8b830a18d1cc099f))


### Fixed

* **agerating:** tile no longer needs a colour to differ (BUG-212) ([3297cad](https://github.com/IbbyLabs/XRDB/commit/3297cadd4e032cdcae6dd551328340cd4cf09309))

## [3.65.1](https://github.com/IbbyLabs/XRDB/compare/v3.65.0...v3.65.1) (2026-08-04)


### Fixed

* **omdb:** a declined title is not a health failure (BUG-214) ([3e1e7ae](https://github.com/IbbyLabs/XRDB/commit/3e1e7ae052f48ad8156a39ecca4a2ca8ad497fa0))
* **providers:** a per-title miss is not a health failure (BUG-214) ([b177414](https://github.com/IbbyLabs/XRDB/commit/b17741407b55e36575fbb121eb88143cc544a51c))

## [3.65.0](https://github.com/IbbyLabs/XRDB/compare/v3.64.0...v3.65.0) (2026-08-04)


### Added

* **genres:** colour the label and border separately (FR-148) ([b6e15a8](https://github.com/IbbyLabs/XRDB/commit/b6e15a8cdf7421a63319a7b0e554cd7d120e8c5b))
* **genres:** narrow TMDB's Sci-Fi & Fantasy compound (FR-147) ([b09f999](https://github.com/IbbyLabs/XRDB/commit/b09f9996d1c22e3fe2bb997cf600820db5630bb2))


### Fixed

* **build:** restore the dist placeholder for go:embed ([0096322](https://github.com/IbbyLabs/XRDB/commit/0096322b65065673e14a5f7a8ecdcf4a7687f841))
* **genres:** match genre keywords whole, not as substrings (FR-147) ([a4bee85](https://github.com/IbbyLabs/XRDB/commit/a4bee85ab6134f7012632a4faf01a72fb395fe1d))
* **providers:** an unusable id is not a health failure (BUG-214) ([1e8a245](https://github.com/IbbyLabs/XRDB/commit/1e8a245d4dcc814f1e547bdc00f28b82f42ce36b))


### Documentation

* **config:** the genre badge style comment omitted pill ([69f6bef](https://github.com/IbbyLabs/XRDB/commit/69f6bef0710c3b8bf689317ed72cb7f93bb7032a))
* **product-context:** the genre glyph keeps its family colour (FR-148) ([07d67e3](https://github.com/IbbyLabs/XRDB/commit/07d67e33e32c106de688747358831bf5899412d6))

## [3.64.0](https://github.com/IbbyLabs/XRDB/compare/v3.63.1...v3.64.0) (2026-08-04)


### Added

* **configurator:** edit colour stops as rows (FR-160) ([d795b99](https://github.com/IbbyLabs/XRDB/commit/d795b992f739a217df90ff5addc29eb0b6b5ee40))


### Fixed

* **build:** restore the dist placeholder for go:embed ([d7d4e0b](https://github.com/IbbyLabs/XRDB/commit/d7d4e0b6ff8d2e7a096214030268936deaeb1cd1))

## [3.63.1](https://github.com/IbbyLabs/XRDB/compare/v3.63.0...v3.63.1) (2026-08-04)


### Fixed

* **ratings:** carry the badge outline to the score pills (BUG-210) ([49b795c](https://github.com/IbbyLabs/XRDB/commit/49b795c0e742ddfa85d975ebd61fc57ad9d81fcd))
* **ratings:** score-band fallback for an unset accent (BUG-211) ([d647c46](https://github.com/IbbyLabs/XRDB/commit/d647c46bbc3e208da421d1e946e90fa213bd88c4))

## [3.63.0](https://github.com/IbbyLabs/XRDB/compare/v3.62.0...v3.63.0) (2026-08-04)


### Added

* **curated:** bundle Roger Ebert's Great Movies list (FR-159) ([1c8571d](https://github.com/IbbyLabs/XRDB/commit/1c8571dc1e1f4956245246bc44d39780ff804323))
* **ratings:** mark Roger Ebert's Great Movies (FR-159) ([6bd5345](https://github.com/IbbyLabs/XRDB/commit/6bd53451732d33dcd1a5cf07fde21e8b4195c47f))


### Fixed

* **configurator:** move rating badge controls out of the genre panel ([5f9af04](https://github.com/IbbyLabs/XRDB/commit/5f9af043527728a0978f9ff198ead492e42ba100))


### Documentation

* **product-context:** describe the Great Movies mark (FR-159) ([624d45c](https://github.com/IbbyLabs/XRDB/commit/624d45ce6ee6feebe9b9dcdf12b6759e4eacd842))
* **test:** state what the fine-group guard does not cover ([8e394c7](https://github.com/IbbyLabs/XRDB/commit/8e394c710587a21022d37268afd3934655f92d43))

## [3.62.0](https://github.com/IbbyLabs/XRDB/compare/v3.61.1...v3.62.0) (2026-08-03)


### Added

* **cache:** report what each render-cache sweep removed ([c5aa279](https://github.com/IbbyLabs/XRDB/commit/c5aa279b52ee87a03f6cc5173d094dad3652afea))


### Fixed

* **ratings:** draw the Roger Ebert mark, not a disc (BUG-195) ([59d15fb](https://github.com/IbbyLabs/XRDB/commit/59d15fba02453dd01e30ae03fdb02efdcb378c20))

## [3.61.1](https://github.com/IbbyLabs/XRDB/compare/v3.61.0...v3.61.1) (2026-08-03)


### Fixed

* **logging:** say when a requested config could not be resolved ([614225d](https://github.com/IbbyLabs/XRDB/commit/614225d3cc7a8e7b8ba39b7a4982ff22afb66de2))

## [3.61.0](https://github.com/IbbyLabs/XRDB/compare/v3.60.5...v3.61.0) (2026-08-03)


### Added

* **ratings:** award marks need the review count too (FR-157) ([e86d27e](https://github.com/IbbyLabs/XRDB/commit/e86d27e4f9c615e228fcec68b54dbce044f3eb58))

## [3.60.5](https://github.com/IbbyLabs/XRDB/compare/v3.60.4...v3.60.5) (2026-08-03)


### Fixed

* **cache:** read the disk bounds under the lock (BUG-201) ([09fa760](https://github.com/IbbyLabs/XRDB/commit/09fa7601b92cc98098274800bc0b84120a651760))

## [3.60.4](https://github.com/IbbyLabs/XRDB/compare/v3.60.3...v3.60.4) (2026-08-03)


### Fixed

* **ratings:** SIMKL scores are already out of ten (BUG-209) ([4065c8a](https://github.com/IbbyLabs/XRDB/commit/4065c8a559e775458d89b597b3d5e55543e1246b))

## [3.60.3](https://github.com/IbbyLabs/XRDB/compare/v3.60.2...v3.60.3) (2026-08-03)


### Fixed

* **ratings:** skip the artwork provider that answered (BUG-208) ([d420638](https://github.com/IbbyLabs/XRDB/commit/d420638fb97e7ce140cee40bd168efbac2d3ddea))

## [3.60.2](https://github.com/IbbyLabs/XRDB/compare/v3.60.1...v3.60.2) (2026-08-03)


### Fixed

* **logging:** count owner-key governor skips and reword the drop warn ([6cdb7a7](https://github.com/IbbyLabs/XRDB/commit/6cdb7a76b057a5de96247c8e00ed3bc5e4c7b70c))
* **ratings:** decode SIMKL genres in either shape (BUG-207) ([60d9284](https://github.com/IbbyLabs/XRDB/commit/60d92842da906d9f42a08246bfdfe76bc68f5eba))

## [3.60.1](https://github.com/IbbyLabs/XRDB/compare/v3.60.0...v3.60.1) (2026-08-03)


### Fixed

* **ratings:** stop an owner key re-pacing the shared MDBList governor ([73c911a](https://github.com/IbbyLabs/XRDB/commit/73c911a7efa15a6309b2302321062481e35661b9))
* **render:** log degraded sources and never cache a degraded render ([fe02b9d](https://github.com/IbbyLabs/XRDB/commit/fe02b9de724bb6bba9274692e262276c088ce9f0))

## [3.60.0](https://github.com/IbbyLabs/XRDB/compare/v3.59.6...v3.60.0) (2026-08-03)


### Added

* **ratings:** score-dependent RT and Metacritic marks (FR-137) ([8aa1726](https://github.com/IbbyLabs/XRDB/commit/8aa1726bb4f21760f0ef74e7aa25c1cb738467ea))


### Fixed

* **configurator:** remove the Image URL field (BUG-205) ([092f572](https://github.com/IbbyLabs/XRDB/commit/092f572ba1f772c67026c5c007944e29acd56568))

## [3.59.6](https://github.com/IbbyLabs/XRDB/compare/v3.59.5...v3.59.6) (2026-08-03)


### Fixed

* **animemap:** merge partial id mappings across sources (BUG-206) ([0058c96](https://github.com/IbbyLabs/XRDB/commit/0058c96c88550915bd7248f02bcbf5c1d80dfe68))

## [3.59.5](https://github.com/IbbyLabs/XRDB/compare/v3.59.4...v3.59.5) (2026-08-03)


### Fixed

* **configurator:** copy the image URL as an absolute address (BUG-204) ([3e9c868](https://github.com/IbbyLabs/XRDB/commit/3e9c868be3966de770d042b5a9e74b860b516b7f))
* **configurator:** thumbnail preview fills its box (BUG-203) ([b58f75b](https://github.com/IbbyLabs/XRDB/commit/b58f75b2e77f49bd903e5a14cce317b50eb51470))

## [3.59.4](https://github.com/IbbyLabs/XRDB/compare/v3.59.3...v3.59.4) (2026-08-03)


### Fixed

* **genre:** trim measures the nudged row, not the anchor (BUG-197) ([5104ae1](https://github.com/IbbyLabs/XRDB/commit/5104ae19c633746aeab045287c073a31322d5b3c))

## [3.59.3](https://github.com/IbbyLabs/XRDB/compare/v3.59.2...v3.59.3) (2026-08-03)


### Fixed

* **render:** serialise access to shared font faces (BUG-200) ([e58661c](https://github.com/IbbyLabs/XRDB/commit/e58661c7bd36387d49663108ea98b398b60033dd))

## [3.59.2](https://github.com/IbbyLabs/XRDB/compare/v3.59.1...v3.59.2) (2026-08-03)


### Fixed

* **configurator:** source-tint hint points at Tile, not Glass (FR-155) ([e0e1671](https://github.com/IbbyLabs/XRDB/commit/e0e1671bca7a06358e2d01b746da0efb2a52ef1d))
* **ratings:** clamp the per-style badge Y offset to the canvas (BUG-199) ([cabb923](https://github.com/IbbyLabs/XRDB/commit/cabb92355ebb3beacd6d04dcbf83941ad1974387))

## [3.59.1](https://github.com/IbbyLabs/XRDB/compare/v3.59.0...v3.59.1) (2026-08-03)


### Fixed

* **genre:** render glass, square, pill, clean distinctly (BUG-194) ([50d241a](https://github.com/IbbyLabs/XRDB/commit/50d241a10f7dea31f7afb640ac7f15a6b1922894))

## [3.59.0](https://github.com/IbbyLabs/XRDB/compare/v3.58.0...v3.59.0) (2026-08-03)


### Added

* **ratings:** replace rating marks with branded logos (BUG-192) ([b92b479](https://github.com/IbbyLabs/XRDB/commit/b92b479ff871d2f82448cdc770c627baaa781280))


### Fixed

* **ratings:** leave Roger Ebert as-is for the draw-path work ([ab4d4a4](https://github.com/IbbyLabs/XRDB/commit/ab4d4a451829f27bdf2ebcbd0d9ef02591d8bd56))

## [3.58.0](https://github.com/IbbyLabs/XRDB/compare/v3.57.1...v3.58.0) (2026-08-02)


### Added

* **ratings:** name degraded sources in a response header (BUG-196) ([dcb7b13](https://github.com/IbbyLabs/XRDB/commit/dcb7b137439bff66653c43849ba2de64b4c4392a))

## [3.57.1](https://github.com/IbbyLabs/XRDB/compare/v3.57.0...v3.57.1) (2026-08-02)


### Fixed

* **compose:** score-pill body tint needs a resolved accent ([6f7c83e](https://github.com/IbbyLabs/XRDB/commit/6f7c83e071fb635b791193da07caddaa438d4ddc))

## [3.57.0](https://github.com/IbbyLabs/XRDB/compare/v3.56.0...v3.57.0) (2026-08-02)


### Added

* **configurator:** tint the score-pill body with the accent (FR-146) ([2c36fe2](https://github.com/IbbyLabs/XRDB/commit/2c36fe2c0f32abf50231d876b6d629912aea8c10))

## [3.56.0](https://github.com/IbbyLabs/XRDB/compare/v3.55.2...v3.56.0) (2026-08-02)


### Added

* **configurator:** widen badge offset range to 1200px (FR-152) ([6e9aac8](https://github.com/IbbyLabs/XRDB/commit/6e9aac88a5f702188a0912b7009e1b06fb8d26a5))


### Fixed

* **configurator:** render the fine-tuning group headings (FR-150) ([daa05a5](https://github.com/IbbyLabs/XRDB/commit/daa05a5285737a51b0e18441969a38a63e74fe0c))

## [3.55.2](https://github.com/IbbyLabs/XRDB/compare/v3.55.1...v3.55.2) (2026-08-02)


### Fixed

* **ratings:** keep a brand mark's colours on a filled plate (BUG-193) ([eb34419](https://github.com/IbbyLabs/XRDB/commit/eb34419c10080285922b1a19b7ee80946efb4f29))

## [3.55.1](https://github.com/IbbyLabs/XRDB/compare/v3.55.0...v3.55.1) (2026-08-02)


### Fixed

* **ratings:** draw branded rating logos from one shared source (BUG-192) ([5390644](https://github.com/IbbyLabs/XRDB/commit/53906447db6f6bbf6faee18925fbf6c56b99e146))

## [3.55.0](https://github.com/IbbyLabs/XRDB/compare/v3.54.2...v3.55.0) (2026-08-02)


### Added

* **badges:** add a control to hide the rating accent stripe (FR-144) ([d5a88d8](https://github.com/IbbyLabs/XRDB/commit/d5a88d82975e94ba50d41b107750351a93f44d4e))
* **badges:** scale and offset on the remaining corner badges (FR-143) ([5ae4745](https://github.com/IbbyLabs/XRDB/commit/5ae4745ab877f5fb36375f22e66509cb44fb91d4))
* **configurator:** let each media type pick its own rating sources ([130ab33](https://github.com/IbbyLabs/XRDB/commit/130ab33ccd866d43768cff5373730823080e0e0e))
* **genre:** lead with the family genre so the trim keeps it (FR-145) ([5cb17bc](https://github.com/IbbyLabs/XRDB/commit/5cb17bce9d5d5086585c4c1a878ca441f2d03320))
* **info-line:** add horizontal and vertical offset controls ([1d2db97](https://github.com/IbbyLabs/XRDB/commit/1d2db97b5d7eeefde2dd9b8e822c21b7bd2af60a))


### Fixed

* **configurator:** fold the quality badge detail when badges are hidden ([43c923c](https://github.com/IbbyLabs/XRDB/commit/43c923c354dbd5e05921f9b0d73c04be06a0bb72))
* **configurator:** show the info line scale control when it is enabled ([ef7b204](https://github.com/IbbyLabs/XRDB/commit/ef7b2046d106e2c2b2a16d24301050f03998b4ac))

## [3.54.2](https://github.com/IbbyLabs/XRDB/compare/v3.54.1...v3.54.2) (2026-08-02)


### Fixed

* **layout:** reserve an offset badge where it is drawn (BUG-191) ([cc21582](https://github.com/IbbyLabs/XRDB/commit/cc215822efeb60972b165fc3494803e8afe501cc))
* **layout:** shift the ratings band with the strip offset (BUG-191) ([3aee00a](https://github.com/IbbyLabs/XRDB/commit/3aee00a58b048e05675e9e9f44e62848270904a1))

## [3.54.1](https://github.com/IbbyLabs/XRDB/compare/v3.54.0...v3.54.1) (2026-08-02)


### Fixed

* **logging:** redact every provider credential from the access log ([c5ae5e3](https://github.com/IbbyLabs/XRDB/commit/c5ae5e3bd123d000a488ea99408d2f98afdc830c))
* **logging:** redact signature and session parameters too ([1745029](https://github.com/IbbyLabs/XRDB/commit/1745029ef9f1d7bd2ddd4be9b7f12e2886d1fedf))
* **ratings:** stop a cancelled request holding a source out (BUG-190) ([fe9c1c6](https://github.com/IbbyLabs/XRDB/commit/fe9c1c65cb9ea2baedd38b9bf8b64576f4598ea6))

## [3.54.0](https://github.com/IbbyLabs/XRDB/compare/v3.53.0...v3.54.0) (2026-08-02)


### Added

* **genre:** add short genre names behind a toggle (FR-142) ([c33c619](https://github.com/IbbyLabs/XRDB/commit/c33c6191ccdccc1434271a2d8ddcf7464e201252))


### Fixed

* **configurator:** derive the render payload from the defaults (BUG-188) ([5a24f5e](https://github.com/IbbyLabs/XRDB/commit/5a24f5eb0f45802d34c82be5da265f15ab10b22c))
* **layout:** trim the genre strip beside the ring (BUG-189) ([e7232e2](https://github.com/IbbyLabs/XRDB/commit/e7232e2603eeeccc5ad376e30a16f0d11c26778e))


### Documentation

* name the proxy network when XRDB is on more than one ([24809ac](https://github.com/IbbyLabs/XRDB/commit/24809acdbb3c4f1547a3d8f4547697a01a160f26))

## [3.53.0](https://github.com/IbbyLabs/XRDB/compare/v3.52.1...v3.53.0) (2026-08-02)


### Added

* **genre:** split case off the label, add a count dial (FR-141) ([8538962](https://github.com/IbbyLabs/XRDB/commit/8538962cbb1cd228e01f65fb7e663f3118aac040))


### Fixed

* **genre:** keep the label case when the fit check trims (FR-141) ([b1a906f](https://github.com/IbbyLabs/XRDB/commit/b1a906f6bcd27f34a6046647b25b4a4856697e30))
* **genre:** let the label control decide what the plate says (FR-142) ([f01a378](https://github.com/IbbyLabs/XRDB/commit/f01a3787c9c6e9e627ddf2f862d184f3106d17e2))
* **genre:** restore the fit gate lost from b551c83 (FR-142) ([5df6b52](https://github.com/IbbyLabs/XRDB/commit/5df6b522fa38255c65681a195ccbb879fe5bd86a))
* **genre:** run the fit check wherever the list is shown (FR-142) ([b551c83](https://github.com/IbbyLabs/XRDB/commit/b551c834b70989f2d7ddb85f4c266c1d1da8e3a2))

## [3.52.1](https://github.com/IbbyLabs/XRDB/compare/v3.52.0...v3.52.1) (2026-08-02)


### Fixed

* **badges:** keep a nudged genre badge inside the frame (BUG-187) ([ed77421](https://github.com/IbbyLabs/XRDB/commit/ed77421c9dd0980601fbd7eeac694ed0f539a03e))
* **genre:** count a coverage entry once when renders race (BUG-186) ([cb3ef01](https://github.com/IbbyLabs/XRDB/commit/cb3ef0188e50d13a698baacd660f3ffd14aabfa5))
* **genre:** fit the list on the default badge mode (BUG-187) ([11b18fc](https://github.com/IbbyLabs/XRDB/commit/11b18fce9e63cd1e09c7d60593beead5692fa1ae))
* **genre:** hold the glyph coverage cache to a byte budget (BUG-186) ([fbf106e](https://github.com/IbbyLabs/XRDB/commit/fbf106e5ca933d78fcfb67d2641a2b9bc7db1219))


### Performance

* **genre:** cache glyph coverage across outline offsets (BUG-186) ([c0dda32](https://github.com/IbbyLabs/XRDB/commit/c0dda32582a916f421566cb6121a7a9d32f8ec5c))

## [3.52.0](https://github.com/IbbyLabs/XRDB/compare/v3.51.0...v3.52.0) (2026-08-01)


### Added

* **badges:** add a rating badge border width control (FR-140) ([1f5007a](https://github.com/IbbyLabs/XRDB/commit/1f5007a8c119b39e50068d50094f65c01f9e101a))
* **badges:** drop badges rather than shrink past legibility (FR-136) ([e4270b0](https://github.com/IbbyLabs/XRDB/commit/e4270b06a24d3c7e3e2a986b40a366cd82121a5d))
* **badges:** fill the icon plate with the source's colour (FR-135) ([4576dee](https://github.com/IbbyLabs/XRDB/commit/4576dee03d3eca203864f115713f083396018865))


### Fixed

* **badges:** measure the wrapped strip when trimming (FR-136) ([bdcfc90](https://github.com/IbbyLabs/XRDB/commit/bdcfc90eecd20f1024013b80f9e2bd3caeb23e2d))
* **badges:** silhouette a brand mark on a filled plate (FR-135) ([a3aec40](https://github.com/IbbyLabs/XRDB/commit/a3aec401d2229484ff170db3561f622594dd36f9))

## [3.51.0](https://github.com/IbbyLabs/XRDB/compare/v3.50.2...v3.51.0) (2026-08-01)


### Added

* **badges:** drop genres that would run off the artwork (FR-138) ([a1bf4e9](https://github.com/IbbyLabs/XRDB/commit/a1bf4e93708cae9f593925653ff3960ae4611fc8))
* **badges:** expose the rating badge background opacity (FR-134) ([67f4ae2](https://github.com/IbbyLabs/XRDB/commit/67f4ae2c1f4f6fa36084fdf1eb0b35eb1b59e6ef))


### Fixed

* **badges:** composite the score pill's drop shadow (FR-134) ([ae1322e](https://github.com/IbbyLabs/XRDB/commit/ae1322ecafa0ef2034e5698bb0118a80d2cf77db))
* **badges:** reach the score pills with the background opacity (FR-134) ([ce9474c](https://github.com/IbbyLabs/XRDB/commit/ce9474c00080f83db515f669f8e1614485a5340d))
* **configurator:** name the genre border states instead of a -1 width ([1066ee0](https://github.com/IbbyLabs/XRDB/commit/1066ee079584776e4417f0c86df7738f29558b6e))

## [3.50.2](https://github.com/IbbyLabs/XRDB/compare/v3.50.1...v3.50.2) (2026-08-01)


### Fixed

* **badges:** colour the genre label and plate border by family (BUG-185) ([6dcd197](https://github.com/IbbyLabs/XRDB/commit/6dcd197012a39621526fb01c91ad7c6c18cb2856))
* **badges:** match the tile border to the shared plate (BUG-184) ([21f95a0](https://github.com/IbbyLabs/XRDB/commit/21f95a065734cf9d2837d524555d0e5f0e1c0797))

## [3.50.1](https://github.com/IbbyLabs/XRDB/compare/v3.50.0...v3.50.1) (2026-08-01)


### Fixed

* **badges:** draw three stored controls (BUG-179, BUG-180, BUG-181) ([b756d70](https://github.com/IbbyLabs/XRDB/commit/b756d70d990536d58fa8d98b786b355082ce99c3))
* **badges:** honour the edge inset and tile border (BUG-182, BUG-184) ([8cb9c78](https://github.com/IbbyLabs/XRDB/commit/8cb9c783e7c959624439feb2f6fe275f3888fe97))
* **configurator:** show only the live strip controls (BUG-183) ([b7373f1](https://github.com/IbbyLabs/XRDB/commit/b7373f171289657378639c7449647b2a47aa5c69))

## [3.50.0](https://github.com/IbbyLabs/XRDB/compare/v3.49.5...v3.50.0) (2026-08-01)


### Added

* **badges:** let the genre pill border take the accent colour ([12de1c3](https://github.com/IbbyLabs/XRDB/commit/12de1c37037a22c3908c64c9f7ba5073bea4402b))
* **badges:** outline the age rating plain style (FR-133) ([b8dd5cc](https://github.com/IbbyLabs/XRDB/commit/b8dd5cc81e58379ad8973c9083b28a53b8e8d608))


### Fixed

* **badges:** draw the icon plate border around the shape (BUG-177) ([a41ff16](https://github.com/IbbyLabs/XRDB/commit/a41ff16df0ba7160ab7c47d2d3df0871c28b9681))
* **badges:** make glass selectable and honour opacity (BUG-178) ([bb39b07](https://github.com/IbbyLabs/XRDB/commit/bb39b071abe7ef4c502823e250129780af4f99ac))
* **badges:** tint a grey source mark rather than draw it as-is (BUG-176) ([3f6df19](https://github.com/IbbyLabs/XRDB/commit/3f6df19749d9492ef5cdb2fdf6af9f5e621439bf))
* **compose:** make badge fill/border/outline exposure consistent ([df8a2bc](https://github.com/IbbyLabs/XRDB/commit/df8a2bcc1cba19703af3c0ebaffd8485f08a6dd1))
* **configurator:** name the genre colour and stripe controls apart ([5f3b1d9](https://github.com/IbbyLabs/XRDB/commit/5f3b1d93fd139d94a5823701e7b136831af6d87a))
* **configurator:** say what the artwork URL is for ([1501fc2](https://github.com/IbbyLabs/XRDB/commit/1501fc2aac66bba1fec1f1c644fa77263d80971f))
* **configurator:** show the genre accent colour on the pill style too ([59740f8](https://github.com/IbbyLabs/XRDB/commit/59740f86dcaae1fb2b2c9a6e4ed64014e445522c))
* **logo:** check the surface being drawn for a baked-in title ([b81e86d](https://github.com/IbbyLabs/XRDB/commit/b81e86da0b5426634d768fdc0f07bb1a99e1fd75))


### Performance

* **ratings:** keep a title's ratings for a day, not six hours ([a992dcb](https://github.com/IbbyLabs/XRDB/commit/a992dcb1b6541c7d2e61d43f2e08b3850715cb5a))
* **ratings:** refuse a paced source rather than queue past the timeout ([368086d](https://github.com/IbbyLabs/XRDB/commit/368086d3fc8d2b7d9415ebfecce7f916b00499a1))

## [3.49.5](https://github.com/IbbyLabs/XRDB/compare/v3.49.4...v3.49.5) (2026-08-01)


### Fixed

* **ratings:** back off further each time a source keeps failing ([1e77c0c](https://github.com/IbbyLabs/XRDB/commit/1e77c0c1cf248ab6f6d549492415285407b13dd4))

## [3.49.4](https://github.com/IbbyLabs/XRDB/compare/v3.49.3...v3.49.4) (2026-08-01)


### Fixed

* **ratings:** hold out a source that keeps failing ([62fc2a7](https://github.com/IbbyLabs/XRDB/commit/62fc2a713e4700a7edddac100d06a59469489cf2))


### Documentation

* **changelog:** record that the 3.49.2 ratings change was reverted ([b71dd8d](https://github.com/IbbyLabs/XRDB/commit/b71dd8df1a29e40a7a035178e35ad9a2d1a1fee9))

## [3.49.3](https://github.com/IbbyLabs/XRDB/compare/v3.49.2...v3.49.3) (2026-08-01)


### Reverted

* **ratings:** the owner-supplied key change released in 3.49.2 is reverted ([46278bd](https://github.com/IbbyLabs/XRDB/commit/46278bd)). Exempting owner-keyed requests from the shared rate budget removed the throttle in front of MDBList, and requests then timed out instead of being paced, so ratings went missing. 3.49.3 restores the 3.49.1 behaviour. Do not run 3.49.2.


### Documentation

* **render:** trim the renderVersion note to the fact ([f939794](https://github.com/IbbyLabs/XRDB/commit/f939794c4b2d2c089caf745f68df298dc44bec82))

## [3.49.2](https://github.com/IbbyLabs/XRDB/compare/v3.49.1...v3.49.2) (2026-08-01)


### Fixed

* **ratings:** keep owner-supplied keys out of the shared rate budget ([4647235](https://github.com/IbbyLabs/XRDB/commit/4647235aa459e0d1e895c0ef6d30415dd6e8718a))

## [3.49.1](https://github.com/IbbyLabs/XRDB/compare/v3.49.0...v3.49.1) (2026-08-01)


### Performance

* **render:** fail art fetches fast and pool their connections ([52e13aa](https://github.com/IbbyLabs/XRDB/commit/52e13aa6e9c4945143a7413463d86cbcb19daefd))

## [3.49.0](https://github.com/IbbyLabs/XRDB/compare/v3.48.0...v3.49.0) (2026-08-01)


### Added

* **logo:** add an emboss style that lights the mark's own edges ([0c7aacd](https://github.com/IbbyLabs/XRDB/commit/0c7aacd18e8a82062eb8a5843b7e8d1bb14e32e6))
* **logo:** add shadow offset, colour and style controls ([273e6a0](https://github.com/IbbyLabs/XRDB/commit/273e6a08b924bdc2a0535de5e3061ce34f3d3ab5))


### Fixed

* **logo:** make the shadow styles tell each other apart ([e5c5a8e](https://github.com/IbbyLabs/XRDB/commit/e5c5a8e430fe788941d92cab7368c281a1973d8f))
* **provider:** pace MDBList from its reported daily allowance ([4b4fb29](https://github.com/IbbyLabs/XRDB/commit/4b4fb29715600983cfc522bf44f0741cd0c04975))

## [3.48.0](https://github.com/IbbyLabs/XRDB/compare/v3.47.1...v3.48.0) (2026-08-01)


### Added

* **logo:** cast the title shadow from the glyphs, not a box ([19abdaf](https://github.com/IbbyLabs/XRDB/commit/19abdaff77826a234a5892047ae01b61aa49ec56))

## [3.47.1](https://github.com/IbbyLabs/XRDB/compare/v3.47.0...v3.47.1) (2026-08-01)


### Fixed

* **logo:** fade the title scrim out towards the artwork edges ([2b9b3f7](https://github.com/IbbyLabs/XRDB/commit/2b9b3f72495bbbbc0d82e95d6a13423e137c0928))

## [3.47.0](https://github.com/IbbyLabs/XRDB/compare/v3.46.1...v3.47.0) (2026-08-01)


### Added

* **logging:** log the user agent on each request ([2049a87](https://github.com/IbbyLabs/XRDB/commit/2049a87fadbc854ac226dfc67279a35e2ad729e6))


### Fixed

* **logo:** never draw a logo over art that already has the title ([67034f0](https://github.com/IbbyLabs/XRDB/commit/67034f09b2a40986edc7074e8420902324ce1f01))
* **quality:** stop asking a stream addon that has stopped answering ([82f724b](https://github.com/IbbyLabs/XRDB/commit/82f724b9c4602512036fa075a22eb0954569f163))

## [3.46.1](https://github.com/IbbyLabs/XRDB/compare/v3.46.0...v3.46.1) (2026-08-01)


### Fixed

* **logo:** keep the scrim peak on the logo at a poster edge (BUG-175) ([8293fec](https://github.com/IbbyLabs/XRDB/commit/8293fec86de02852ef0973e4db633ab5ecc25e75))

## [3.46.0](https://github.com/IbbyLabs/XRDB/compare/v3.45.0...v3.46.0) (2026-08-01)


### Added

* **render:** cap size on the RPDB route and weight renders by size ([7aab652](https://github.com/IbbyLabs/XRDB/commit/7aab652aa0a6a9969a3017c2e5a59567bf790d84))

## [3.45.0](https://github.com/IbbyLabs/XRDB/compare/v3.44.0...v3.45.0) (2026-08-01)


### Added

* **cache:** remember a not-found render briefly ([2a3b4a0](https://github.com/IbbyLabs/XRDB/commit/2a3b4a00e3e149632eea9318e6f32dcfd62d4281))
* **logging:** log MDBList's sources and raw awards string at debug ([7d07543](https://github.com/IbbyLabs/XRDB/commit/7d07543685ffd694ead4f49d8a424cf3f4bd0b94))
* **logo:** add scrim size and strength controls (FR-132) ([782bb26](https://github.com/IbbyLabs/XRDB/commit/782bb26a67602e158b489a00619679b8d5c28a53))
* **ratings:** mark the scale on sources not scored out of ten ([34cc531](https://github.com/IbbyLabs/XRDB/commit/34cc5311226c8a438f77d0685fce7b0b69a2fe26))


### Fixed

* **artwork:** apply the vote and size floors to the alternative path ([a09a0aa](https://github.com/IbbyLabs/XRDB/commit/a09a0aa763fa889096be12b3ba3eec2da22c6260))
* **ratings:** shorten the cache term for an answer that lost sources ([f5eee27](https://github.com/IbbyLabs/XRDB/commit/f5eee274b3405bd16d1f5bf73e3cc87785696618))

## [3.44.0](https://github.com/IbbyLabs/XRDB/compare/v3.43.0...v3.44.0) (2026-07-31)


### Added

* **cache:** log the disk tier bounds at startup ([395adff](https://github.com/IbbyLabs/XRDB/commit/395adffe3908293263b6596e6e782f3507229353))


### Fixed

* **config:** document every environment variable the server reads ([22dd0d9](https://github.com/IbbyLabs/XRDB/commit/22dd0d966bbd1b3c0b88f80f287e6b3e3da4f00c))

## [3.43.0](https://github.com/IbbyLabs/XRDB/compare/v3.42.0...v3.43.0) (2026-07-31)


### Added

* **cache:** make the disk tier bounds configurable ([362c6f3](https://github.com/IbbyLabs/XRDB/commit/362c6f34f55315d890b4127a37f7ad3238963138))

## [3.42.0](https://github.com/IbbyLabs/XRDB/compare/v3.41.1...v3.42.0) (2026-07-31)


### Added

* **render:** shed queued renders instead of waiting without bound ([0b7467f](https://github.com/IbbyLabs/XRDB/commit/0b7467f93f499f92adbf6dfc5bec82248acaff99))


### Performance

* **render:** skip the resize when the source is already the output size ([340d5de](https://github.com/IbbyLabs/XRDB/commit/340d5de60dc7cc114301efa7c253e1a54f973635))

## [3.41.1](https://github.com/IbbyLabs/XRDB/compare/v3.41.0...v3.41.1) (2026-07-31)


### Performance

* **ratings:** drop only the source whose reading changed ([cd78591](https://github.com/IbbyLabs/XRDB/commit/cd785919b58530893cb8b6d6da83aa00d89b95fa))

## [3.41.0](https://github.com/IbbyLabs/XRDB/compare/v3.40.0...v3.41.0) (2026-07-31)


### Added

* **genre:** outline the icon on plain style, and a glow option (FR-131) ([2d1cb9f](https://github.com/IbbyLabs/XRDB/commit/2d1cb9f8db9e8bee16e8e4b9c61c178e4c7dc751))

## [3.40.0](https://github.com/IbbyLabs/XRDB/compare/v3.39.0...v3.40.0) (2026-07-31)


### Added

* **anime:** accept anidb ids ([2ee498b](https://github.com/IbbyLabs/XRDB/commit/2ee498b207fe3b01d2286f76000f2303b21b8cfb))

## [3.39.0](https://github.com/IbbyLabs/XRDB/compare/v3.38.0...v3.39.0) (2026-07-31)


### Added

* **badges:** genre pill style and tinted outlines (FR-129, FR-130) ([18e7d0a](https://github.com/IbbyLabs/XRDB/commit/18e7d0a638516bb18f3673590db787393c8e5494))

## [3.38.0](https://github.com/IbbyLabs/XRDB/compare/v3.37.2...v3.38.0) (2026-07-31)


### Added

* **rpdb:** answer the poster key check AIOStreams makes ([7c5591f](https://github.com/IbbyLabs/XRDB/commit/7c5591f79cf63e154e41d6b25852e397f8e94677))


### Fixed

* **mdblist:** stop re-paying the wrong-endpoint lookup on every render ([a287e85](https://github.com/IbbyLabs/XRDB/commit/a287e858c6f0c65eb0bd672ecb6956923e369f98))

## [3.37.2](https://github.com/IbbyLabs/XRDB/compare/v3.37.1...v3.37.2) (2026-07-31)


### Fixed

* **ratings:** keep the Metacritic user score MDBList sends ([16ab0d7](https://github.com/IbbyLabs/XRDB/commit/16ab0d7d36fb218bbd57e4613def4c482e63b42b))

## [3.37.1](https://github.com/IbbyLabs/XRDB/compare/v3.37.0...v3.37.1) (2026-07-31)


### Fixed

* **ratings:** discard cached scores read on the wrong scale ([b0a32f0](https://github.com/IbbyLabs/XRDB/commit/b0a32f08a32a84bd75a9ab3c143164ce979af98e))
* **ratings:** read the TMDB and Metacritic user scales MDBList sends ([4737163](https://github.com/IbbyLabs/XRDB/commit/47371639ddf36c00475cb00bc64e604bbfb5f208))

## [3.37.0](https://github.com/IbbyLabs/XRDB/compare/v3.36.2...v3.37.0) (2026-07-31)


### Added

* **configurator:** surface every render setting in the UI, with a guard ([b3910ae](https://github.com/IbbyLabs/XRDB/commit/b3910ae99081bae7a202a4ec2741dcce8bba2e7f))
* **profile:** revert a profile to its last saved settings (FR-56) ([f66957f](https://github.com/IbbyLabs/XRDB/commit/f66957fa5c6c7c9c4eb4a8334dd8d76e807c5311))


### Fixed

* **stinger:** keep the badge when artwork comes from another source ([5316105](https://github.com/IbbyLabs/XRDB/commit/5316105981d177ed64b6aefc7ebcaf9c450f35cd))

## [3.36.2](https://github.com/IbbyLabs/XRDB/compare/v3.36.1...v3.36.2) (2026-07-31)


### Fixed

* **configurator:** keep the preview in view when scrolling (FR-128) ([5113ae0](https://github.com/IbbyLabs/XRDB/commit/5113ae06c59af410e4627ec617ed3f856de72576))
* **genre:** make the glass badge translucent and allow the border off ([49b4af2](https://github.com/IbbyLabs/XRDB/commit/49b4af2633e78425a31612ffe39c76051ea82db6))

## [3.36.1](https://github.com/IbbyLabs/XRDB/compare/v3.36.0...v3.36.1) (2026-07-31)


### Fixed

* **badge:** scale the badge on wide-but-short surfaces like logos ([75141ae](https://github.com/IbbyLabs/XRDB/commit/75141ae923c36c2f78d78a7174e25cda41583795))
* **logo:** prefer English over an untrusted textless logo ([93521ee](https://github.com/IbbyLabs/XRDB/commit/93521ee4e441cd03698310cd91e0d3b9e1596dad))

## [3.36.0](https://github.com/IbbyLabs/XRDB/compare/v3.35.3...v3.36.0) (2026-07-31)


### Added

* **overlays:** size control for the age rating badge (FR-127) ([850316e](https://github.com/IbbyLabs/XRDB/commit/850316e45aa3adc3c433ccaf3be0df13d95a6a38))
* **overlays:** X/Y offsets for the rating ring and age badge (FR-127) ([e01a3b8](https://github.com/IbbyLabs/XRDB/commit/e01a3b885686ab49736d598bf3dd025a0f4ce2fc))


### Fixed

* **logo:** prefer English when the requested language has no logo ([24cc04b](https://github.com/IbbyLabs/XRDB/commit/24cc04b12826c1242361aae612e1e045b7523c0b))

## [3.35.3](https://github.com/IbbyLabs/XRDB/compare/v3.35.2...v3.35.3) (2026-07-31)


### Fixed

* **ratings:** bump cache shape so the awards parser fix takes effect ([4ec232b](https://github.com/IbbyLabs/XRDB/commit/4ec232bde56b7027ae306240d3809e365a750a92))

## [3.35.2](https://github.com/IbbyLabs/XRDB/compare/v3.35.1...v3.35.2) (2026-07-31)


### Fixed

* **badges:** let the rating badge scale grow badges on small surfaces ([42c147e](https://github.com/IbbyLabs/XRDB/commit/42c147e1719bc4b478aa5249f476d1e9367266dc))
* **badges:** scope the scale-aware cap to small surfaces ([11bc3ea](https://github.com/IbbyLabs/XRDB/commit/11bc3ea71cb89addb83b58a504e6aad67b300a0b))
* **overlays:** keep the rating ring in-frame, restore logo fallback ([bb8366c](https://github.com/IbbyLabs/XRDB/commit/bb8366cc012057fd2251588dd703b2f376a5f409))

## [3.35.1](https://github.com/IbbyLabs/XRDB/compare/v3.35.0...v3.35.1) (2026-07-31)


### Fixed

* **awards:** tie the Oscar/Emmy win to the specific award ([e105be1](https://github.com/IbbyLabs/XRDB/commit/e105be1a7eb63b15e66631b760269979a43af59e))

## [3.35.0](https://github.com/IbbyLabs/XRDB/compare/v3.34.1...v3.35.0) (2026-07-31)


### Added

* **artwork:** add MediUX as a curated artwork source (FR-95) ([73383d2](https://github.com/IbbyLabs/XRDB/commit/73383d249694c90a5619bab4d77e15bb86a2164e))

## [3.34.1](https://github.com/IbbyLabs/XRDB/compare/v3.34.0...v3.34.1) (2026-07-31)


### Fixed

* **ratings:** version the ratings cache by MediaMeta shape ([aa25ef5](https://github.com/IbbyLabs/XRDB/commit/aa25ef558676402565316b31b8d3d63653c70a78))

## [3.34.0](https://github.com/IbbyLabs/XRDB/compare/v3.33.1...v3.34.0) (2026-07-31)


### Added

* **badges:** add a mid/post-credits stinger badge (FR-100) ([be0b2a8](https://github.com/IbbyLabs/XRDB/commit/be0b2a80073701bccbb17a57e1def4e1194c4022))

## [3.33.1](https://github.com/IbbyLabs/XRDB/compare/v3.33.0...v3.33.1) (2026-07-31)


### Fixed

* **awards:** read the win/nominate verdict from the leading clause only ([5891b23](https://github.com/IbbyLabs/XRDB/commit/5891b23803d9c876c7aa2d525aa1db8b6cd6b526))

## [3.33.0](https://github.com/IbbyLabs/XRDB/compare/v3.32.0...v3.33.0) (2026-07-31)


### Added

* **stremio:** option to strip Cinemeta's IMDb rating (FR-82) ([2622739](https://github.com/IbbyLabs/XRDB/commit/262273944923cc97d735aa9a2a62cc039ac076b9))

## [3.32.0](https://github.com/IbbyLabs/XRDB/compare/v3.31.0...v3.32.0) (2026-07-31)


### Added

* **badges:** add an Oscar/Emmy awards badge (FR-90) ([c3c41e0](https://github.com/IbbyLabs/XRDB/commit/c3c41e0e4c01762f7c075946b7be0609b386a504))

## [3.31.0](https://github.com/IbbyLabs/XRDB/compare/v3.30.1...v3.31.0) (2026-07-31)


### Added

* **templates:** add Cinematic and Library presets (FR-84, FR-33) ([380cf8d](https://github.com/IbbyLabs/XRDB/commit/380cf8df76fe6be131d6f4e8f2c2177c8fa46566))

## [3.30.1](https://github.com/IbbyLabs/XRDB/compare/v3.30.0...v3.30.1) (2026-07-31)


### Fixed

* **ratings:** don't let an owner key's success clear the shared cooldown ([30d9baf](https://github.com/IbbyLabs/XRDB/commit/30d9baf1bfd5742b3008f1a8ebacaa1657253a4b))

## [3.30.0](https://github.com/IbbyLabs/XRDB/compare/v3.29.4...v3.30.0) (2026-07-30)


### Added

* **observability:** log when a ratings source is rate-limited ([df086f8](https://github.com/IbbyLabs/XRDB/commit/df086f8b151323986a55e5fc706a8521af892051))

## [3.29.4](https://github.com/IbbyLabs/XRDB/compare/v3.29.3...v3.29.4) (2026-07-30)


### Fixed

* **preview:** apply a profile's provider keys, refresh on a key change ([c71818f](https://github.com/IbbyLabs/XRDB/commit/c71818f49371bb7afad51e8a08152e15ba52aad9))

## [3.29.3](https://github.com/IbbyLabs/XRDB/compare/v3.29.2...v3.29.3) (2026-07-30)


### Fixed

* **health:** stop counting non-anime titles as source failures ([7989a8c](https://github.com/IbbyLabs/XRDB/commit/7989a8c1262dc9651740919f9fed7635309013b8))
* **ratings:** don't let an owner key's failure set the shared cooldown ([e1f8f26](https://github.com/IbbyLabs/XRDB/commit/e1f8f26ea902f92197f140360d7c559595effa4c))
* **ratings:** let an owner key bypass the shared key's cooldown ([151d4c9](https://github.com/IbbyLabs/XRDB/commit/151d4c9268b82486162fbbb66d060f79f4afefc2))

## [3.29.2](https://github.com/IbbyLabs/XRDB/compare/v3.29.1...v3.29.2) (2026-07-30)


### Fixed

* **ratings:** keep remembered ratings across restarts ([863a616](https://github.com/IbbyLabs/XRDB/commit/863a616895ec896a3836eecdb9212cb0f5ee818f))
* **ratings:** write the ratings snapshot before the process exits ([b410859](https://github.com/IbbyLabs/XRDB/commit/b410859faf3115014c6e3dce071f5298ddb1313b))

## [3.29.1](https://github.com/IbbyLabs/XRDB/compare/v3.29.0...v3.29.1) (2026-07-30)


### Fixed

* **ratings:** resolve the title kind when the request omits type ([25c97bc](https://github.com/IbbyLabs/XRDB/commit/25c97bc6c244282ff30218df9c9021c05a611b3a))

## [3.29.0](https://github.com/IbbyLabs/XRDB/compare/v3.28.0...v3.29.0) (2026-07-30)


### Added

* **cache:** warm an addon's catalogues on a schedule (FR-114) ([e3d15a2](https://github.com/IbbyLabs/XRDB/commit/e3d15a2701e8651ba75ff21ecb124dde838b49fa))

## [3.28.0](https://github.com/IbbyLabs/XRDB/compare/v3.27.0...v3.28.0) (2026-07-30)


### Added

* **artwork:** allow Kitsu as an artwork source for anime (FR-63) ([e819ded](https://github.com/IbbyLabs/XRDB/commit/e819ded2c8cc6b1ee4083d3c25e0e9020089c492))

## [3.27.0](https://github.com/IbbyLabs/XRDB/compare/v3.26.0...v3.27.0) (2026-07-30)


### Added

* **configurator:** save an open profile as it is edited (FR-71) ([4a0ec50](https://github.com/IbbyLabs/XRDB/commit/4a0ec5030021806a99163e9e34997466fb5a8f1f))

## [3.26.0](https://github.com/IbbyLabs/XRDB/compare/v3.25.0...v3.26.0) (2026-07-30)


### Added

* **ratings:** take the Common Sense age rating from MDBList (FR-107) ([70c9683](https://github.com/IbbyLabs/XRDB/commit/70c9683687269da30511fe6e2207585d829f39b2))

## [3.25.0](https://github.com/IbbyLabs/XRDB/compare/v3.24.0...v3.25.0) (2026-07-30)


### Added

* **artwork:** pick the art provider per kind of title (FR-18) ([db28c59](https://github.com/IbbyLabs/XRDB/commit/db28c5913de4279858a7b84f668349aab7b9fe87))

## [3.24.0](https://github.com/IbbyLabs/XRDB/compare/v3.23.0...v3.24.0) (2026-07-30)


### Added

* **ratings:** anchor the badge row to its edge (FR-99) ([84a6f08](https://github.com/IbbyLabs/XRDB/commit/84a6f0826f3ef8b8ccb5c6c969e1d1bbe4fd4404))


### Fixed

* **ratings:** resolve the anime kind when an anime override is set ([60c18d2](https://github.com/IbbyLabs/XRDB/commit/60c18d2b3c186b457229c72bbd9be46b471544cd))

## [3.23.0](https://github.com/IbbyLabs/XRDB/compare/v3.22.0...v3.23.0) (2026-07-30)


### Added

* **ratings:** glyph marks on the aggregate pills (FR-7, FR-89) ([fb56895](https://github.com/IbbyLabs/XRDB/commit/fb56895f2895cdd7f5ece7fda270af50f025b71d))

## [3.22.0](https://github.com/IbbyLabs/XRDB/compare/v3.21.0...v3.22.0) (2026-07-30)


### Added

* **overlays:** add an info line with age rating, year and genre ([9d4c62f](https://github.com/IbbyLabs/XRDB/commit/9d4c62f00d9f9d3a9064a64e017ceaf278266915))
* **ratings:** allow rating sources per kind of title ([5207312](https://github.com/IbbyLabs/XRDB/commit/5207312e42eccb4a949969e5835ab5a0aa44458b))


### Fixed

* **overlays:** stack the info line above the rating strip ([d0a4b86](https://github.com/IbbyLabs/XRDB/commit/d0a4b863749a99d8cf179d605e969358547ed1c0))
* **ratings:** fetch every source a per-type override may name ([7a52777](https://github.com/IbbyLabs/XRDB/commit/7a52777bb3f2ec557ee6014701bfc5bbd81ad94a))
* **ratings:** key a render by the title kind for per-type overrides ([38370d2](https://github.com/IbbyLabs/XRDB/commit/38370d256ac88315b1e8233b153ea76a814550d5))

## [3.21.0](https://github.com/IbbyLabs/XRDB/compare/v3.20.0...v3.21.0) (2026-07-30)


### Added

* **badges:** raise the provider and quality scale ceiling to 400 ([7d9b5ff](https://github.com/IbbyLabs/XRDB/commit/7d9b5fff20c2038941a0a9b224e5e759f602af29))
* **ratings:** make the score pill accent outline width configurable ([6763295](https://github.com/IbbyLabs/XRDB/commit/67632953e479039b0019237512961c02e676d782))

## [3.20.0](https://github.com/IbbyLabs/XRDB/compare/v3.19.0...v3.20.0) (2026-07-30)


### Added

* **artwork:** add a fallback artwork language (FR-120) ([9ce23a6](https://github.com/IbbyLabs/XRDB/commit/9ce23a6e7e1aa616a541e1c875ede8c3d09ab893))


### Fixed

* **anime:** accept a type token in front of an anime id ([6871f9a](https://github.com/IbbyLabs/XRDB/commit/6871f9aebd1c177664a1130cce8ae69012b0b6d6))
* **anime:** strip the type token before the episode tail split ([261e594](https://github.com/IbbyLabs/XRDB/commit/261e594354e5255a0f84dd4cff2af5d3cab63136))
* **artwork:** accept the scheme and type token in either order ([cde12d6](https://github.com/IbbyLabs/XRDB/commit/cde12d68555e87fcb96b03414ebb875c993c3c35))

## [3.19.0](https://github.com/IbbyLabs/XRDB/compare/v3.18.1...v3.19.0) (2026-07-30)


### Added

* **ratings:** expose badge density and capsule outline ([156b8e4](https://github.com/IbbyLabs/XRDB/commit/156b8e45f650c96b36145738ae47b341af571370))


### Fixed

* **artwork:** resolve a token-prefixed IMDb id as an IMDb id ([575e711](https://github.com/IbbyLabs/XRDB/commit/575e711d1e026427ac052ee2c0c93dcff12e6268))
* **stremio:** emit a semver manifest version (BUG-173) ([1db5d3b](https://github.com/IbbyLabs/XRDB/commit/1db5d3b8afec4548b24a49aae716385e97bdf858))

## [3.18.1](https://github.com/IbbyLabs/XRDB/compare/v3.18.0...v3.18.1) (2026-07-30)


### Fixed

* **configurator:** keep the content type when IMDb lookup finds nothing ([59c446c](https://github.com/IbbyLabs/XRDB/commit/59c446ce9a0fda99e41987e3e89f8215cb15c384))

## [3.18.0](https://github.com/IbbyLabs/XRDB/compare/v3.17.2...v3.18.0) (2026-07-30)


### Added

* **ratings:** add ringScale to resize the rating ring (BUG-164) ([5b89f8a](https://github.com/IbbyLabs/XRDB/commit/5b89f8aecf8a5b666f3c783751caa8cb27daa2ed))
* **ratings:** outline provider logos so they read on any art (BUG-155) ([850c5e3](https://github.com/IbbyLabs/XRDB/commit/850c5e33096ad1ba5d7cdff9a3f54e832f2c999c))


### Fixed

* **artwork:** match images on the base language subtag (BUG-163) ([2d32568](https://github.com/IbbyLabs/XRDB/commit/2d3256844f2d93a95ae637a86fa8e766da3b1f7e))
* **cache:** key ratings and badges by configured order (BUG-167) ([0cd20f5](https://github.com/IbbyLabs/XRDB/commit/0cd20f57db274630aef0ea06ea76720872934908))
* **configurator:** escape the logo outline hint ([a39084d](https://github.com/IbbyLabs/XRDB/commit/a39084d25a29020ac55c50f2b23cfc65afd1f2d5))


### Documentation

* **context:** record rating order, badge caps and language tags ([a1be3fa](https://github.com/IbbyLabs/XRDB/commit/a1be3fa59ffaa6f30d194e42ff5dd4c4f2112bbb))

## [3.17.2](https://github.com/IbbyLabs/XRDB/compare/v3.17.1...v3.17.2) (2026-07-30)


### Fixed

* **artwork:** match the logo language on English originals (BUG-172) ([908846a](https://github.com/IbbyLabs/XRDB/commit/908846abd6239483c681c4a7313ad1bc0c563357))

## [3.17.1](https://github.com/IbbyLabs/XRDB/compare/v3.17.0...v3.17.1) (2026-07-30)


### Fixed

* **artwork:** stop drawing the logo over art that has a title (BUG-171) ([776e91f](https://github.com/IbbyLabs/XRDB/commit/776e91fb5fc5d32df398b7e8f571c2087dd9c92a))
* **logging:** embed tzdata so timestamps use the configured zone ([bdb6a5b](https://github.com/IbbyLabs/XRDB/commit/bdb6a5b43fdc07fe0397be39a1370ccc85b25ff8))

## [3.17.0](https://github.com/IbbyLabs/XRDB/compare/v3.16.1...v3.17.0) (2026-07-30)


### Added

* **logo:** size and place the title logo overlay (FR-126) ([598a680](https://github.com/IbbyLabs/XRDB/commit/598a680193fec8dc5e0e0c54589479b237df2cb3))

## [3.16.1](https://github.com/IbbyLabs/XRDB/compare/v3.16.0...v3.16.1) (2026-07-30)


### Fixed

* **ui:** keep the pill controls when the badge strip is hidden ([a892305](https://github.com/IbbyLabs/XRDB/commit/a892305611f26c1425a09b2b94d2e7ec5c234fea))
* **ui:** name the real cause when search or shuffle fails ([60071a2](https://github.com/IbbyLabs/XRDB/commit/60071a26a62a57d840890b1ff1e44be0f6daf203))
* **ui:** reach the score colour controls without the aggregate bar ([904ba25](https://github.com/IbbyLabs/XRDB/commit/904ba25fd1993e98ff0cc397e36328a367f36598))


### Documentation

* **compose:** correct the minimal pill accent comment ([6717ddc](https://github.com/IbbyLabs/XRDB/commit/6717ddca357c8787c77d0895fa7b7a64af1f5b44))
* **context:** say where the pill controls live ([a62ae38](https://github.com/IbbyLabs/XRDB/commit/a62ae38570b51497f87faedeab748271b484a22c))

## [3.16.0](https://github.com/IbbyLabs/XRDB/compare/v3.15.1...v3.16.0) (2026-07-29)


### Added

* **providers:** size and place the where to watch chips ([6fcd788](https://github.com/IbbyLabs/XRDB/commit/6fcd788f7bc1f94212538bf406c655b7b9f4cb2e))


### Fixed

* **cache:** key the render cache on the provider chip controls ([ccbd5c1](https://github.com/IbbyLabs/XRDB/commit/ccbd5c1c8ccf1fbdf93d830a4a343c9a294aa64b))

## [3.15.1](https://github.com/IbbyLabs/XRDB/compare/v3.15.0...v3.15.1) (2026-07-29)


### Fixed

* **ratings:** trace the pill outline instead of its bounding box ([54d2a2d](https://github.com/IbbyLabs/XRDB/commit/54d2a2df619b22fbbca77fb0e5b920225ef10507))

## [3.15.0](https://github.com/IbbyLabs/XRDB/compare/v3.14.0...v3.15.0) (2026-07-29)


### Added

* **ratings:** outline a label-less score pill in its accent colour ([abd3928](https://github.com/IbbyLabs/XRDB/commit/abd3928771c8d68c337781bf085338d65f3485d6))

## [3.14.0](https://github.com/IbbyLabs/XRDB/compare/v3.13.0...v3.14.0) (2026-07-29)


### Added

* **ratings:** let the score pills take scale, offsets and a position ([f252599](https://github.com/IbbyLabs/XRDB/commit/f252599d001708cd9d27c2e09c2724e0d32138f2))


### Fixed

* **trending:** match a trending title requested by its IMDb id ([c6b31d2](https://github.com/IbbyLabs/XRDB/commit/c6b31d218804a665aabbe8f69142e49ad9b6d203))


### Documentation

* **context:** cover pill fine tuning and trending by tt id ([8948578](https://github.com/IbbyLabs/XRDB/commit/894857816dcc0a74b9787029cd2791dca2fa373c))

## [3.13.0](https://github.com/IbbyLabs/XRDB/compare/v3.12.0...v3.13.0) (2026-07-28)


### Added

* **quality:** always check a quality badge against what the title has ([876dd27](https://github.com/IbbyLabs/XRDB/commit/876dd27aab0d14d7f4488bd3bb92bd6b188f8039))

## [3.12.0](https://github.com/IbbyLabs/XRDB/compare/v3.11.0...v3.12.0) (2026-07-28)


### Added

* **context:** publish a product summary the community bot reads ([ebe0971](https://github.com/IbbyLabs/XRDB/commit/ebe0971f11bbffee13eab536a73d362f883d70d8))


### Fixed

* **context:** stamp a release tag and stop rewriting the timestamp ([a1d7eea](https://github.com/IbbyLabs/XRDB/commit/a1d7eeaf9aa572b7dc98152e0a6157a65c13ddc3))


### Performance

* **quality:** ask the stream addon alongside the artwork fetch ([c38113b](https://github.com/IbbyLabs/XRDB/commit/c38113b0c2938d7a30e256f01cae481d33033978))

## [3.11.0](https://github.com/IbbyLabs/XRDB/compare/v3.10.1...v3.11.0) (2026-07-28)


### Added

* **quality:** draw quality badges only for releases that exist ([0138b68](https://github.com/IbbyLabs/XRDB/commit/0138b68290ccaaef9643781fe5b4c0144bc55fc0))


### Fixed

* **migrate:** v2 streamBadges is the quality check, not streaming chips ([175e6ea](https://github.com/IbbyLabs/XRDB/commit/175e6ead6417abb80a9ac042ac0eb92ea059b9f5))
* **quality:** read the stream description when detecting qualities ([5df51e9](https://github.com/IbbyLabs/XRDB/commit/5df51e954f3e78bf6d1df47c74f63f3ef7c1cf5b))


### Documentation

* **configurator:** say quality badges are not detected from the title ([008d09c](https://github.com/IbbyLabs/XRDB/commit/008d09c27516c0f51c51671bd6cec4521375ea5c))

## [3.10.1](https://github.com/IbbyLabs/XRDB/compare/v3.10.0...v3.10.1) (2026-07-27)


### Fixed

* **tmdb:** resolve a duplicate IMDb id to the right record ([5d4f392](https://github.com/IbbyLabs/XRDB/commit/5d4f392f9c86ac4c0a355c3c2233d2db24709102))

## [3.10.0](https://github.com/IbbyLabs/XRDB/compare/v3.9.1...v3.10.0) (2026-07-27)


### Added

* **artwork:** add an original-language option and missing codes ([9632b2a](https://github.com/IbbyLabs/XRDB/commit/9632b2a98590e23cf8cac267589b3bb58dd6f8b2))


### Fixed

* **cache:** cap the TTL of a render missing a rating badge ([7e7d7ae](https://github.com/IbbyLabs/XRDB/commit/7e7d7ae2c54e14873cc403a49fb9dbce8763ec54))
* **cache:** only a throttled source shortens a render's TTL ([a861ed0](https://github.com/IbbyLabs/XRDB/commit/a861ed0967b369c8498a825ae00bd8c5910c9444))

## [3.9.1](https://github.com/IbbyLabs/XRDB/compare/v3.9.0...v3.9.1) (2026-07-27)


### Fixed

* **provider:** stop Fanart serving a movie record for a series (BUG-168) ([17e9e6b](https://github.com/IbbyLabs/XRDB/commit/17e9e6b233aec2331fff0b939f094edade3fef24))
* **provider:** verify Fanart records by TMDB id, not title (BUG-168) ([773cf2b](https://github.com/IbbyLabs/XRDB/commit/773cf2bfe0cab6060529645dca1b3363bb1b88db))

## [3.9.0](https://github.com/IbbyLabs/XRDB/compare/v3.8.3...v3.9.0) (2026-07-27)


### Added

* **compose:** draw the genre badge the way v2 did ([be7f3c2](https://github.com/IbbyLabs/XRDB/commit/be7f3c242f1e2e7e486d325cd45bd9b85b0b092c))

## [3.8.3](https://github.com/IbbyLabs/XRDB/compare/v3.8.2...v3.8.3) (2026-07-27)


### Performance

* **compose:** cache each source's ratings per title ([01d1195](https://github.com/IbbyLabs/XRDB/commit/01d11952ec32f44b5a2d34b151a55b4d48c56d9a))
* **provider:** stop retrying a source that has spent its quota ([c854bc2](https://github.com/IbbyLabs/XRDB/commit/c854bc2c38b3c849cc684ac5c176f5a9d9284ddb))
* **simkl:** resolve a title's SIMKL id once ([b8504f5](https://github.com/IbbyLabs/XRDB/commit/b8504f5749dd7632187d2cd3867c0e67067d55b7))

## [3.8.2](https://github.com/IbbyLabs/XRDB/compare/v3.8.1...v3.8.2) (2026-07-27)


### Performance

* **provider:** stop a rate-limited source from holding up a render ([2520073](https://github.com/IbbyLabs/XRDB/commit/25200736e5dae02ee8c22efbc9568326f2039976))

## [3.8.1](https://github.com/IbbyLabs/XRDB/compare/v3.8.0...v3.8.1) (2026-07-26)


### Fixed

* **provider:** keep credentials out of transport error logs ([5e43f0d](https://github.com/IbbyLabs/XRDB/commit/5e43f0d4446971a759dc8cc8ffc556ff1ffef3f3))


### Performance

* **compose:** only fetch the rating sources a render asked for ([425fcd3](https://github.com/IbbyLabs/XRDB/commit/425fcd3c0e59473143e91453fe37ccc1f1186f42))

## [3.8.0](https://github.com/IbbyLabs/XRDB/compare/v3.7.4...v3.8.0) (2026-07-26)


### Added

* **compose:** add a switch to hide every quality badge ([6a15b4f](https://github.com/IbbyLabs/XRDB/commit/6a15b4fbcc926f8c224c192ac71d1eb301241b39))

## [3.7.4](https://github.com/IbbyLabs/XRDB/compare/v3.7.3...v3.7.4) (2026-07-26)


### Fixed

* **web:** fold badge token aliases when loading a config ([820d83e](https://github.com/IbbyLabs/XRDB/commit/820d83e74599b606d17acc8b80fa39e523eaf5ab))
* **web:** mask the render key in the install URL patterns ([9c6480c](https://github.com/IbbyLabs/XRDB/commit/9c6480cf5b285db432734471835d82d39e1dc8fb))

## [3.7.3](https://github.com/IbbyLabs/XRDB/compare/v3.7.2...v3.7.3) (2026-07-26)


### Fixed

* **web:** build install URLs from the item id, not the IMDb id ([7642298](https://github.com/IbbyLabs/XRDB/commit/76422988aa552b3df5cd6813868619b373845974))

## [3.7.2](https://github.com/IbbyLabs/XRDB/compare/v3.7.1...v3.7.2) (2026-07-26)


### Fixed

* **config:** treat a zero badge cap as no cap ([4af534f](https://github.com/IbbyLabs/XRDB/commit/4af534f986fa8da62780ef7e1f094e06ec33f187))

## [3.7.1](https://github.com/IbbyLabs/XRDB/compare/v3.7.0...v3.7.1) (2026-07-26)


### Fixed

* **compose:** draw a plate behind shaped rating icons ([b34a70a](https://github.com/IbbyLabs/XRDB/commit/b34a70a42522ec909f078f0506b8a8a453c97756))
* **web:** offer every quality badge the renderer draws ([0bcad4f](https://github.com/IbbyLabs/XRDB/commit/0bcad4f5aed2475abda046fef7bb6664145cfbc1))

## [3.7.0](https://github.com/IbbyLabs/XRDB/compare/v3.6.0...v3.7.0) (2026-07-26)


### Added

* **compose:** accept MAL, AniList and Kitsu ids ([855cde2](https://github.com/IbbyLabs/XRDB/commit/855cde2c0ed47f1a2c19a22b0c2f4fb074d73be1))

## [3.6.0](https://github.com/IbbyLabs/XRDB/compare/v3.5.4...v3.6.0) (2026-07-26)


### Added

* **compose:** colour the aggregate rating pill by its score ([d5b8b25](https://github.com/IbbyLabs/XRDB/commit/d5b8b255375194b1b3dd76d34d7b09a74e962b3d))


### Fixed

* **compose:** give the square and clean genre styles their own look ([2eba985](https://github.com/IbbyLabs/XRDB/commit/2eba9852c9853d37517332e61cb9c5c609bf52ee))
* **config:** fall back to the poster surface, not stock defaults ([1bed50c](https://github.com/IbbyLabs/XRDB/commit/1bed50c0f0c340b6d2398883d4cba526ea67ccb1))
* **migrate:** map v2's glass rating style onto pill ([1494b73](https://github.com/IbbyLabs/XRDB/commit/1494b73920d759d0305b7e9e8464bf8a3162cb9c))
* **web:** name the right surfaces in the scope notice ([92764fe](https://github.com/IbbyLabs/XRDB/commit/92764fe26637ac1dce458cf78c3961e39a1c96b7))
* **web:** preview thumbnails as an episode ([58d3817](https://github.com/IbbyLabs/XRDB/commit/58d38176fa2184e5718a5c60120efe4f6f565b4f)), closes [#65](https://github.com/IbbyLabs/XRDB/issues/65)

## [3.5.4](https://github.com/IbbyLabs/XRDB/compare/v3.5.3...v3.5.4) (2026-07-26)


### Fixed

* **compose:** draw the trending badge only for trending titles ([7f2ae1a](https://github.com/IbbyLabs/XRDB/commit/7f2ae1a28802490f66f58a7d421951223cc02fbb))

## [3.5.3](https://github.com/IbbyLabs/XRDB/compare/v3.5.2...v3.5.3) (2026-07-26)


### Fixed

* **config:** read the v2 credential names as a fallback ([f97cdf7](https://github.com/IbbyLabs/XRDB/commit/f97cdf7d5d58c00a445e3ec3d095e545273688a9))

## [3.5.2](https://github.com/IbbyLabs/XRDB/compare/v3.5.1...v3.5.2) (2026-07-25)


### Fixed

* **compose:** resolve non-IMDb ids before asking rating sources ([22f548c](https://github.com/IbbyLabs/XRDB/commit/22f548ca496b76ae48601ce71246f8895bc805ba))
* **server:** surface AIOMetadata credential errors ([c37e755](https://github.com/IbbyLabs/XRDB/commit/c37e7554d5af25b36d69efceb4f8a5ec8e2db4fb))

## [3.5.1](https://github.com/IbbyLabs/XRDB/compare/v3.5.0...v3.5.1) (2026-07-25)


### Fixed

* **compose:** size corner overlays to the canvas ([7d3432e](https://github.com/IbbyLabs/XRDB/commit/7d3432ed3ee3dd9a5177598d4627a3357f63d0c3))
* **web:** make the SIMKL source logo visible on the dark panel ([4608369](https://github.com/IbbyLabs/XRDB/commit/4608369d852d5a317162d585b1cdc980731ee610))

## [3.5.0](https://github.com/IbbyLabs/XRDB/compare/v3.4.0...v3.5.0) (2026-07-25)


### Added

* **compose:** order ratings and size badges to the canvas ([6a0928b](https://github.com/IbbyLabs/XRDB/commit/6a0928b60b8489e324714aee170ff1623b9eeb31))


### Fixed

* **build:** restore the internal/ui/dist placeholder ([5642e76](https://github.com/IbbyLabs/XRDB/commit/5642e76882473ae9de9b296ab0f8163aaf825e45))
* **web:** name the configured quality-badge position in the hint ([612a399](https://github.com/IbbyLabs/XRDB/commit/612a399415b9d25fdb23cfbe1d6276065677f87b))

## [3.4.0](https://github.com/IbbyLabs/XRDB/compare/v3.3.1...v3.4.0) (2026-07-25)


### Added

* **render:** raise the badge scale ceiling and add two stacked toggles ([dce16e1](https://github.com/IbbyLabs/XRDB/commit/dce16e1defcffd2b4a7100b3103482a68c1d01ca)), closes [#8](https://github.com/IbbyLabs/XRDB/issues/8)
* **web:** make the keys page per-user and move server keys into admin ([84cfc48](https://github.com/IbbyLabs/XRDB/commit/84cfc48377eb9b77093695714d713aed0bd39565))


### Fixed

* **web:** point non-admins at their own profile API keys ([e01fd82](https://github.com/IbbyLabs/XRDB/commit/e01fd822ab11485f87663ea009b693b02c9264a5))

## [3.3.1](https://github.com/IbbyLabs/XRDB/compare/v3.3.0...v3.3.1) (2026-07-25)


### Fixed

* **config:** read a v2 badge list as tiles plus its features ([da77888](https://github.com/IbbyLabs/XRDB/commit/da778886262c9a6f78dc3dbe09c70255358e8e00))

## [3.3.0](https://github.com/IbbyLabs/XRDB/compare/v3.2.0...v3.3.0) (2026-07-25)


### Added

* **profile:** encrypt provider keys at rest and check them on save ([e9194a0](https://github.com/IbbyLabs/XRDB/commit/e9194a0e685735baa10cb6f4cd4f1700f4c9f808))
* **profile:** let an owner supply their own provider API keys ([128d8df](https://github.com/IbbyLabs/XRDB/commit/128d8df47ebf476e712b6161d89f055ca64d2e0e))
* **render:** add the no-background and tile rating badge styles ([082c017](https://github.com/IbbyLabs/XRDB/commit/082c0179694af8bab04e4c04a1af3de10050478b))
* **render:** add the stacked rating badge style ([b5afd47](https://github.com/IbbyLabs/XRDB/commit/b5afd47e748f66eda188d4971b08d36b0b28ce15))
* **render:** draw the left, right and top-bottom rating layouts ([92630d4](https://github.com/IbbyLabs/XRDB/commit/92630d45fe8c3f0e9c94559d773b2878feb1c71d))


### Fixed

* **config:** accept the badge placement spellings a v2 config uses ([236de0e](https://github.com/IbbyLabs/XRDB/commit/236de0e2fb2c992a991aae7d2c55db3aaa070f47))
* **config:** honour more v2 rating and badge settings ([2097c86](https://github.com/IbbyLabs/XRDB/commit/2097c8660ff4deac952b8e5223245fa3cd968e06))
* **config:** let an empty rating selection mean no rating badges ([d3764e1](https://github.com/IbbyLabs/XRDB/commit/d3764e199ef4f2dcf78603c1bb3ed1029feee863))
* **config:** map the remaining v2 enum spellings ([9d0d883](https://github.com/IbbyLabs/XRDB/commit/9d0d883540f6f06fcf08958cb1a778e0ffe08a99))
* **migrate:** carry an empty v2 list as an empty selection ([caf0fab](https://github.com/IbbyLabs/XRDB/commit/caf0fabf47d50d05de19ad6398f3bae9952f9291))
* **server:** accept v2-shaped artwork ids ([26efe14](https://github.com/IbbyLabs/XRDB/commit/26efe144b444dd83c705a9b567280a6e0211cc94))
* **server:** capitalize a refused-save message for display ([3dd7f80](https://github.com/IbbyLabs/XRDB/commit/3dd7f807fc7461f6f24ff429cc121a4784b20a87))
* **web:** mark quality badges a higher format already covers ([be96161](https://github.com/IbbyLabs/XRDB/commit/be9616121d0465b382b992e9975cecea33414431))

## [3.2.0](https://github.com/IbbyLabs/XRDB/compare/v3.1.0...v3.2.0) (2026-07-25)


### Added

* **web,server:** convert a v2 config from the configurator ([5624b2d](https://github.com/IbbyLabs/XRDB/commit/5624b2dd216e128e1a60c17097ae3789c951e205))


### Fixed

* **ci:** tag :latest during the release build ([3ba8948](https://github.com/IbbyLabs/XRDB/commit/3ba89484541d7530f5995c8382f2bf00d053dbb3))
* **migrate:** read v2 values that were stored as strings ([878f297](https://github.com/IbbyLabs/XRDB/commit/878f297c931a8cffe62dc0a224c80b42f4833485))

## [3.1.0](https://github.com/IbbyLabs/XRDB/compare/v3.0.0...v3.1.0) (2026-07-25)


### Changed

* Releases are now cut automatically from conventional commits, so the version
  and this changelog no longer need writing by hand ([5dd39c0](https://github.com/IbbyLabs/XRDB/commit/5dd39c0afaa5a673bc66e44089511c98c23b7f84))

## [Unreleased]

<a id="v3-0-0"></a>

## [v3.0.0] - 2026-07-25

v3 is a ground-up rewrite. It is a single Go binary with the configurator
embedded, replacing the v2 stack, and it listens on port **8787** rather than
3000. Profiles do not carry over automatically — see the
[migration guide](docs/migrating-to-v3.md).

### Breaking

- Artwork is served as **JPEG** by default instead of PNG, at a smaller default
  size. A poster is roughly 38 KB rather than 2 MB, which brings it inside
  Stremio's 100 KB limit and under its 50 KB recommendation. Logos stay PNG so
  transparency is preserved. The previous dimensions remain available as the
  `normal`, `large` and `4k` size tiers.
- The container listens on `8787` and stores data under `/data`.
- Forwarded headers (`X-Forwarded-*`, `CF-Connecting-IP`) are now only believed
  from a trusted proxy. The default covers loopback and the private ranges, so
  an ordinary reverse-proxy setup is unaffected; see `XRDB_TRUSTED_PROXIES`.


### Added

- Official rating-provider logos on badges, with pill/square/glass styles and dark/light badge themes
- Six switchable UI themes (Midnight, Violet, Emerald, Ember, Crimson, Slate)
- Title search, trending shuffle, and pinned preview items in the configurator
- Profile aliases (memorable lowercase handles), server-generated IDs, and password-protected editing
- One-click AIOMetadata install plus manual URL patterns (Install tab)
- Cinemeta artwork provider (no key required) and WebP source decoding
- Artwork language / text-preference selection (TMDB + Fanart) and large/4K output sizes
- Per-output-size badge scaling and multi-row badge wrapping
- Admin key gate for the Admin and Integrations pages
- Title search/trending/lookup and AIOMetadata install API endpoints; permissive CORS
- `make dev` one-command local stack; environment reference (`variables.md`), `env.template`, and v2→v3 migration guide
- Stremio addon that can be installed against a saved profile
  (`/stremio/c/{profile}/manifest.json`), with the install URL shown in the
  configurator
- RPDB-compatible artwork URLs, so moving from RPDB is a hostname swap
- Folder-writer mode: writes `poster.jpg`, `fanart.jpg` and `clearlogo.png` next
  to your media for Plex, Jellyfin, Emby and Kodi. Off by default, with a dry
  run and an optional schedule
- Jellyfin image-provider plugin, offering artwork by URL with nothing written
  into the library
- Top-rated film ranking badge, computed locally from the IMDb dataset (opt-in)
- Vote counts alongside rating badges, where the source reports them
- Per-source health at `GET /api/admin/sources`, showing when a rating source is
  degraded and being served from cache
- Cache invalidation: `DELETE /api/admin/cache`, all entries or one
- `Cache-Control` and `ETag` on renders, with `If-None-Match` answered as 304
- A profile version token in artwork URLs, so editing a profile refreshes art in
  clients that cache images regardless of TTL
- Per-client setup guides, a contributing guide, and issue templates

### Fixed

- Anime ratings (MyAnimeList, AniList, Kitsu) never rendered: the pipeline
  passed IMDb/TMDB IDs straight to the anime providers, which only accept
  their own ID space. A new anime ID mapper translates IDs via a disk-cached
  [Fribb/anime-lists](https://github.com/Fribb/anime-lists) dataset with a
  live API fallback — replacing the v2 approach that depended on a single
  third-party mapping host (now offline with a DNS failure)
- Fanart.tv rejected IMDb tt-IDs (every configurator render) and misrouted movie backdrops
- Thumbnails now prefer backdrop artwork over center-cropped posters
- Overlay metadata (age/genre/providers) backfills from TMDB when the artwork source lacks it
- Hydration mismatch from storage reads during first render (React #418)
- Dev-mode builds no longer break on the Go-embed `distDir`
- Rate-limited rating sources are retried with backoff and paced per source,
  instead of silently disappearing from the badge row
- A rating source that breaks or returns nothing now falls back to its last
  known good result rather than dropping its badge

<a id="v3-0-0-beta"></a>

## [v3.0.0-beta] - 2026-06-09

### Added

- Pure-Go image render pipeline (poster, backdrop, thumbnail, logo families)
- SQLite-backed profile store with full CRUD, export, and import
- Two-tier render cache (hot + disk, 72h TTL) with admin visibility
- TMDB provider with mutex-safe concurrency
- Migration tool for importing profiles from previous XRDB installations
- REST API: render, profile management, admin metrics, cache stats
- Next.js 15 configurator with live preview, display config, and profile management
- Admin panel with request metrics, latency percentiles, and cache diagnostics
- Dark OKLCH design system, WCAG AA accessible throughout
- Docker Compose deployment with named volume for data persistence
- Multi-platform Docker images (amd64/arm64) published to GHCR
