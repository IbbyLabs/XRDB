# XRDB v3 to v4: where every option lives

Generated from v3-inventory.md by build/mapping.py. **364 of 364 option lines mapped, none unplaced**: 342 the v3 configurator draws, 20 the Go server accepts but v3 never offered (section 9 of the inventory, `exposedInV3: false` in v3-options.json), and 2 new in v4 (the FR-250 artwork controls). The parser also accepts media, silver and community-badge as quality badge styles, but they draw exactly as Tile, so they are not listed.

Changes: API 17, Added 7, Merged 5, Moved 18, Promoted 1, Renamed 8, Same 310.

186 of them are drawn in the mockups (the HTML carries `data-field` with the v3 name, so a test can grep for it). The rest belong to sections that are mapped but not mocked: Ratings, Scores, Quality and Streaming, Output and Profile.

Watched progress (FR-222, shipped 28 Nov) is the v3 option watchedProgress. Its default thickness is watchedBarHeight in internal/compose/watched_bar.go, listed under renderConstants in v3-options.json; watchedBarScale sets a percent of it.

v4 sections: Start · Artwork · Ratings · Scores · Badges · Quality and Streaming · Info and Progress · Output · Profile · Install, plus the Preview column and the Dock on every section.

Same = same control in the same group, in the new layout. Moved = new home. Renamed = new label or value wording. Merged = folded into another control. Promoted = out of fine tuning. Added = the server supports it but v3 never offered it; the home is a suggestion that needs a yes. API = a request-level input with no control.

One default differs between the Go parser and the configurator on purpose: the ratings order. New configs start on IMDb then TMDB; a URL with no ratings keeps TMDB first, so existing setups do not change. v3-options.json records both values under defaultConflicts.

| v3 field | v3 group | v3 label | v4 home | Change | Note | Mockup |
|---|---|---|---|---|---|---|
| `heading` | 0. | "Configurator" | Start › How It Works | Same |  |  |
| `help:howItWorks` | 0. | "New to XRDB? How this works" | Start › How It Works | Same |  | start.html |
| `notice` | 0. | (dynamic message) | Toast (any section) | Same | Shown on Start after a template. | start.html |
| `action:noticeUndo` | 0. | "Undo" | Toast › Undo | Same |  | start.html |
| `action:applyTemplate` | 1. | "Start from a template" | Start › Start From a Template | Same |  | start.html |
| `mediaType` | 2a. | "Media type" (aria) : Poster / Backdrop / Thumbnail / Logo | Preview › Surface | Same |  | badges.html, configurator.html, info.html, install.html, preview-states.html, start.html |
| `preview:image` | 2b. | img alt "{type} preview" | Preview › Stage | Same |  | badges.html, configurator.html, info.html, install.html, preview-states.html, start.html |
| `preview:errorNeedsKey` | 2b. | "This instance needs its API key" / "Enter the key under Install and the preview will load" | Preview › Stage | Same |  | preview-states.html |
| `action:openInstall` | 2b. | "Open Install" | Preview › Stage | Same |  |  |
| `preview:errorGeneric` | 2b. | "Preview unavailable" / "Check the backend is running" | Preview › Stage | Same |  | preview-states.html |
| `action:backToPreview` | 2b. | aria "Back to preview" | Dock › preview thumbnail (phone), opens the preview sheet | Merged | Replaces the floating mini preview. | badges.html, configurator.html, info.html, install.html, start.html |
| `action:fullSize` | 2c. | "Full size" | Preview › Actions | Same |  | badges.html, configurator.html, info.html, install.html, preview-states.html, start.html |
| `action:shareLook` | 2c. | "Share this look" -> "Link copied" / "Copy failed" (2 s) | Preview › Actions, and Install › Your Config | Same | Also listed with the other links on Install. | badges.html, configurator.html, info.html, install.html, preview-states.html, start.html |
| `action:saveShortcut` | 2c. | "Save" (title "Save these settings to a profile") | Dock › Save | Moved | Always in reach instead of under the preview. | badges.html, configurator.html, info.html, start.html |
| `action:undo` | 2c. | "Undo" (title "Undo the last change (Ctrl/Cmd+Z)") | Preview › Actions | Same |  | badges.html, configurator.html, info.html, install.html, preview-states.html, start.html |
| `action:redo` | 2c. | "Redo" (title "Redo (Ctrl/Cmd+Shift+Z)") | Preview › Actions | Same |  | badges.html, configurator.html, info.html, install.html, preview-states.html, start.html |
| `preview:nuvioFrame` | 2d. | "See It in Nuvio" | Preview › See It in Nuvio | Same |  | badges.html, configurator.html, info.html, install.html, preview-states.html, start.html |
| `preview:currentTitle` | 2e. | current title (title attr = id) | Preview › Title | Same |  | badges.html, configurator.html, info.html, install.html, preview-states.html, start.html |
| `action:pinTitle` | 2e. | "Pin" / "Pinned" (aria "Pin this title" / "Unpin this title") | Preview › Title | Same |  | badges.html, configurator.html, info.html, install.html, preview-states.html, start.html |
| `action:shuffle` | 2e. | "Shuffle" (aria "Shuffle to a trending title") | Preview › Title | Same |  | badges.html, configurator.html, info.html, install.html, preview-states.html, start.html |
| `mediaId` | 2e. | "Find a title" | Preview › Title | Same |  | badges.html, configurator.html, info.html, install.html, preview-states.html, start.html |
| `action:pinnedChips` | 2e. | "Pinned" | Preview › Title | Same |  | badges.html, configurator.html, info.html, install.html, preview-states.html, start.html |
| `previewEpisode` | 2e. | "Preview episode": "Season" (0–99, default 1), "Episode" (1–999, default 1) | Preview › Title | Same | Thumbnail only. |  |
| `activeTab` | 3. | Display, Ratings, then a separate row labelled "This config": Profile, Install | Section sidebar (desktop), section picker and Previous / Next (phone) | Merged | The Display / Ratings / Profile / Install tabs become ten sections. |  |
| `action:copyToAllSurfaces` | 3. | "Copy to all surfaces" | Section header › Copy to All Surfaces | Moved | Shown on every per-surface section. | badges.html, configurator.html, info.html |
| `ui:fineTuning` | 3. | "Fine tuning" | Section header › Show All Fine Tuning, plus a Fine Tuning disclosure on each card | Renamed | One global switch becomes per-card disclosures; the header switch opens them all. | badges.html, configurator.html, info.html |
| `artworkSource` | 4.1 | "Artwork source" | Artwork | Same |  | configurator.html |
| `artworkSourceMovie` | 4.1 | "Movies" | Artwork › Artwork Source › Per Type | Renamed | Value Same as Default reads Default. | configurator.html |
| `artworkSourceSeries` | 4.1 | "Series" | Artwork › Artwork Source › Per Type | Renamed | Value Same as Default reads Default. | configurator.html |
| `artworkSourceAnime` | 4.1 | "Anime" | Artwork › Artwork Source › Per Type | Renamed | Value Same as Default reads Default. | configurator.html |
| `randomPosterText` | 4.1 | "Text" | Artwork | Same |  | configurator.html |
| `randomPosterLanguage` | 4.1 | "Language" | Artwork | Same |  | configurator.html |
| `randomPosterMinVoteCount` | 4.1 | "Min votes" | Artwork | Same |  | configurator.html |
| `randomPosterMinVoteAverage` | 4.1 | "Min score" | Artwork | Same |  | configurator.html |
| `randomPosterMinWidth` | 4.1 | "Min width" | Artwork | Same |  | configurator.html |
| `randomPosterMinHeight` | 4.1 | "Min height" | Artwork | Same |  | configurator.html |
| `randomPosterFallback` | 4.1 | "Fallback" | Artwork | Same |  | configurator.html |
| `episodeArtworkMode` | 4.1 | "Episode artwork" | Artwork | Same |  | configurator.html |
| `language` | 4.1 | "Language" | Artwork | Same |  | configurator.html |
| `fallbackLanguage` | 4.1 | "Fallback language" | Artwork | Same |  | configurator.html |
| `logoCountryOnly` | 4.1 | "Logos: this country only" | Artwork | Same |  | configurator.html |
| `textPreference` | 4.1 | "Text on poster" | Artwork | Same |  | configurator.html |
| `backdropAsPoster` | 4.1 | "Use backdrop as poster" | Artwork | Same |  | configurator.html |
| `backdropLogo` | 4.1 | "Backdrop logo" | Artwork | Same |  | configurator.html |
| `logoBackground` | 4.1 | "Logo background" | Artwork | Same |  | configurator.html |
| `logoWidth` | 4.1a | "Width (%)" | Artwork › Title Logo › Fine Tuning | Same |  | configurator.html |
| `logoHeight` | 4.1a | "Height (%)" | Artwork › Title Logo › Fine Tuning | Same |  | configurator.html |
| `logoPos` | 4.1a | "Position (%)" | Artwork › Title Logo › Fine Tuning | Same |  | configurator.html |
| `logoShadowStyle` | 4.1a | "Shadow style" | Artwork › Title Logo › Fine Tuning | Same |  | configurator.html |
| `logoScrimSize` | 4.1a | "Shadow spread (%)" | Artwork › Title Logo › Fine Tuning | Same |  | configurator.html |
| `logoScrimOpacity` | 4.1a | "Shadow strength (%)" | Artwork › Title Logo › Fine Tuning | Same |  | configurator.html |
| `logoShadowOffsetX` | 4.1a | "Shadow offset X (px)" | Artwork › Title Logo › Fine Tuning | Same |  | configurator.html |
| `logoShadowOffsetY` | 4.1a | "Shadow offset Y (px)" | Artwork › Title Logo › Fine Tuning | Same |  | configurator.html |
| `logoShadowColor` | 4.1a | "Shadow colour" | Artwork › Title Logo › Fine Tuning | Same |  | configurator.html |
| `logoAnchor` | 4.1a | "Anchor to bottom" | Artwork › Title Logo › Fine Tuning | Same |  | configurator.html |
| `logoFrost` | 4.1a | "Blur behind logo" | Artwork › Title Logo › Fine Tuning | Same |  | configurator.html |
| `logoBottomMargin` | 4.1a | "Bottom margin (%)" | Artwork › Title Logo › Fine Tuning | Same |  | configurator.html |
| `bottomFadeHeight` | 4.1a | "Bottom fade height (%)" | Artwork › Title Logo › Fine Tuning | Same |  | configurator.html |
| `bottomFadeOpacity` | 4.1a | "Bottom fade opacity (%)" | Artwork › Title Logo › Fine Tuning | Same |  | configurator.html |
| `bottomFadeColor` | 4.1a | "Bottom fade colour" | Artwork › Title Logo › Fine Tuning | Same |  | configurator.html |
| `bottomBlurHeight` | 4.1a | "Bottom blur height (%)" | Artwork › Title Logo › Fine Tuning | Same |  | configurator.html |
| `bottomBlurStrength` | 4.1a | "Bottom blur strength" | Artwork › Title Logo › Fine Tuning | Same |  | configurator.html |
| `bottomBlurFeather` | 4.1a | "Bottom blur feather (%)" | Artwork › Title Logo › Fine Tuning | Same |  | configurator.html |
| `topBlurHeight` | 4.1a | "Top blur height (%)" | Artwork › Title Logo › Fine Tuning | Same |  | configurator.html |
| `topBlurStrength` | 4.1a | "Top blur strength" | Artwork › Title Logo › Fine Tuning | Same |  | configurator.html |
| `topBlurFeather` | 4.1a | "Top blur feather (%)" | Artwork › Title Logo › Fine Tuning | Same |  | configurator.html |
| `size` | 4.2 | "Resolution" | Output | Same |  |  |
| `outputFormat` | 4.2 | "Format" | Output | Same |  |  |
| `outputQuality` | 4.2 | "JPEG quality" | Output | Same |  |  |
| `badgeShadow` | 4.3 | "Badge drop shadows" | Badges › Every Badge | Moved | Cross-badge settings gathered in one card (v3 Outlines group). | badges.html |
| `ageRating` | 4.3 | "Age rating badge" | Badges › Age Rating | Same |  | badges.html |
| `ageRatingPos` | 4.3 | "Age badge position" | Badges › Age Rating | Same |  | badges.html |
| `ageRatingBadgeStyle` | 4.3 | "Style" | Badges › Age Rating › Fine Tuning | Same |  | badges.html |
| `ageRatingTileColor` | 4.3 | "Tile color" (tile) / "Border color" (others) | Badges › Age Rating › Fine Tuning | Renamed | One label, Border Colour (Accent), with a hint for the Tile style, instead of a label that changes. | badges.html |
| `ageRatingBackgroundOpacity` | 4.3 | "Background opacity (%)" | Badges › Age Rating › Fine Tuning | Same |  | badges.html |
| `ageRatingBorderWidth` | 4.3 | "Border" Off / Hairline / Custom; Custom reveals "Border width (px)" 1–6 | Badges › Age Rating › Fine Tuning | Same |  | badges.html |
| `ageRatingLabelColor` | 4.3 | "Label colour" | Badges › Age Rating › Fine Tuning | Same |  | badges.html |
| `ageRatingBorderColor` | 4.3 | "Border colour" | Badges › Age Rating › Fine Tuning | Same |  | badges.html |
| `ageRatingBorderOpacity` | 4.3 | "Border opacity (%)" | Badges › Age Rating › Fine Tuning | Same |  | badges.html |
| `ageRatingScale` | 4.3 | "Scale (%)" | Badges › Age Rating › Fine Tuning | Same |  | badges.html |
| `ageRatingOffsetX` | 4.3 | "Offset X (px)" | Badges › Age Rating › Fine Tuning | Same |  | badges.html |
| `ageRatingOffsetY` | 4.3 | "Offset Y (px)" | Badges › Age Rating › Fine Tuning | Same |  | badges.html |
| `genre` | 4.3 | "Genre badge" | Badges › Genre | Same |  | badges.html |
| `genrePos` | 4.3 | "Genre position" | Badges › Genre | Same |  | badges.html |
| `genreBadgeMode` | 4.3 | "Display" | Badges › Genre › Fine Tuning | Same |  | badges.html |
| `genreBadgeAnimeGrouping` | 4.3 | "Anime" | Badges › Genre › Fine Tuning | Same |  | badges.html |
| `genreBadgeStyle` | 4.3 | "Style" | Badges › Genre › Fine Tuning | Same |  | badges.html |
| `genreBadgeFont` | 4.3 | "Genre badge font" | Badges › Genre › Fine Tuning | Same |  | badges.html |
| `genreBadgeTileAccentColor` | 4.3 | "Tile colour" (tile) / "Border/accent colour" | Badges › Genre › Fine Tuning | Renamed | Border and Accent Colour. | badges.html |
| `genreBadgeAccent` | 4.3 | "Accent stripe" | Badges › Genre › Fine Tuning | Same |  | badges.html |
| `genreBadgeLabel` | 4.3 | "Label" | Badges › Genre › Fine Tuning | Same |  | badges.html |
| `genreBadgeCase` | 4.3 | "Case" | Badges › Genre › Fine Tuning | Same |  | badges.html |
| `genreBadgeShortNames` | 4.3 | "Short genre names" | Badges › Genre › Fine Tuning | Same |  | badges.html |
| `genreBadgeMaxGenres` | 4.3 | "How many genres" | Badges › Genre › Fine Tuning | Same |  | badges.html |
| `genreBadgeScale` | 4.3 | "Scale (%)" | Badges › Genre › Fine Tuning | Same |  | badges.html |
| `genreBadgeOffsetX` | 4.3 | "Offset X" | Badges › Genre › Fine Tuning | Same |  | badges.html |
| `genreBadgeOffsetY` | 4.3 | "Offset Y" | Badges › Genre › Fine Tuning | Same |  | badges.html |
| `genreBadgeBackgroundOpacity` | 4.3 | "Background opacity (%)" | Badges › Genre › Fine Tuning | Same |  | badges.html |
| `genreBadgeBorderWidth` | 4.3 | "Border" Off / Hairline / Custom -> "Border width (px)" 1–6 | Badges › Genre › Fine Tuning | Same |  | badges.html |
| `genreBadgeLabelColor` | 4.3 | "Label colour" | Badges › Genre › Fine Tuning | Same |  | badges.html |
| `genreBadgeBorderColor` | 4.3 | "Border colour" | Badges › Genre › Fine Tuning | Same |  | badges.html |
| `genreBadgeBorderSourceTint` | 4.3 | "Outline in the genre's colour" | Badges › Genre › Fine Tuning | Same |  | badges.html |
| `genreBadgeBorderOpacity` | 4.3 | "Border opacity (%)" | Badges › Genre › Fine Tuning | Same |  | badges.html |
| `genreFamilyColors` | 4.3 | "Genre family colours" -> per chosen family a colour + "Built-in default" (removes); "Add a family" select ("Choose a family…") | Badges › Genre › Fine Tuning | Same |  | badges.html |
| `releaseStatus` | 4.3 | "Release status badge" | Badges › Release Status | Same |  | badges.html |
| `releaseStatusPos` | 4.3 | "Release badge position" | Badges › Release Status | Same |  | badges.html |
| `releaseStatusBadgeStyle` | 4.3 | "Style" | Badges › Release Status › Fine Tuning | Same |  | badges.html |
| `releaseStatusTileColor` | 4.3 | "Tile colour" (tile) / "Border colour" | Badges › Release Status › Fine Tuning | Renamed | Border Colour (Accent), as above. | badges.html |
| `releaseStatusFont` | 4.3 | "Font" | Badges › Release Status › Fine Tuning | Same |  | badges.html |
| `releaseStatusCase` | 4.3 | "Case" | Badges › Release Status › Fine Tuning | Same |  | badges.html |
| `releaseStatusDateFormat` | 4.3 | "Date format" | Badges › Release Status › Fine Tuning | Same |  | badges.html |
| `releaseStatusLabelColor` | 4.3 | "Label colour" | Badges › Release Status › Fine Tuning | Same |  | badges.html |
| `releaseStatusBackgroundOpacity` | 4.3 | "Background opacity (%)" | Badges › Release Status › Fine Tuning | Same |  | badges.html |
| `releaseStatusBorderWidth` | 4.3 | "Border" Off / Hairline / Custom -> "Border width (px)" 1–6 | Badges › Release Status › Fine Tuning | Same |  | badges.html |
| `releaseStatusBorderColor` | 4.3 | "Border colour" | Badges › Release Status › Fine Tuning | Same |  | badges.html |
| `releaseStatusBorderOpacity` | 4.3 | "Border opacity (%)" | Badges › Release Status › Fine Tuning | Same |  | badges.html |
| `releaseStatusHideDigital` | 4.3 | "Hide once out at home" | Badges › Release Status › Fine Tuning | Same |  | badges.html |
| `releaseStatusPreferDisc` | 4.3 | "Prefer disc" | Badges › Release Status › Fine Tuning | Same |  | badges.html |
| `releaseStatusScale` | 4.3 | "Scale (%)" | Badges › Release Status › Fine Tuning | Same |  | badges.html |
| `releaseStatusOffsetX` | 4.3 | "Offset X" | Badges › Release Status › Fine Tuning | Same |  | badges.html |
| `releaseStatusOffsetY` | 4.3 | "Offset Y" | Badges › Release Status › Fine Tuning | Same |  | badges.html |
| `topRated` | 4.3 | "Top rated badge" | Badges › Top Rated | Same |  | badges.html |
| `topRatedPos` | 4.3 | "Top rated badge position" | Badges › Top Rated | Same |  | badges.html |
| `topRatedBadgeStyle` | 4.3 | "Top rated badge style" | Badges › Top Rated › Fine Tuning | Same | Select becomes the same option grid as the other badge styles. | badges.html |
| `topRatedTileColor` | 4.3 | "Top rated tile color" (tile) / "Top rated border color" | Badges › Top Rated › Fine Tuning | Renamed | Border Colour (Accent), as above. | badges.html |
| `topRatedScale` | 4.3 | "Scale (%)" | Badges › Top Rated › Fine Tuning | Same |  | badges.html |
| `topRatedOffsetX` | 4.3 | "Offset X" | Badges › Top Rated › Fine Tuning | Same |  | badges.html |
| `topRatedOffsetY` | 4.3 | "Offset Y" | Badges › Top Rated › Fine Tuning | Same |  | badges.html |
| `awards` | 4.3 | "Awards badge" | Badges › Awards | Same |  | badges.html |
| `awardsPos` | 4.3 | "Awards badge position" | Badges › Awards | Same |  | badges.html |
| `awardsScale` | 4.3 | "Scale (%)" | Badges › Awards › Fine Tuning | Same |  | badges.html |
| `awardsOffsetX` | 4.3 | "Offset X" | Badges › Awards › Fine Tuning | Same |  | badges.html |
| `awardsOffsetY` | 4.3 | "Offset Y" | Badges › Awards › Fine Tuning | Same |  | badges.html |
| `awardsBorderWidth` | 4.3 | "Awards badge border" Off / Hairline / Custom -> "Border width (px)" 1–6 | Badges › Awards › Fine Tuning | Same |  | badges.html |
| `stinger` | 4.3 | "Stinger badge" | Badges › Stinger | Same |  | badges.html |
| `stingerPos` | 4.3 | "Stinger badge position" | Badges › Stinger | Same |  | badges.html |
| `stingerScale` | 4.3 | "Scale (%)" | Badges › Stinger › Fine Tuning | Same |  | badges.html |
| `stingerOffsetX` | 4.3 | "Offset X" | Badges › Stinger › Fine Tuning | Same |  | badges.html |
| `stingerOffsetY` | 4.3 | "Offset Y" | Badges › Stinger › Fine Tuning | Same |  | badges.html |
| `trending` | 4.3 | "Trending badge" | Badges › Trending | Same |  | badges.html |
| `trendingRank` | 4.3 | "Trending rank" | Badges › Trending Rank | Merged | As above. | badges.html |
| `trendingRankPos` | 4.3 | "Trending rank position" | Badges › Trending Rank | Merged | Trending rank gets its own card; v3 drew its controls in two places (v3 note 3). | badges.html |
| `trendingRankScale` | 4.3 | "Trending rank size (%)" | Badges › Trending Rank | Merged | As above. | badges.html |
| `trendingStyle` | 4.3 | "Trending style" | Badges › Trending | Same |  | badges.html |
| `trendingTagStyle` | 4.3 | "Surface" | Badges › Trending › Fine Tuning | Same |  | badges.html |
| `trendingPos` | 4.3 | "Position" | Badges › Trending | Same |  | badges.html |
| `trendingTextColor` | 4.3 | "Text color" | Badges › Trending › Fine Tuning | Same |  | badges.html |
| `trendingAccentColor` | 4.3 | "Border color" | Badges › Trending › Fine Tuning | Same |  | badges.html |
| `trendingTileColor` | 4.3 | "Tile color" | Badges › Trending › Fine Tuning | Same |  | badges.html |
| `trendingRankBackgroundOpacity` | 4.3 | "Rank background opacity (%)" | Badges › Trending Rank › Fine Tuning | Same |  | badges.html |
| `trendingRankBorderWidth` | 4.3 | "Border" Off / Hairline / Custom -> "Border width (px)" 1–6 | Badges › Trending Rank › Fine Tuning | Same |  | badges.html |
| `trendingRankBorderColor` | 4.3 | "Border colour" | Badges › Trending Rank › Fine Tuning | Same |  | badges.html |
| `trendingRankBorderOpacity` | 4.3 | "Border opacity (%)" | Badges › Trending Rank › Fine Tuning | Same |  | badges.html |
| `trendingScale` | 4.3 | "Scale (%)" | Badges › Trending › Fine Tuning | Same |  | badges.html |
| `trendingOffsetX` | 4.3 | "Offset X" | Badges › Trending › Fine Tuning | Same |  | badges.html |
| `trendingOffsetY` | 4.3 | "Offset Y" | Badges › Trending › Fine Tuning | Same |  | badges.html |
| `noBackgroundBadgeOutlineColor` | 4.3 | "Plain-style outline" | Badges › Every Badge | Moved | Cross-badge settings gathered in one card (v3 Outlines group). | badges.html |
| `noBackgroundBadgeOutlineWidth` | 4.3 | "Outline width (px)" | Badges › Every Badge | Moved | Cross-badge settings gathered in one card (v3 Outlines group). | badges.html |
| `noBackgroundBadgeOutlineGlow` | 4.3 | "Soften the outline into a glow" | Badges › Every Badge | Moved | Cross-badge settings gathered in one card (v3 Outlines group). | badges.html |
| `badgeFrost` | 4.3 | "Frosted glass (%)" | Badges › Every Badge | Moved | Cross-badge settings gathered in one card (v3 Outlines group). | badges.html |
| `aggregateAccentWidth` | 4.3 | "Accent outline width (px)" | Badges › Every Badge | Moved | Cross-badge settings gathered in one card (v3 Outlines group). | badges.html |
| `iconOutlineColor` | 4.3 | "Logo outline" | Badges › Every Badge | Moved | Cross-badge settings gathered in one card (v3 Outlines group). | badges.html |
| `iconOutlineWidth` | 4.3 | "Logo outline width (px)" | Badges › Every Badge | Moved | Cross-badge settings gathered in one card (v3 Outlines group). | badges.html |
| `ageRatingPlaceholder` | 4.4 | "Placeholder certificate" | Badges › Age Rating | Moved | Placeholder lives with its badge. | badges.html |
| `genrePlaceholder` | 4.4 | "Placeholder genre badge" | Badges › Genre | Moved | Placeholder lives with its badge. | badges.html |
| `ratingRingPlaceholder` | 4.4 | "Placeholder rating ring" | Scores › Average Ring | Moved | Placeholder lives with the ring. |  |
| `placeholderStyle` | 4.4 | "Placeholder style" | Badges › Every Badge | Moved | Applies to every placeholder. | badges.html |
| `watchedProgress` | 4.5 | "Show watched progress on posters" | Info and Progress › Watched Progress | Same |  | info.html |
| `action:traktLink` | 4.5 | states: no saved password profile -> "Save this config to a profile with a password, then link Trakt here."; server off -> "This server is not set up to link Trakt accounts."; linked -> "Trakt is linked. Bars update within a few minutes of watching." + "Unlink Trakt"; not linked -> "Link Trakt" (warn "Trakt asked for the link to be made again." when relink needed); linking -> code shown, "Enter this code at Trakt, then come back here.", "Open Trakt", "Cancel", "Waiting for you to approve it on Trakt…" | Info and Progress › Watched Progress | Same |  | info.html |
| `hideCinemetaRating` | 4.6 | "Hide Cinemeta rating" | Output › Addon Metadata | Moved | A Stremio metadata setting, not an image one (v3 note 16). |  |
| `aggregateBar` | 4.6 | "Aggregate bar" | Scores › Score Bar | Same |  |  |
| `aggregateBarPos` | 4.6 | "Bar position" | Scores › Score Bar | Same |  |  |
| `aggregateRatingSource` | 4.6 | "Rating source" | Scores › Score Bar | Same |  |  |
| `scorebarStyle` | 4.6 | "Bar style" | Scores › Score Bar | Same |  |  |
| `aggregateBarOffset` | 4.6 | "Bar offset (px)" | Scores › Score Bar | Same |  |  |
| `aggregateBarScale` | 4.6 | "Bar thickness (%)" | Scores › Score Bar | Same |  |  |
| `scorebarLowColor` | 4.6 | "Low" | Scores › Score Bar | Same |  |  |
| `scorebarMidColor` | 4.6 | "Mid" | Scores › Score Bar | Same |  |  |
| `scorebarHighColor` | 4.6 | "High" | Scores › Score Bar | Same |  |  |
| `scorebarLowThreshold` | 4.6 | "Low threshold" | Scores › Score Bar | Same |  |  |
| `scorebarHighThreshold` | 4.6 | "High threshold" | Scores › Score Bar | Same |  |  |
| `providers` | 4.7 | "Where to watch" | Quality and Streaming › Where to Watch | Same |  |  |
| `providersCountry` | 4.7 | "Provider country" | Artwork › Language and Text › Country | Moved | Renamed from Provider country: it also picks regional artwork and the release date region. | configurator.html |
| `providersAllow` | 4.7 | "Services to show" | Quality and Streaming › Where to Watch | Same |  |  |
| `providersMax` | 4.7 | "Most services shown" | Quality and Streaming › Where to Watch | Same |  |  |
| `providersSubscriptionOnly` | 4.7 | "Subscriptions only" | Quality and Streaming › Where to Watch | Same |  |  |
| `networkTileColor` | 4.7 | "Chip tile color" | Quality and Streaming › Where to Watch | Same |  |  |
| `providersPos` | 4.7 | "Position" | Quality and Streaming › Where to Watch | Same |  |  |
| `providersLayout` | 4.7 | "Layout" | Quality and Streaming › Where to Watch | Same |  |  |
| `providerBadgeScale` | 4.7 | "Scale (%)" | Quality and Streaming › Where to Watch | Same |  |  |
| `providerBadgeOffsetX` | 4.7 | "Offset X (px)" | Quality and Streaming › Where to Watch | Same |  |  |
| `providerBadgeOffsetY` | 4.7 | "Offset Y (px)" | Quality and Streaming › Where to Watch | Same |  |  |
| `qualityBadgesHidden` | 4.8 | "Show quality badges" | Quality and Streaming › Quality Badges | Same |  |  |
| `badges` | 4.8 | (no label; chip row) | Quality and Streaming › Quality Badges | Same |  |  |
| `qualityBadgesMode` | 4.8 | "Show" | Quality and Streaming › Quality Badges | Same |  |  |
| `qualityBadgesPos` | 4.8 | "Position" | Quality and Streaming › Quality Badges | Same |  |  |
| `qualityBadgeScale` | 4.8 | "Scale (%)" | Quality and Streaming › Quality Badges | Same |  |  |
| `qualityBadgesMax` | 4.8 | "Max badges" | Quality and Streaming › Quality Badges | Same |  |  |
| `qualityBadgeOffsetX` | 4.8 | "Offset X" | Quality and Streaming › Quality Badges | Same |  |  |
| `qualityBadgeOffsetY` | 4.8 | "Offset Y" | Quality and Streaming › Quality Badges | Same |  |  |
| `qualityBadgesStyle` | 4.8 | "Style" | Quality and Streaming › Quality Badges | Same |  |  |
| `qualityBadgesTileAccentColor` | 4.8 | "Tile color" (tile) / "Accent color" | Quality and Streaming › Quality Badges | Same |  |  |
| `metaLine` | 4.9 | "Info line" | Info and Progress › Info Line | Same |  | info.html |
| `metaLineAgeRating` | 4.9 | "Age rating in the info line" | Info and Progress › Info Line | Same |  | info.html |
| `metaLineGenre` | 4.9 | "Genre in the info line" | Info and Progress › Info Line | Same |  | info.html |
| `metaLineScale` | 4.9 | "Info line scale (%)" | Info and Progress › Info Line | Same |  | info.html |
| `metaLineOffsetX` | 4.9 | "Info line offset X" | Info and Progress › Info Line | Same |  | info.html |
| `metaLineOffsetY` | 4.9 | "Info line offset Y" | Info and Progress › Info Line | Same |  | info.html |
| `action:resetSurface` | 4.10 | "Reset {type} to defaults" (title "Reset every setting for the {type} surface, including ratings and fine tuning") | Dock › Reset Poster | Moved | Label follows the surface being edited. | badges.html, configurator.html, info.html, install.html, start.html |
| `ratingsLayout` | 5. | "Position" | Ratings › Layout | Same |  |  |
| `thumbnailSafeInset` | 5. | "Safe inset (% of width)" | Ratings › Layout | Same | Thumbnail only. |  |
| `preset:nuvioInset` | 5. | "Nuvio inset presets" (aria) | Ratings › Layout | Same | Thumbnail only. |  |
| `sideRatingsPosition` | 5. | "Side ratings vertical" | Ratings › Layout | Same |  |  |
| `sideRatingsOffset` | 5. | "Vertical offset (px)" | Ratings › Layout | Same |  |  |
| `ratingsMaxPerSide` | 5. | "Max per side" | Ratings › Layout | Same |  |  |
| `badgeStyle` | 5. | "Badge style" | Ratings › Layout | Same |  |  |
| `badgeTheme` | 5. | "Badge theme" | Ratings › Layout | Same |  |  |
| `ratingPresentation` | 5.1 | "Presentation" | Ratings › Presentation | Promoted | Out of fine tuning: it decides whether Position, Badge style and Badge theme apply (v3 note 1). |  |
| `aggregatePillPos` | 5.1 | "Pill position" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `ratingValueMode` | 5.1 | "Value scale" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `ratingBadgeFont` | 5.1 | "Rating badge font" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `iconShape` | 5.1 | "Icon shape" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `iconPlateFilled` | 5.1 | "Fill the mark's plate" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `ratingBadgeScale` | 5.1 | "Scale (%)" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `ratingIconHidden` | 5.1 | "Hide provider marks" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `stackedLineHidden` | 5.1 | "Hide the stacked accent bar" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `ratingAccentBarHidden` | 5.1 | "Hide the accent stripe" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `ratingsMax` | 5.1 | "Max badges" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `ratingBadgeOffsetX` | 5.1 | "Offset X" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `ratingBadgeOffsetY` | 5.1 | "Offset Y" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `ratingVoteCounts` | 5.1 | "Show vote counts" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `hideNativeScale` | 5.1 | "Hide the score's scale" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `malEpisodeOnly` | 5.1 | "Episode-only MAL scores" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `ratingMinVotes` | 5.1 | "Hide thin ratings" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `ratingMinVotesBySource` | 5.1 | "Minimum votes per source": IMDb, Letterboxd, Metacritic User, Trakt, TMDB, SIMKL | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `bottomRatingsRow` | 5.1 | "Single row" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `ratingUnavailableMark` | 5.1 | "Mark a rating hidden for too few votes" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `ratingsUniformWidth` | 5.1 | "Match badge widths" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `ratingsAnchored` | 5.1 | "Anchor badges to the edge" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `posterEdgeOffset` | 5.1 | "Edge inset (px)" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `ratingXOffsetPillGlass` | 5.1 | "Other styles X" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `ratingYOffsetPillGlass` | 5.1 | "Other styles Y" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `ratingXOffsetSquare` | 5.1 | "Square X" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `ratingYOffsetSquare` | 5.1 | "Square Y" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `ratingBadgeDensity` | 5.1 | "Badge density (%)" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `ratingBadgeGap` | 5.1 | "Space between badges (%)" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `ratingIconGap` | 5.1 | "Space between logo and score (%)" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `ratingValueColor` | 5.1 | "Score text colour" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `ratingBadgeBorderColor` | 5.1 | "Badge outline" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `ratingBadgeBorderSourceTint` | 5.1 | "Outline in each rating site's colour" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `ratingBadgeBorderGlow` | 5.1 | "Bloom the badge outline" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `ratingBadgeBorderGlowStrength` | 5.1 | "Bloom strength (%)" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `ratingBadgeBorderOpacity` | 5.1 | "Badge outline opacity (%)" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `ratingBadgeBorderWidth` | 5.1 | "Badge border" Off / Hairline / Custom -> "Badge border width (px)" 1–6 | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `ratingBadgeBackgroundOpacity` | 5.1 | "Badge background opacity (%)" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `ratingProviderOverrides` | 5.1 | "{Source}" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `ratingProviderIconScale` | 5.1 | "{Source} mark size (%)" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `action:importIconPack` | 5.1 | "Import an icon pack" (placeholder https://…/icon-pack.json) + "Import" / "Importing…" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `ratingProviderIconUrl` | 5.1 | "{Source} icon" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `customIconKeepRtMarks` | 5.1 | "Keep RT's Certified Fresh and Rotten marks" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `action:resetIcons` | 5.1 | "Use bundled icons for every source" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `ratingProviderWeights` | 5.1 | "{Source} (%)" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `action:evenSplit` | 5.1 | "Even split" | Ratings › Rating Badges › Fine Tuning | Same |  |  |
| `aggregateAccentMode` | 5.2 | "Accent source" | Scores › Score Colours | Same |  |  |
| `aggregatePillIcon` | 5.2 | "Pill icon" | Scores › Score Colours | Same |  |  |
| `aggregateDualIcons` | 5.2 | "Dual icons" | Scores › Score Colours | Same |  |  |
| `aggregateAccentColor` | 5.2 | "Accent color" | Scores › Score Colours | Same |  |  |
| `aggregateCriticsAccentColor` | 5.2 | "Critics accent" | Scores › Score Colours | Same |  |  |
| `aggregateAudienceAccentColor` | 5.2 | "Audience accent" | Scores › Score Colours | Same |  |  |
| `aggregateDynamicStops` | 5.2 | "Colour stops": rows of score (0–100) + colour + "Remove"; buttons "Add stop", "Add flat band"; live gradient bar | Scores › Score Colours | Same |  |  |
| `aggregateValueColor` | 5.2 | "Value" | Scores › Score Colours | Same |  |  |
| `aggregateCriticsValueColor` | 5.2 | "Critics value" | Scores › Score Colours | Same |  |  |
| `aggregateAudienceValueColor` | 5.2 | "Audience value" | Scores › Score Colours | Same |  |  |
| `aggregateFillByScore` | 5.2 | "Fill by score" | Scores › Score Colours | Same |  |  |
| `aggregatePillBodyTint` | 5.2 | "Body tint (%)" | Scores › Score Colours | Same |  |  |
| `aggregateAccentBarVisible` | 5.2 | "Accent rail" | Scores › Score Colours | Same |  |  |
| `aggregateAccentBarOffset` | 5.2 | "Rail offset (px)" | Scores › Score Colours | Same |  |  |
| `aggregateAccentShape` | 5.2 | "Accent shape" | Scores › Score Colours | Same |  |  |
| `ratingRing` | 5.3 | "Average ring" | Scores › Average Ring | Same |  |  |
| `ratingRingPos` | 5.3 | "Ring position" | Scores › Average Ring | Same |  |  |
| `ratingRingColor` | 5.3 | "Ring color" | Scores › Average Ring | Same |  |  |
| `ratingRingPlaceholderColor` | 5.3 | "Empty ring color" | Scores › Average Ring | Same |  |  |
| `ringScale` | 5.3 | "Ring size (%)" | Scores › Average Ring | Same |  |  |
| `ringShape` | 5.3 | "Shape" | Scores › Average Ring | Same |  |  |
| `ringCenterOpacity` | 5.3 | "Center disc" Default / Invisible / Custom -> "Center opacity (%)" 5–100 | Scores › Average Ring | Same |  |  |
| `ringOffsetX` | 5.3 | "Offset X (px)" | Scores › Average Ring | Same |  |  |
| `ringOffsetY` | 5.3 | "Offset Y (px)" | Scores › Average Ring | Same |  |  |
| `ringValueSource` | 5.3 | "Value source" | Scores › Average Ring | Same |  |  |
| `ringProgressSource` | 5.3 | "Fill source" | Scores › Average Ring | Same |  |  |
| `ringPerSource` | 5.3 | "One ring per source" | Scores › Average Ring | Same |  |  |
| `ringLogoPosition` | 5.3 | "Logo position" | Scores › Average Ring | Same |  |  |
| `ringGlow` | 5.3 | "Glow" | Scores › Average Ring | Same |  |  |
| `ringCriticsPriority` | 5.3 | "Critics" | Scores › Average Ring | Same |  |  |
| `ringAudiencePriority` | 5.3 | "Audience" | Scores › Average Ring | Same |  |  |
| `ratings` | 5.4 | "Sources", split into "General" and "Anime" groups (aria "{group} rating sources") | Ratings › Sources | Same |  |  |
| `customRatingLabel` | 5.4 | "Custom Source Label" | Ratings › Sources | Same |  |  |
| `ratings (order)` | 5.4 | "Order" | Ratings › Sources | Same |  |  |
| `ratingsMovie` | 5.5 | "Movies" (count pill), "Movies order" | Ratings › Per-Type Sources | Same |  |  |
| `ratingsSeries` | 5.5 | "Series", "Series order" | Ratings › Per-Type Sources | Same |  |  |
| `ratingsAnime` | 5.5 | "Anime", "Anime order" | Ratings › Per-Type Sources | Same |  |  |
| `action:signIn` | 6a. | "Sign in" | Profile › Signed Out | Same |  |  |
| `input:loadKey` | 6a. | "Username" | Profile › Signed Out | Same |  |  |
| `input:loadPassword` | 6a. | "Password" (+ " — required for this profile" when a recent chip hit a protected profile) | Profile › Signed Out | Same |  |  |
| `action:signInButton` | 6a. | "Sign in" / "Signing in…" | Profile › Signed Out | Same |  |  |
| `input:registerUsername` | 6a. | "Username" (under "New here?" — "Pick a username and a password, and the settings you have now are saved under them.") | Profile › Signed Out | Same |  |  |
| `input:registerPassword` | 6a. | "Password" | Profile › Signed Out | Same |  |  |
| `action:createProfile` | 6a. | "Create profile" / "Creating…" | Profile › Signed Out | Same |  |  |
| `input:legacyV2` | 6a. | "Coming from v2?" | Profile › Signed Out | Same |  |  |
| `action:convertV2` | 6a. | "Convert to v3" / "Converting…" | Profile › Signed Out | Same |  |  |
| `action:importFromFile` | 6a. | "Import from file" (aria "Import a profile from a JSON file") | Profile › Signed Out | Same |  |  |
| `action:recentProfiles` | 6a. | "Recent on this browser" | Profile › Signed Out | Same |  |  |
| `status:profileBanner` | 6b. | name + " · Saving…" / " · Not saved" / " · Locked" | Profile › Signed In | Same |  |  |
| `warn:otherUsernames` | 6b. | "This profile has no username. If your addon’s artwork URL says config=… , that is a different profile and these edits do not reach it." + "Open {name}" buttons | Profile › Signed In | Same |  |  |
| `input:unlockPassword` | 6b. | "Password for “{name}”" + "Unlock" | Profile › Signed In | Same |  |  |
| `action:revert` | 6b. | "Revert changes" (title "Put the settings back to how they were when you opened this profile") | Profile › Signed In | Same |  |  |
| `action:copyConfigKey` | 6b. | "Config key" + "Copy" | Profile, Install › Your Config, and Dock › Copy Config Key once saved | Moved | Also surfaced where it is used. | install.html |
| `action:copyArtworkUrl` | 6b. | "Artwork URL for this title" | Profile › Signed In | Same |  |  |
| `input:setPassword` | 6b. | "Set a Password" + "Set Password" | Profile › Signed In | Same |  |  |
| `providerKeys` | 6b. | "Your own API keys": TMDB, MDBList, OMDb, Fanart.tv, Trakt client ID, SIMKL client ID, PMDB, Custom rating URL (placeholder "https://…?id={imdb}&key=…") | Profile › Signed In | Same |  |  |
| `action:updateProfile` | 6b. | "Update profile" | Profile › Signed In | Same |  |  |
| `action:exportJson` | 6b. | "Export" (aria "Export profile as JSON") | Profile › Signed In | Same |  |  |
| `action:closeProfile` | 6b. | "Close" | Profile › Signed In | Same |  |  |
| `action:deleteProfile` | 6b. | "Delete" -> "Press again to delete" | Profile › Signed In | Same |  |  |
| `info:publicInstance` | 7. | "Not saved a profile yet?" | Install | Same |  |  |
| `renderKey` | 7. | "Instance API key" | Install | Same |  | install.html |
| `remember` | 7. | "Remember on this device" | Install | Same |  | install.html |
| `link:runYourOwn` | 7. | "Run your own instance" | Install | Same |  | install.html |
| `info:needsProfile` | 7. | – | Install | Same |  |  |
| `input:aiomInstance` | 7. | "Instance" | Install | Same |  | install.html |
| `input:aiomUuid` | 7. | "AIOM profile UUID" | Install | Same |  | install.html |
| `input:aiomPassword` | 7. | "AIOM profile password" | Install | Same |  | install.html |
| `input:addonPassword` | 7. | "Addon password" | Install | Same |  | install.html |
| `action:installToAiom` | 7. | "Install to AIOMetadata" / "Installing…" | Install | Same |  | install.html |
| `action:copyManifest` | 7. | "Addon manifest URL" + "Copy" | Install | Same |  | install.html |
| `action:openInStremio` | 7. | aria/title "Open in Stremio" | Install | Same |  | install.html |
| `action:copyPosterPattern` | 7. | "Poster URL pattern" | Install | Same |  | install.html |
| `action:copyBackgroundPattern` | 7. | "Background URL pattern" | Install | Same |  | install.html |
| `action:copyLogoPattern` | 7. | "Logo URL pattern" | Install | Same |  | install.html |
| `action:copyThumbnailPattern` | 7. | "Episode thumbnail URL pattern" | Install | Same |  | install.html |
| `kbd:undoRedo` | 8. | Ctrl/Cmd+Z undo, Ctrl/Cmd+Shift+Z or Ctrl/Cmd+Y redo | Start › Keyboard Shortcuts (hidden on touch) | Same |  | start.html |
| `kbd:focusSearch` | 8. | "/" focuses Find a title (shown as kbd hint in the field) | Start › Keyboard Shortcuts (hidden on touch) | Same |  | badges.html, configurator.html, info.html, install.html, preview-states.html, start.html |
| `persist:session` | 8. | sessionStorage keeps media type, title, picked flag, all 4 surface configs, loaded profile (minus password) across reloads; localStorage keeps fine-tuning switch, pins, recent profiles, remembered key/passwords | Start › Kept on Reload | Same | Behavior unchanged; now described. | start.html |
| `artworkSource#kitsu` | 9a. | "Kitsu" | Artwork › Artwork Source (suggested) | Added | Server accepts it and renders it; v3 never offered it. Needs a yes before v4 offers it. |  |
| `artworkSource#mediux` | 9a. | "MediUX" | Artwork › Artwork Source (suggested) | Added | Server accepts it and renders it; v3 never offered it. Needs a yes before v4 offers it. |  |
| `qualityBadgesStyle#square` | 9a. | "Square" | Quality and Streaming › Quality Badges › Style (suggested) | Added | Parser accepts it; v3 never offered it. Draws quality badges with square corners. |  |
| `watchedSource` | 10. | (none) | Info and Progress › Watched Progress | Added | New in v4 (FR-222): read the bar from Trakt or MDBList. |  |
| `watchedBarColor` | 10. | (none) | Info and Progress › Watched Progress | Added | New in v4 (FR-222): the bar's color, or Auto for contrast with the art. |  |
| `watchedBarScale` | 10. | (none) | Info and Progress › Watched Progress | Added | New in v4 (FR-222): the bar's thickness. |  |
| `artworkPicks` | 10. | (none) | Artwork › Chosen Artwork | Added | New in v4 (FR-250): per-title artwork picks saved on the profile. |  |
| `action:artworkForTitle` | 10. | (none) | Preview › Title › Artwork | Added | New in v4 (FR-250): opens Choose Artwork for the title on preview. |  |
| `action:copyLandscapePattern` | 10. | (none) | Install | Added | New in v4: copies the landscape art pattern for AIOMetadata. |  |
| `studio` | 10. | (none) | Badges › Studio | Added | New in v4 (FR-252): the studio or network logo badge. |  |
| `studioPos` | 10. | (none) | Badges › Studio | Added | New in v4 (FR-252): where the studio logo sits. |  |
| `studioMax` | 10. | (none) | Badges › Studio | Added | New in v4 (FR-252): a second studio or network logo. |  |
| `studioStyle` | 10. | (none) | Badges › Studio | Added | New in v4 (FR-252): the surface behind the studio logo. |  |
| `studioScale` | 10. | (none) | Badges › Studio › Fine Tuning | Added | New in v4 (FR-252): size. |  |
| `studioOffsetX` | 10. | (none) | Badges › Studio › Fine Tuning | Added | New in v4 (FR-252): horizontal nudge. |  |
| `studioOffsetY` | 10. | (none) | Badges › Studio › Fine Tuning | Added | New in v4 (FR-252): vertical nudge. |  |
| `providersLogos` | 10. | (none) | Quality and Streaming › Where to Watch | Added | New in v4 (FR-253): square icons or each service's full logo. |  |
| `providersStyle` | 10. | (none) | Quality and Streaming › Where to Watch | Added | New in v4 (FR-253): the surface behind the service logos. |  |
| `api:lang` | 9b. | "lang or language" | API only (Install could document it) | API | Request-level input; v3 has no control for it. |  |
| `api:tmdbKey` | 9b. | "tmdbKey" | API only (Install could document it) | API | Request-level input; v3 has no control for it. |  |
| `api:cb` | 9b. | "cb" | API only (Install could document it) | API | Request-level input; v3 has no control for it. |  |
| `api:v2.imageText` | 9b. | "imageText" | API only (Install could document it) | API | Request-level input; v3 has no control for it. |  |
| `api:v2.ratingStyle` | 9b. | "ratingStyle" | API only (Install could document it) | API | Request-level input; v3 has no control for it. |  |
| `api:v2.posterRatings` | 9b. | "posterRatings" | API only (Install could document it) | API | Request-level input; v3 has no control for it. |  |
| `api:v2.posterRatingsLayout` | 9b. | "posterRatingsLayout" | API only (Install could document it) | API | Request-level input; v3 has no control for it. |  |
| `api:inlineConfig` | 9b. | "config={…}" | API only (Install could document it) | API | Request-level input; v3 has no control for it. |  |
| `api:pkt` | 9b. | "pkt" | API only (Install could document it) | API | Request-level input; v3 has no control for it. |  |
| `api:uuid` | 9b. | "uuid" | API only (Install could document it) | API | Request-level input; v3 has no control for it. |  |
| `api:v` | 9b. | "v" | API only (Install could document it) | API | Request-level input; v3 has no control for it. |  |
| `api:wp` | 9b. | "wp" | API only (Install could document it) | API | Request-level input; v3 has no control for it. |  |
| `api:rpdbRoute` | 9b. | "/{key}/imdb/{resource}/{id} and /{key}/tmdb/{resource}/{id}" | API only (Install could document it) | API | Request-level input; v3 has no control for it. |  |
| `api:rpdbIsValid` | 9b. | "/{key}/isValid" | API only (Install could document it) | API | Request-level input; v3 has no control for it. |  |
| `api:legacyMediaId` | 9b. | "imdb: prefix and a file extension on the id" | API only (Install could document it) | API | Request-level input; v3 has no control for it. |  |
| `api:legacyThumbnailPath` | 9b. | "/thumbnail/{id}/S{season}E{episode}" | API only (Install could document it) | API | Request-level input; v3 has no control for it. |  |
| `api:profileName` | 9b. | "name" | API only (Install could document it) | API | Request-level input; v3 has no control for it. |  |

## Worth fixing while rebuilding (from the v3 notes)

- Minimum votes per source: let 0 be stored, as its hint promises (v3 note 5).
- Where to watch chip scale: hint says 70 to 200, the field takes 70 to 400 (v3 note 4).
- Placeholder style: one stored spelling for Fill the gap (v3 note 9).
- Best resolution only: say on screen that it adds 1080p, 720p and CAM (v3 note 12).
- Watched progress: say on Install that the link switches to the profile ID (v3 note 11).
- Hide Cinemeta rating: the server reads only the poster surface's value, so v4 should show it once, not per surface (v3 note 22).
- Title logo, bottom fade and blur: the renderer honours them on thumbnails with Backdrop logo on, and the fade and blur on every poster; v3 hides the controls there (v3 note 22).
- Decide each section 9 line: Kitsu and MediUX artwork, four quality badge styles and the MediUX key have server support and no v3 control (v3 note 23).
