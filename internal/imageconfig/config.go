// Package imageconfig defines and normalizes the canonical config for a render request.
package imageconfig

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"math"
	"net/url"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"unicode"

	"xrdb_rewrite/internal/render"
)

// MediaSize is the requested output resolution variant.
type MediaSize string

const (
	// SizeSmall composes on the same canvas as SizeNormal and downsamples on
	// the way out. It is the only tier that fits Stremio's 100 KB meta-poster
	// limit, so it is the default.
	SizeSmall  MediaSize = "small"
	SizeNormal MediaSize = "normal"
	SizeLarge  MediaSize = "large"
	Size4K     MediaSize = "4k"
)

// OutputFormat is the wire encoding for a delivered render.
type OutputFormat string

const (
	// OutputAuto keeps transparency where a surface needs it (the logo) and
	// uses JPEG everywhere else.
	OutputAuto OutputFormat = "auto"
	OutputJPEG OutputFormat = "jpeg"
	OutputPNG  OutputFormat = "png"
)

// ArtworkSource controls which provider supplies the base artwork.
type ArtworkSource string

const (
	ArtworkTMDB     ArtworkSource = "tmdb"
	ArtworkFanart   ArtworkSource = "fanart"
	ArtworkCinemeta ArtworkSource = "cinemeta"
	ArtworkOMDB     ArtworkSource = "omdb"
	ArtworkRandom   ArtworkSource = "random"
	ArtworkKitsu    ArtworkSource = "kitsu"
	ArtworkMediux   ArtworkSource = "mediux"
)

// ArtworkSourceNames lists the artwork sources a profile can name that a
// provider answers for. ArtworkRandom is omitted: it selects among the others
// rather than being one.
func ArtworkSourceNames() []string {
	return []string{
		string(ArtworkTMDB),
		string(ArtworkFanart),
		string(ArtworkCinemeta),
		string(ArtworkOMDB),
		string(ArtworkKitsu),
		string(ArtworkMediux),
	}
}

// TextPreference controls which poster text variant is selected.
type TextPreference string

const (
	TextOriginal    TextPreference = "original"
	TextClean       TextPreference = "clean"
	TextTextless    TextPreference = "textless"
	TextAlternative TextPreference = "alternative"
	TextRandom      TextPreference = "random"
)

// BadgeStyle controls the visual treatment of rating badges.
type BadgeStyle string

const (
	BadgePill   BadgeStyle = "pill"
	BadgeSquare BadgeStyle = "square"
	BadgeGlass  BadgeStyle = "glass"
	// BadgePlain draws the value with no tile behind it, carrying its own
	// outline for legibility. BadgeTile is a dark rounded tile.
	BadgePlain BadgeStyle = "plain"
	BadgeTile  BadgeStyle = "tile"
	// BadgeStacked is the tall badge: an accent rail above a centred mark with
	// the value beneath, rather than a horizontal row of the three.
	BadgeStacked BadgeStyle = "stacked"
)

// BadgeStyles is every style the config accepts. Guards that must cover all of
// them range over this rather than their own copy, so a style added above is
// covered the day it lands.
var BadgeStyles = []BadgeStyle{
	BadgePill, BadgeSquare, BadgeGlass, BadgePlain, BadgeTile, BadgeStacked,
}

// BadgeTheme controls the rating badge color scheme.
type BadgeTheme string

const (
	ThemeDark  BadgeTheme = "dark"
	ThemeLight BadgeTheme = "light"
)

// RatingsLayout controls where the ratings row is placed.
type RatingsLayout string

const (
	LayoutTop       RatingsLayout = "top"
	LayoutBottom    RatingsLayout = "bottom"
	LayoutLeft      RatingsLayout = "left"
	LayoutRight     RatingsLayout = "right"
	LayoutSplitSide RatingsLayout = "split-side"
	LayoutTopBottom RatingsLayout = "top-bottom"
	LayoutNone      RatingsLayout = "none"
)

// RatingsNone marks a per-kind rating list as deliberately empty. No rating
// source carries this name, so it cannot collide with one.
const RatingsNone = "none"

// TrendingStyle controls the composition of the trending badge: which accent
// glyph it carries and whether the "TRENDING" wordmark is shown.
type TrendingStyle string

const (
	TrendingArrowWord TrendingStyle = "arrow-word" // rising arrow + TRENDING
	TrendingFlameWord TrendingStyle = "flame-word" // flame + TRENDING
	TrendingWord      TrendingStyle = "word"       // TRENDING only
	TrendingArrow     TrendingStyle = "arrow"      // rising arrow only
	TrendingFlame     TrendingStyle = "flame"      // flame only
)

// Config is the canonical, normalized render config for a media request.
// All fields carry explicit defaults; zero values are never used in render logic.
type Config struct {
	Size          MediaSize     `json:"size"`
	ArtworkSource ArtworkSource `json:"artworkSource"`
	// ArtworkSourceMovie, ArtworkSourceSeries and ArtworkSourceAnime override
	// ArtworkSource for that kind of title. An anime override wins over the
	// series one. Unset falls through to ArtworkSource.
	ArtworkSourceMovie  ArtworkSource `json:"artworkSourceMovie,omitempty"`
	ArtworkSourceSeries ArtworkSource `json:"artworkSourceSeries,omitempty"`
	ArtworkSourceAnime  ArtworkSource `json:"artworkSourceAnime,omitempty"`
	Language            string        `json:"language"`
	// FallbackLanguage is tried when the requested language has no art for a
	// title, before the English/canonical pick.
	FallbackLanguage string         `json:"fallbackLanguage,omitempty"`
	TextPreference   TextPreference `json:"textPreference"`
	Ratings          []string       `json:"ratings"`
	RatingsLayout    RatingsLayout  `json:"ratingsLayout"`
	BadgeStyle       BadgeStyle     `json:"badgeStyle"`
	BadgeTheme       BadgeTheme     `json:"badgeTheme"`
	Badges           []string       `json:"badges,omitempty"`
	AgeRating        bool           `json:"ageRating"`
	// The placeholder fields fill a badge that would otherwise not draw, so a
	// grid of posters keeps its shape. Off by default: on, every poster with
	// nothing to show gains a badge it has never had.
	GenrePlaceholder      bool `json:"genrePlaceholder,omitempty"`
	AgeRatingPlaceholder  bool `json:"ageRatingPlaceholder,omitempty"`
	RatingRingPlaceholder bool `json:"ratingRingPlaceholder,omitempty"`
	// RatingRingPlaceholderColor fills an empty ring with a colour of its own,
	// as "#RRGGBB". Empty leaves the faint track alone, which is what an empty
	// ring has always drawn, so an existing config's placeholder does not change
	// appearance.
	RatingRingPlaceholderColor string `json:"ratingRingPlaceholderColor,omitempty"`
	// PlaceholderStyle is what a placeholder draws when one of the three above
	// is on: "value" fills the gap with something true, "marker" says there is
	// nothing. Empty is "value".
	PlaceholderStyle string `json:"placeholderStyle,omitempty"`
	// RatingUnavailableMark draws a dash in place of a rating hidden for having too
	// few votes to mean anything, so a source the minimum acted on keeps its place
	// in the strip rather than vanishing. Needs RatingMinVotes to have anything to
	// mark.
	//
	// It does not mark a source that was held out. There we cannot tell a rating we
	// failed to reach from one that never existed, and the second is the common
	// case.
	RatingUnavailableMark bool `json:"ratingUnavailableMark"`

	// BadgeShadow draws the drop shadow under every badge. Off leaves the
	// badges flat against the artwork.
	BadgeShadow bool `json:"badgeShadow"`
	// BadgeFrost blurs the artwork behind every badge so each sits on a frosted
	// panel. 0 is off; 1-100 is the strength.
	BadgeFrost           int    `json:"badgeFrost,omitempty"`
	AgeRatingPos         string `json:"ageRatingPos,omitempty"`
	AgeRatingOffsetX     int    `json:"ageRatingOffsetX,omitempty"` // px nudge from the corner
	AgeRatingOffsetY     int    `json:"ageRatingOffsetY,omitempty"`
	AgeRatingScale       int    `json:"ageRatingScale,omitempty"` // percent of default size; 0 = 100
	ReleaseStatus        bool   `json:"releaseStatus,omitempty"`
	ReleaseStatusPos     string `json:"releaseStatusPos,omitempty"`
	ReleaseStatusOffsetX int    `json:"releaseStatusOffsetX,omitempty"`
	ReleaseStatusOffsetY int    `json:"releaseStatusOffsetY,omitempty"`
	ReleaseStatusScale   int    `json:"releaseStatusScale,omitempty"`
	// ReleaseStatusHideDigital draws nothing for a title already out at home, on digital or disc.
	ReleaseStatusHideDigital bool `json:"releaseStatusHideDigital,omitempty"`
	// ReleaseStatusPreferDisc lets a disc release win over digital, upcoming and landed.
	ReleaseStatusPreferDisc bool    `json:"releaseStatusPreferDisc,omitempty"`
	TopRated                bool    `json:"topRated,omitempty"`
	TopRatedPos             string  `json:"topRatedPos,omitempty"`
	TopRatedOffsetX         int     `json:"topRatedOffsetX,omitempty"`
	TopRatedOffsetY         int     `json:"topRatedOffsetY,omitempty"`
	TopRatedScale           int     `json:"topRatedScale,omitempty"`
	Awards                  bool    `json:"awards,omitempty"`
	AwardsPos               string  `json:"awardsPos,omitempty"`
	AwardsOffsetX           int     `json:"awardsOffsetX,omitempty"`
	AwardsOffsetY           int     `json:"awardsOffsetY,omitempty"`
	AwardsScale             int     `json:"awardsScale,omitempty"`
	AwardsBorderWidth       float64 `json:"awardsBorderWidth,omitempty"` // px; 0 = hairline, <0 = off
	Stinger                 bool    `json:"stinger,omitempty"`
	StingerPos              string  `json:"stingerPos,omitempty"`
	StingerOffsetX          int     `json:"stingerOffsetX,omitempty"`
	StingerOffsetY          int     `json:"stingerOffsetY,omitempty"`
	StingerScale            int     `json:"stingerScale,omitempty"`
	Genre                   bool    `json:"genre"`
	GenrePos                string  `json:"genrePos,omitempty"`
	Providers               bool    `json:"providers"`
	// ProvidersCountry is the country the render is for. It picks the streaming
	// services shown, the release date on an unreleased title, and which of a
	// language'''s regional posters is preferred where TMDB has more than one.
	// Empty is US.
	ProvidersCountry string `json:"providersCountry,omitempty"`
	// The streaming-provider chips take the same placement and sizing controls
	// as every other badge family. ProvidersPos is tl|tr|bl|br|tc|bc; "" keeps
	// the wide strip centred along the bottom edge.
	ProvidersPos string `json:"providersPos,omitempty"`
	// ProvidersLayout is "column" to stack the chips; "" is a row.
	ProvidersLayout string `json:"providersLayout,omitempty"`
	// ProvidersAllow limits the chips to these services, most wanted first; empty shows every service.
	ProvidersAllow []string `json:"providersAllow,omitempty"`
	// ProvidersMax caps how many chips draw, 1-5; 0 = 5.
	ProvidersMax int `json:"providersMax,omitempty"`
	// ProvidersLogos is "full" for each service's wordmark; "" is its square icon.
	ProvidersLogos string `json:"providersLogos,omitempty"`
	// ProvidersStyle is glass | plain; "" is the tile.
	ProvidersStyle string `json:"providersStyle,omitempty"`
	// Studio draws the logo of the studio behind a title, or a show's network.
	Studio bool `json:"studio,omitempty"`
	// StudioPos is tl|tr|bl|br|tc|bc; "" = tl.
	StudioPos string `json:"studioPos,omitempty"`
	// StudioMax is how many logos draw, 1 or 2; 0 = 1.
	StudioMax int `json:"studioMax,omitempty"`
	// StudioStyle is glass | plain; "" is the tile.
	StudioStyle   string `json:"studioStyle,omitempty"`
	StudioScale   int    `json:"studioScale,omitempty"`
	StudioOffsetX int    `json:"studioOffsetX,omitempty"`
	StudioOffsetY int    `json:"studioOffsetY,omitempty"`
	// ProvidersSubscriptionOnly drops services that only rent the title.
	ProvidersSubscriptionOnly bool   `json:"providersSubscriptionOnly,omitempty"`
	ProviderBadgeScale        int    `json:"providerBadgeScale,omitempty"`
	ProviderBadgeOffsetX      int    `json:"providerBadgeOffsetX,omitempty"`
	ProviderBadgeOffsetY      int    `json:"providerBadgeOffsetY,omitempty"`
	NetworkTileColor          string `json:"networkTileColor,omitempty"` // "#RRGGBB" tile behind provider chips
	// RatingBadgeDensity scales the padding inside a rating badge and the gap
	// between its mark and value, as a percent; 0 = 100. Lower hugs the contents.
	// RatingsMovie, RatingsSeries and RatingsAnime override Ratings for that kind
	// of title. Empty means the title uses Ratings, so a config that does not
	// care about the distinction is unaffected.
	RatingsMovie  []string `json:"ratingsMovie,omitempty"`
	RatingsSeries []string `json:"ratingsSeries,omitempty"`
	RatingsAnime  []string `json:"ratingsAnime,omitempty"`
	// MetaLine draws one centred line under the artwork — age rating, year and
	// genre — over a gradient, the way the streaming apps present it.
	MetaLine bool `json:"metaLine,omitempty"`
	// MetaLineAgeRating draws the age rating chip inside that line. Separate
	// from AgeRating, which governs the standalone badge: the line exists to
	// carry the certificate instead of a badge, so a reader wanting one and not
	// the other has to be able to say so. No omitempty — the default is true and
	// omitempty would drop an explicit false.
	MetaLineAgeRating bool `json:"metaLineAgeRating"`
	// MetaLineGenre draws the genre inside that line, separate from the genre badge. No omitempty: default true.
	MetaLineGenre bool `json:"metaLineGenre"`
	// MetaLineScale sizes that line as a percent; 0 = 100.
	MetaLineScale int `json:"metaLineScale,omitempty"`
	// MetaLineOffsetX and MetaLineOffsetY nudge the info line from its centred
	// foot position, in output pixels.
	MetaLineOffsetX int `json:"metaLineOffsetX,omitempty"`
	MetaLineOffsetY int `json:"metaLineOffsetY,omitempty"`
	// AggregateAccentWidth is the stroke width of the score pill's accent
	// outline, in px at 1x; 0 keeps the default.
	AggregateAccentWidth int `json:"aggregateAccentWidth,omitempty"`
	RatingBadgeDensity   int `json:"ratingBadgeDensity,omitempty"`
	// RatingBadgeGap scales the space between rating badges and between their rows, as a percent; 0 = 100.
	RatingBadgeGap int `json:"ratingBadgeGap,omitempty"`
	// RatingIconGap scales the space between a badge's logo and its score, as a percent; 0 = 100.
	RatingIconGap int `json:"ratingIconGap,omitempty"`
	// Border traced around the rating badge capsule itself.
	RatingBadgeBorderColor   string `json:"ratingBadgeBorderColor,omitempty"`   // "#RRGGBB"; "" = per style
	RatingValueColor         string `json:"ratingValueColor,omitempty"`         // "#RRGGBB" score text; "" = aggregate value colour, then per style
	RatingBadgeBorderOpacity int    `json:"ratingBadgeBorderOpacity,omitempty"` // 0-100; 0 = default
	// RatingBadgeBackgroundOpacity sets how much artwork shows through the badge
	// capsule. 0 keeps whatever the style and theme picked.
	RatingBadgeBackgroundOpacity int `json:"ratingBadgeBackgroundOpacity,omitempty"` // 0-100; 0 = default
	// RatingBadgeBorderWidth thickens the capsule outline. -1 draws none, 0 the
	// hairline each style carries, matching the genre badge's control.
	RatingBadgeBorderWidth int `json:"ratingBadgeBorderWidth,omitempty"` // -1..6; 0 = hairline
	// IconPlateFilled fills the shaped plate behind a provider mark with that
	// source's own colour instead of tinting only its edge, as v2 did.
	IconPlateFilled bool `json:"iconPlateFilled,omitempty"`
	// Outline traced around a rating provider's mark, for artwork the mark would
	// otherwise disappear into.
	IconOutlineColor string `json:"iconOutlineColor,omitempty"` // "#RRGGBB"; "" = none
	IconOutlineWidth int    `json:"iconOutlineWidth,omitempty"` // px at 1x; 0 = none
	// Outline for background-less ("plain") badge text.
	NoBackgroundBadgeOutlineColor string `json:"noBackgroundBadgeOutlineColor,omitempty"` // "#RRGGBB"; "" = default shadow
	NoBackgroundBadgeOutlineWidth int    `json:"noBackgroundBadgeOutlineWidth,omitempty"` // px; 0 = default
	// NoBackgroundBadgeOutlineGlow softens the outline into a halo that fades
	// outward, instead of a hard edge at full strength.
	NoBackgroundBadgeOutlineGlow bool          `json:"noBackgroundBadgeOutlineGlow,omitempty"`
	AggregateBar                 bool          `json:"aggregateBar"`
	AggregateBarPos              string        `json:"aggregateBarPos,omitempty"` // "top" | "bottom"
	Trending                     bool          `json:"trending"`
	TrendingStyle                TrendingStyle `json:"trendingStyle"`
	// TrendingRank draws the title's place in today's trending list, "#9 Today",
	// as a tab centred at the top.
	TrendingRank bool `json:"trendingRank,omitempty"`
	// TrendingRankScale sizes that tab as a percent, 50-200; 0 = 100.
	TrendingRankScale int `json:"trendingRankScale,omitempty"`
	// TrendingRankPos places that tab: tc, tl or tr; "" = tc.
	TrendingRankPos string `json:"trendingRankPos,omitempty"`
	// TrendingRankBackgroundOpacity is the tab's fill opacity, 0-100; 0 = the style's own.
	TrendingRankBackgroundOpacity int `json:"trendingRankBackgroundOpacity,omitempty"`
	// The rank pill's border: width in px (0 = hairline, <0 = off), colour and 0-100 opacity.
	TrendingRankBorderWidth   float64 `json:"trendingRankBorderWidth,omitempty"`
	TrendingRankBorderColor   string  `json:"trendingRankBorderColor,omitempty"`
	TrendingRankBorderOpacity int     `json:"trendingRankBorderOpacity,omitempty"`
	BackdropAsPoster          bool    `json:"backdropAsPoster,omitempty"`
	// HideCinemetaRating strips the IMDb rating from the Stremio meta XRDB serves
	// (both the imdbRating field and the "imdb" link), so Cinemeta's own rating
	// does not sit beside XRDB's overlaid one. It affects the meta response, not
	// the rendered image, so it is deliberately absent from the render cache key.
	HideCinemetaRating bool `json:"hideCinemetaRating,omitempty"`
	// WatchedProgress draws the owner's progress through a movie or series along
	// the poster's bottom edge, on requests made with the profile's own id. The
	// bar is keyed by the render handler beside the owner, not by this config.
	WatchedProgress bool `json:"watchedProgress,omitempty"`
	// WatchedSource is the tracker the progress is read from: trakt|mdblist.
	WatchedSource string `json:"watchedSource,omitempty"`
	// WatchedBarColor is the fill, "#RRGGBB"; "" picks white or near black
	// against the art behind the bar.
	WatchedBarColor string `json:"watchedBarColor,omitempty"`
	WatchedBarScale int    `json:"watchedBarScale,omitempty"` // percent of the default bar height; 0 = 100
	BackdropLogo    bool   `json:"backdropLogo,omitempty"`
	// The title-logo overlay's box and placement, as percentages. Zero keeps the
	// built-in look. LogoPos is where the logo's centre sits down the usable
	// height, so growing the logo does not move it; LogoAnchor "bottom" pins the
	// lower edge instead, which is what a wide logo near the bottom needs.
	LogoWidth  int    `json:"logoWidth,omitempty"`  // % of width;  0 = 65
	LogoHeight int    `json:"logoHeight,omitempty"` // % of height; 0 = 20
	LogoPos    int    `json:"logoPos,omitempty"`    // % down the usable height; 0 = 68
	LogoAnchor string `json:"logoAnchor,omitempty"` // "" = centre on LogoPos | "bottom"
	// The shadow behind a clean-poster logo, cast from the mark's own glyphs.
	// Size is how far it reaches past them as a percent of the logo's height;
	// opacity is its peak, 0-100. The keys predate the treatment.
	LogoScrimSize    int `json:"logoScrimSize,omitempty"`    // 0 = 50
	LogoScrimOpacity int `json:"logoScrimOpacity,omitempty"` // 0 = 63
	// Where the shadow sits relative to the mark, in pixels. Both zero takes the
	// drop the chosen style defines for itself.
	LogoShadowOffsetX int `json:"logoShadowOffsetX,omitempty"` // -200..200
	LogoShadowOffsetY int `json:"logoShadowOffsetY,omitempty"` // -200..200
	// LogoShadowStyle picks how the shadow is drawn: a blurred drop shadow, a
	// solid 3D extrusion, or the raised gel look of a moulded number plate.
	LogoShadowStyle string `json:"logoShadowStyle,omitempty"` // "" = shadow | "extrude" | "gel" | "emboss"
	LogoShadowColor string `json:"logoShadowColor,omitempty"` // "#RRGGBB"; "" = black
	// LogoFrost blurs the artwork behind the title logo.
	LogoFrost bool `json:"logoFrost,omitempty"`
	// LogoBottomMargin pins the logo's lower edge this many % of the artwork
	// height above the bottom edge (it implies a bottom anchor); 0 = off.
	LogoBottomMargin int `json:"logoBottomMargin,omitempty"`
	// LogoCountryOnly keeps logos in Language to the artwork country, then
	// tries FallbackLanguage, English and textless logos.
	LogoCountryOnly bool `json:"logoCountryOnly,omitempty"`
	// The bottom fade darkens a band rising from the foot of the art, under the
	// logo and every badge. Height is % of the artwork height (0 = off), opacity
	// is 0-100 (0 = 80) and colour is "#RRGGBB" ("" = black).
	BottomFadeHeight  int    `json:"bottomFadeHeight,omitempty"`
	BottomFadeOpacity int    `json:"bottomFadeOpacity,omitempty"`
	BottomFadeColor   string `json:"bottomFadeColor,omitempty"`
	// The bottom blur softens the same kind of band. Height is % of the artwork
	// height (0 = off); strength is 1-100 (0 = 50).
	BottomBlurHeight   int `json:"bottomBlurHeight,omitempty"`
	BottomBlurStrength int `json:"bottomBlurStrength,omitempty"`
	// Feather is the 0-100 share of the band spent ramping the blur in; nil = 100
	// (an explicit 100 is stored as nil so it hashes like the default).
	BottomBlurFeather *int `json:"bottomBlurFeather,omitempty"`
	// The top blur mirrors the bottom one on the upper edge.
	TopBlurHeight   int    `json:"topBlurHeight,omitempty"`
	TopBlurStrength int    `json:"topBlurStrength,omitempty"`
	TopBlurFeather  *int   `json:"topBlurFeather,omitempty"`
	RatingRing      bool   `json:"ratingRing,omitempty"`
	RatingRingPos   string `json:"ratingRingPos,omitempty"`   // "tl" | "tr" | "bl" | "br"
	RatingRingColor string `json:"ratingRingColor,omitempty"` // "" = auto (green/amber/red), else "#RRGGBB"

	OutputFormat  OutputFormat `json:"outputFormat,omitempty"`
	OutputQuality int          `json:"outputQuality,omitempty"` // JPEG quality 40-100; 0 = default

	// Grouped component controls. Anonymous embeds keep the JSON flat (one key
	// per field, matching v2's naming) while grouping the Go source by concern.
	GenreBadgeConfig
	QualityBadgeConfig
	TrendingConfig
	RatingBadgeConfig
	AggregateConfig
	AgeRatingConfig
	PerSurfaceBaseConfig
	RatingRingConfig
	RandomPosterConfig

	// Legacy carries config keys XRDB does not yet model — chiefly per-surface
	// fields from a migrated v2 profile whose matching v3 control has not
	// shipped. They are preserved verbatim through Parse/CanonicalJSON
	// round-trips and folded into the cache key, so a migrated config is never
	// silently reduced to the subset v3 understands. They do not affect
	// rendering. As each field gains a real home above, it stops landing here.
	Legacy map[string]json.RawMessage `json:"-"`
}

// knownKeys is the set of top-level config keys Parse models directly, derived
// from the raw parse struct so it can never drift from the fields above. Any
// other key a config carries is preserved in Config.Legacy rather than dropped.
// "surfaces" is reserved for the per-surface envelope (see ParseSurface) and is
// never treated as a legacy field.
var knownKeys = func() map[string]struct{} {
	m := map[string]struct{}{"surfaces": {}}
	// Recurse into anonymously embedded structs: grouped config components embed
	// their raw counterparts, and encoding/json promotes their fields to the
	// flat top-level object, so their json tags are known keys too.
	var walk func(t reflect.Type)
	walk = func(t reflect.Type) {
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			if f.Anonymous && f.Type.Kind() == reflect.Struct {
				walk(f.Type)
				continue
			}
			name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
			if name != "" && name != "-" {
				m[name] = struct{}{}
			}
		}
	}
	walk(reflect.TypeOf(raw{}))
	return m
}()

// IsModeledKey reports whether a top-level config key is one XRDB renders today,
// as opposed to one preserved verbatim in Config.Legacy. The migration tooling
// uses it to tell a user which of their v2 fields are honoured now and which are
// carried forward untouched until the matching control ships.
func IsModeledKey(key string) bool {
	_, ok := knownKeys[key]
	return ok
}

// collectLegacy returns the keys of data that Parse does not model, compacted so
// round-trips and cache keys are stable. Returns nil when there are none.
func collectLegacy(data json.RawMessage) map[string]json.RawMessage {
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return nil
	}
	var legacy map[string]json.RawMessage
	for k, v := range all {
		if _, known := knownKeys[k]; known {
			continue
		}
		if legacy == nil {
			legacy = make(map[string]json.RawMessage, 4)
		}
		legacy[k] = canonicalizeRaw(v)
	}
	return legacy
}

// canonicalizeRaw returns a preserved value in a stable form: nested object keys
// are sorted and insignificant whitespace removed, so two logically identical
// values hash and serialize identically regardless of key order or spacing.
// Numbers are decoded with full fidelity (json.Number), so no integer precision
// is lost. Values that don't decode fall back to whitespace compaction.
func canonicalizeRaw(v json.RawMessage) json.RawMessage {
	dec := json.NewDecoder(bytes.NewReader(v))
	dec.UseNumber()
	var decoded any
	if err := dec.Decode(&decoded); err != nil {
		var buf bytes.Buffer
		if err := json.Compact(&buf, v); err != nil {
			return v
		}
		return json.RawMessage(append([]byte(nil), buf.Bytes()...))
	}
	// json.Marshal emits map keys in sorted order, giving a canonical form.
	b, err := json.Marshal(decoded)
	if err != nil {
		return v
	}
	return json.RawMessage(b)
}

// mergeLegacy overlays a config's legacy keys onto an already-marshalled config
// object, skipping any key that is actually modeled so legacy can never shadow a
// real field. The result marshals with sorted keys (encoding/json orders map
// keys), keeping output deterministic.
func mergeLegacy(marshalled []byte, legacy map[string]json.RawMessage) ([]byte, error) {
	if len(legacy) == 0 {
		return marshalled, nil
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(marshalled, &m); err != nil {
		return nil, err
	}
	for k, v := range legacy {
		if _, known := knownKeys[k]; known {
			continue
		}
		m[k] = v
	}
	return json.Marshal(m)
}

// RatingBadgeConfig groups the rating-badge sizing and count controls. Style,
// theme, layout, and the ratings allow-list remain flat fields on Config.
type RatingBadgeConfig struct {
	RatingBadgeScale int `json:"ratingBadgeScale,omitempty"` // percent 70-600; 0 = 100
	// RatingBadgeBorderSourceTint draws each badge's outline in that rating
	// site's own colour instead of one colour for the row, which is the look v2
	// paired with the glass style.
	RatingBadgeBorderSourceTint bool `json:"ratingBadgeBorderSourceTint,omitempty"`
	// RatingBadgeBorderGlow blooms the badge outline outward instead of drawing a
	// hard edge, so a source-tinted border reads as a halo around the badge.
	RatingBadgeBorderGlow bool `json:"ratingBadgeBorderGlow,omitempty"`
	// RatingBadgeBorderGlowStrength sets how far the bloom reaches and how
	// strongly it reads, 0-100. 0 keeps the built-in default.
	RatingBadgeBorderGlowStrength int `json:"ratingBadgeBorderGlowStrength,omitempty"`
	// StackedLineHidden drops the accent rail above the mark in the stacked
	// style. Named for what it hides so the zero value keeps the rail.
	StackedLineHidden bool `json:"stackedLineHidden,omitempty"`
	// RatingIconHidden draws the value on its own, with no provider mark.
	RatingIconHidden bool `json:"ratingIconHidden,omitempty"`
	// RatingAccentBarHidden drops the leading provider-colour stripe on the
	// styles that carry one (tile, pill, square, glass). Named for what it hides
	// so the zero value keeps the stripe.
	RatingAccentBarHidden bool `json:"ratingAccentBarHidden,omitempty"`
	RatingsMax            *int `json:"ratingsMax,omitempty"`         // cap on badge count; nil = no cap
	RatingBadgeOffsetX    int  `json:"ratingBadgeOffsetX,omitempty"` // px nudge of the whole strip
	RatingBadgeOffsetY    int  `json:"ratingBadgeOffsetY,omitempty"`
	// Per-style nudges, added to the offsets above. Each badge style sits
	// differently on the artwork, so a position tuned for one is wrong for the
	// next; keeping a nudge per style means switching style keeps both.
	RatingOffsetXPillGlass int `json:"ratingXOffsetPillGlass,omitempty"`
	RatingOffsetYPillGlass int `json:"ratingYOffsetPillGlass,omitempty"`
	RatingOffsetXSquare    int `json:"ratingXOffsetSquare,omitempty"`
	RatingOffsetYSquare    int `json:"ratingYOffsetSquare,omitempty"`
	// RatingsAnchored drops the strip's inset from the edge it sits against and
	// squares the badge corners on that edge, so the row reads as hanging off
	// the edge rather than floating near it.
	RatingsAnchored bool `json:"ratingsAnchored,omitempty"`
	// PosterEdgeOffset pushes the whole badge strip further in from the edge it
	// sits against. 0 keeps the built-in inset.
	PosterEdgeOffset int `json:"posterEdgeOffset,omitempty"`
	// ThumbnailSafeInset keeps every left- and right-anchored overlay on the
	// thumbnail surface at least this many % of the width in from that edge;
	// 0 = off, 1-25. Other surfaces ignore it.
	ThumbnailSafeInset int `json:"thumbnailSafeInset,omitempty"`
	// BottomRatingsRow keeps every badge on one row instead of wrapping them
	// into a block. The row sits wherever RatingsLayout puts it.
	BottomRatingsRow bool `json:"bottomRatingsRow,omitempty"`
	// RatingsUniformWidth pads every rating badge to the width of the widest, so
	// a column of them shares one right edge. The marks differ in width before
	// the value is drawn — a wordmark against a circle — so matching the value
	// scale narrows the gap without closing it. Costs horizontal space in a row,
	// which is why it is a choice rather than the default.
	RatingsUniformWidth bool   `json:"ratingsUniformWidth,omitempty"`
	RatingPresentation  string `json:"ratingPresentation,omitempty"` // standard|editorial|none (others modeled)
	// RatingValueMode picks the scale rating values are drawn on. "native" (the
	// default) keeps every source on its own scale, so IMDb reads out of ten,
	// Letterboxd out of five and Rotten Tomatoes as a percentage. The normalized
	// modes put every source on one shared scale so badges can be compared:
	// "normalized" is one decimal out of ten, "normalizedclean" drops a trailing
	// ".0", and "normalized100" rounds to a whole number out of a hundred.
	RatingValueMode string `json:"ratingValueMode,omitempty"`
	// RatingBadgeFont picks the typeface of the score and label text in rating
	// badges: sans, serif, mono or display (capitals only). "" keeps the
	// built-in face.
	RatingBadgeFont string `json:"ratingBadgeFont,omitempty"`
	// RatingVoteCounts appends the vote count to each rating badge. Only IMDb,
	// MDBList and TMDB report one, so the badges that have no count are left
	// unchanged rather than padded with a zero.
	RatingVoteCounts bool `json:"ratingVoteCounts,omitempty"`
	// HideNativeScale drops the denominator a native-scale badge carries, so
	// Letterboxd draws 4.6 rather than 4.6/5. The suffix is what stops a
	// five-point score being read as a ten-point one, so this is opt-in.
	HideNativeScale bool `json:"hideNativeScale,omitempty"`
	// MALEpisodeOnly drops the series MAL score from an episode render whose
	// episode has no MAL score of its own.
	MALEpisodeOnly bool `json:"malEpisodeOnly,omitempty"`
	// RatingMinVotes hides a rating whose vote count is too low to mean
	// anything, drawing the held-out mark in its place when that is enabled.
	RatingMinVotes bool `json:"ratingMinVotes,omitempty"`
	// RatingMinVotesBySource overrides the built-in minimum for one source. A
	// zero disables the threshold for that source.
	RatingMinVotesBySource map[string]int `json:"ratingMinVotesBySource,omitempty"`
	// IconShape clips a provider's mark to a shape: circle, squircle (a softly
	// rounded tile) or rounded (a lightly rounded one). Empty leaves the mark
	// its own outline.
	IconShape string `json:"iconShape,omitempty"`
	// Split-side layout geometry.
	SideRatingsPosition string `json:"sideRatingsPosition,omitempty"` // top|middle|bottom|custom; "" = middle
	SideRatingsOffset   int    `json:"sideRatingsOffset,omitempty"`   // px vertical offset for the custom position
	RatingsMaxPerSide   int    `json:"ratingsMaxPerSide,omitempty"`   // cap badges per side; 0 = no cap
	// RatingProviderOverrides maps a provider source (e.g. "imdb") to a
	// "#RRGGBB" accent color that replaces the built-in one for that badge.
	RatingProviderOverrides map[string]string `json:"ratingProviderOverrides,omitempty"`
	// RatingProviderIconScale maps a provider source to a percent size for its
	// mark within the badge, 50-150, so a mark that reads small (a wordmark) can
	// be grown and a busy one shrunk. The mark scales inside the shared badge
	// box, so the row height stays even.
	RatingProviderIconScale map[string]int `json:"ratingProviderIconScale,omitempty"`
	// RatingProviderIconURL maps a provider source to an http(s) image URL
	// drawn in place of its bundled mark.
	RatingProviderIconURL map[string]string `json:"ratingProviderIconUrl,omitempty"`
	// CustomRatingLabel is the text drawn before the custom source's score
	// when no mark is set for it.
	CustomRatingLabel string `json:"customRatingLabel,omitempty"`
	// CustomIconKeepRTMarks keeps the bundled Certified Fresh and Rotten marks
	// when RT has a custom icon, which then draws only for a plain Fresh score.
	CustomIconKeepRTMarks bool `json:"customIconKeepRtMarks,omitempty"`
	// RatingProviderWeights maps a provider source to its percent share of any
	// score built from several sources: the rating ring, the aggregate bar, and
	// the averaged presentations. Shares add up to 100 across the selected
	// sources; anything left unset splits whatever remains, so an empty map is
	// an even split. A source on 0 drops out of those scores while its own badge
	// stays. A source with no rating for a title hands its share to the rest.
	RatingProviderWeights map[string]float64 `json:"ratingProviderWeights,omitempty"`
}

// RandomPosterConfig groups the filters applied when the artwork source is
// "random", so a random pick can be constrained to quality/size/language.
type RandomPosterConfig struct {
	RandomPosterText           string  `json:"randomPosterText,omitempty"`           // any | text | textless
	RandomPosterLanguage       string  `json:"randomPosterLanguage,omitempty"`       // any | requested
	RandomPosterMinVoteCount   int     `json:"randomPosterMinVoteCount,omitempty"`   // 0 = no floor
	RandomPosterMinVoteAverage float64 `json:"randomPosterMinVoteAverage,omitempty"` // 0 = no floor
	RandomPosterMinWidth       int     `json:"randomPosterMinWidth,omitempty"`
	RandomPosterMinHeight      int     `json:"randomPosterMinHeight,omitempty"`
	RandomPosterFallback       string  `json:"randomPosterFallback,omitempty"` // best | original; "" = best
}

// AggregateConfig groups the aggregate-score-bar appearance controls. The bar's
// on/off and position stay flat (AggregateBar / AggregateBarPos).
type AggregateConfig struct {
	AggregateAccentColor  string `json:"aggregateAccentColor,omitempty"`  // "#RRGGBB" bar fill; "" = auto 3-band
	AggregateAccentMode   string `json:"aggregateAccentMode,omitempty"`   // custom | genre | source; "" = auto 3-band
	AggregateValueColor   string `json:"aggregateValueColor,omitempty"`   // "#RRGGBB" value text; "" = default
	AggregateBarOffset    int    `json:"aggregateBarOffset,omitempty"`    // px nudge inward from the edge; 0 = flush
	AggregateBarScale     int    `json:"aggregateBarScale,omitempty"`     // percent of the default bar height; 0 = 100
	AggregateRatingSource string `json:"aggregateRatingSource,omitempty"` // overall | critics | audience; "" = overall
	// AggregatePillPos anchors the score pills the minimal, average and dual
	// presentations draw. tl|tr|bl|br|tc|bc; "" keeps each presentation's own
	// default (dual splits top and bottom, the rest sit top centre). A set
	// position stacks a dual pair together at that corner, critics above
	// audience.
	AggregatePillPos string `json:"aggregatePillPos,omitempty"`
	// AggregateAccentShape decides how an accent colour lands on a pill that
	// carries no label, so has no rail to fill. "outline" traces the capsule and
	// leaves the body dark; "strip" draws a centred bar along the top edge.
	// "" is outline.
	AggregateAccentShape string `json:"aggregateAccentShape,omitempty"`
	// Critics and audience carry their own accent and value colours, so a dual
	// presentation can tell the two scores apart. Each falls back to the shared
	// colour above when it is unset.
	AggregateCriticsAccentColor  string `json:"aggregateCriticsAccentColor,omitempty"`
	AggregateAudienceAccentColor string `json:"aggregateAudienceAccentColor,omitempty"`
	AggregateCriticsValueColor   string `json:"aggregateCriticsValueColor,omitempty"`
	AggregateAudienceValueColor  string `json:"aggregateAudienceValueColor,omitempty"`
	// AggregateDynamicStops maps scores to colours for the "dynamic" accent
	// mode, as "score:#RRGGBB" pairs on a 0-100 scale, e.g.
	// "0:#7f1d1d,40:#dc2626,75:#84cc16". Colours are interpolated between stops.
	// Empty falls back to the built-in red/amber/green bands.
	AggregateDynamicStops string `json:"aggregateDynamicStops,omitempty"`
	// AggregateFillByScore fills the whole pill with the resolved accent instead
	// of tinting only the accent rail.
	AggregateFillByScore bool `json:"aggregateFillByScore,omitempty"`
	// AggregatePillBodyTint blends the accent into the dark pill body at this
	// strength (0-100), leaving the rail its own colour: a dark-accent capsule
	// with a bright edge. 0 keeps the body dark; AggregateFillByScore is the
	// separate full-strength fill.
	AggregatePillBodyTint int `json:"aggregatePillBodyTint,omitempty"`
	// AggregatePillIcon names a bundled rating mark to draw inside the
	// single-score pills the minimal and average presentations use. "" draws
	// none.
	AggregatePillIcon string `json:"aggregatePillIcon,omitempty"`
	// AggregateDualIcons marks the dual pills with the critics and audience
	// glyphs, which tells the pair apart without the CRITICS/AUDIENCE text.
	AggregateDualIcons bool `json:"aggregateDualIcons,omitempty"`
	// The accent rail is the colour bar on an aggregate badge. Nil visibility
	// means shown; the offset nudges it along the badge.
	AggregateAccentBarVisible *bool  `json:"aggregateAccentBarVisible,omitempty"`
	AggregateAccentBarOffset  int    `json:"aggregateAccentBarOffset,omitempty"`
	ScorebarStyle             string `json:"scorebarStyle,omitempty"` // progress | solid | gradient | dynamic; "" = progress
	// Scorebar band overrides. When a color is set it replaces the built-in
	// green/amber/red for that band; thresholds (0-10) move the band boundaries.
	ScorebarLowColor      string  `json:"scorebarLowColor,omitempty"`
	ScorebarMidColor      string  `json:"scorebarMidColor,omitempty"`
	ScorebarHighColor     string  `json:"scorebarHighColor,omitempty"`
	ScorebarLowThreshold  float64 `json:"scorebarLowThreshold,omitempty"`  // below = low band; 0 = default 5.0
	ScorebarHighThreshold float64 `json:"scorebarHighThreshold,omitempty"` // at/above = high band; 0 = default 8.0
}

// QualityBadgeConfig groups the quality-badge (4K/HDR/DV/…) styling controls.
// Zero values keep the original fixed appearance.
type QualityBadgeConfig struct {
	QualityBadgesPos             string `json:"qualityBadgesPos,omitempty"`             // tl|tr|bl|br|tc|bc; "" = tr
	QualityBadgeScale            int    `json:"qualityBadgeScale,omitempty"`            // percent 70-200; 0 = 100
	QualityBadgeOffsetX          int    `json:"qualityBadgeOffsetX,omitempty"`          //
	QualityBadgeOffsetY          int    `json:"qualityBadgeOffsetY,omitempty"`          //
	QualityBadgesStyle           string `json:"qualityBadgesStyle,omitempty"`           // glass | plain | tile
	QualityBadgesMax             *int   `json:"qualityBadgesMax,omitempty"`             // cap on badge count; nil = no cap
	QualityBadgesTileAccentColor string `json:"qualityBadgesTileAccentColor,omitempty"` // "#RRGGBB" for the tile style
	// QualityBadgesHidden draws none of them while leaving the selection alone,
	// so turning them back on does not mean picking every badge again.
	QualityBadgesHidden bool `json:"qualityBadgesHidden,omitempty"`
	// QualityBadgesMode is "" for every picked badge or "best" for one
	// resolution tier.
	QualityBadgesMode string `json:"qualityBadgesMode,omitempty"`
}

// RingShapes lists the badge shapes the rating ring can take besides the
// default progress ring.
var RingShapes = map[string]bool{
	"disc": true, "chip": true, "hexagon": true, "shield": true, "verdict": true,
	"diamond": true, "seal": true, "bars": true, "fillpill": true, "dial": true,
}

// RatingRingConfig groups the compact rating-ring options beyond the existing
// flat RatingRing/RatingRingPos/RatingRingColor fields.
type RatingRingConfig struct {
	RingScale          int    `json:"ringScale,omitempty"`   // percent of the default ring size; 0 = 100
	RingOffsetX        int    `json:"ringOffsetX,omitempty"` // px nudge from the corner
	RingOffsetY        int    `json:"ringOffsetY,omitempty"`
	RingCenterOpacity  int    `json:"ringCenterOpacity,omitempty"`  // opacity of the centre disk; -1 = invisible, 0 = default, 1-100 opacity
	RingValueSource    string `json:"ringValueSource,omitempty"`    // "" / "overall" = average, else a provider (e.g. "imdb")
	RingProgressSource string `json:"ringProgressSource,omitempty"` // source for the arc fill; same values
	RingGlow           *bool  `json:"ringGlow,omitempty"`           // halo around the arc; nil = on
	RingShape          string `json:"ringShape,omitempty"`          // "" = progress ring; else a key of RingShapes
	RingPerSource      bool   `json:"ringPerSource,omitempty"`      // one ring per selected source instead of one combined ring
	RingLogoPosition   string `json:"ringLogoPosition,omitempty"`   // per-source mark: "" / "below" or "above"
	// RingCriticsPriority and RingAudiencePriority order the sources the
	// "priority-critics" and "priority-audience" modes walk: the first one with
	// a score wins. Empty keeps the built-in order.
	RingCriticsPriority  []string `json:"ringCriticsPriority,omitempty"`
	RingAudiencePriority []string `json:"ringAudiencePriority,omitempty"`
}

// PerSurfaceBaseConfig groups per-surface base-artwork options that aren't
// badge styling. Only meaningful on the surface they name.
type PerSurfaceBaseConfig struct {
	LogoBackground     string `json:"logoBackground,omitempty"`     // transparent (default) | dark
	EpisodeArtworkMode string `json:"episodeArtworkMode,omitempty"` // still (default) | series | streaming
}

// AgeRatingConfig groups the age/content-rating badge styling. The badge's
// on/off (AgeRating) and position (AgeRatingPos) stay flat.
type AgeRatingConfig struct {
	AgeRatingBadgeStyle string `json:"ageRatingBadgeStyle,omitempty"` // glass | plain | tile
	AgeRatingTileColor  string `json:"ageRatingTileColor,omitempty"`  // "#RRGGBB" for the tile style
	// The genre badge exposes these; the age rating badge did not, so its glass
	// style could not be tuned at all and its border could not be aimed. Same
	// names and same defaults, so a blank field renders as it always has.
	AgeRatingBackgroundOpacity int     `json:"ageRatingBackgroundOpacity,omitempty"` // 0-100; 0 = the style's own
	AgeRatingBorderWidth       float64 `json:"ageRatingBorderWidth,omitempty"`       // px; 0 = the style's own, <0 = off
	AgeRatingBorderColor       string  `json:"ageRatingBorderColor,omitempty"`       // "#RRGGBB"; "" = the style's own
	AgeRatingBorderOpacity     int     `json:"ageRatingBorderOpacity,omitempty"`     // 0-100; 0 = the style's own
	AgeRatingLabelColor        string  `json:"ageRatingLabelColor,omitempty"`        // "#RRGGBB"; "" = the style's own
	// The release-status badge takes the same treatments as the age badge, so
	// the two corner plates can be styled to match.
	TopRatedBadgeStyle             string  `json:"topRatedBadgeStyle,omitempty"`             // glass|square|plain|tile|silver
	TopRatedTileColor              string  `json:"topRatedTileColor,omitempty"`              // "#RRGGBB" for the tile style
	ReleaseStatusBadgeStyle        string  `json:"releaseStatusBadgeStyle,omitempty"`        // glass | plain | tile | square | silver | pill
	ReleaseStatusTileColor         string  `json:"releaseStatusTileColor,omitempty"`         // "#RRGGBB" for the tile style
	ReleaseStatusLabelColor        string  `json:"releaseStatusLabelColor,omitempty"`        // "#RRGGBB"; "" = the state's accent
	ReleaseStatusBackgroundOpacity int     `json:"releaseStatusBackgroundOpacity,omitempty"` // 0-100; 0 = the style's own
	ReleaseStatusCase              string  `json:"releaseStatusCase,omitempty"`              // upper | normal | title; "" = normal on pill, upper otherwise
	ReleaseStatusFont              string  `json:"releaseStatusFont,omitempty"`              // sans | serif | mono | display; "" = default
	ReleaseStatusDateFormat        string  `json:"releaseStatusDateFormat,omitempty"`        // day-month | month-day; "" = day month year
	ReleaseStatusBorderWidth       float64 `json:"releaseStatusBorderWidth,omitempty"`       // px; 0 = hairline, <0 = off
	ReleaseStatusBorderColor       string  `json:"releaseStatusBorderColor,omitempty"`       // "#RRGGBB"; "" = the status colour
	ReleaseStatusBorderOpacity     int     `json:"releaseStatusBorderOpacity,omitempty"`     // 0-100; 0 = the style's own
}

// TrendingConfig groups the trending-tag styling not already covered by the
// existing Trending/TrendingStyle fields.
type TrendingConfig struct {
	TrendingPos       string `json:"trendingPos,omitempty"` // tl|tr|bl|br|tc|bc; "" = tl
	TrendingOffsetX   int    `json:"trendingOffsetX,omitempty"`
	TrendingOffsetY   int    `json:"trendingOffsetY,omitempty"`
	TrendingScale     int    `json:"trendingScale,omitempty"`
	TrendingTextColor string `json:"trendingTextColor,omitempty"` // "#RRGGBB" for the trending label text
	// TrendingTagStyle is the tag's surface treatment, separate from the glyph
	// choice above: glass (the default warm capsule), square (sharp corners) or
	// plain (glyph and label with no surface).
	TrendingTagStyle string `json:"trendingTagStyle,omitempty"`
	// TrendingAccentColor tints the capsule/square surface's hairline border.
	// "" keeps the built-in warm orange hairline.
	TrendingAccentColor string `json:"trendingAccentColor,omitempty"`
	// TrendingTileColor fills the trending tag's and rank tab's tile; "" keeps the dark default.
	TrendingTileColor string `json:"trendingTileColor,omitempty"`
}

// GenreBadgeConfig groups the genre-badge styling controls. v2 exposed these
// per surface (poster*/backdrop*/thumbnail*/logo*); v3 needs one field each
// because the surfaces envelope already resolves an independent Config per
// surface. Zero values mean "use the built-in default", so an unset config
// renders exactly as before these fields existed.
type GenreBadgeConfig struct {
	// GenreFamilyColors maps a genre family id (e.g. "scifantasy") to a
	// "#RRGGBB" accent that replaces the built-in one for that family. An
	// absent key keeps the default, so clearing an entry tracks future changes
	// to it.
	GenreFamilyColors           map[string]string `json:"genreFamilyColors,omitempty"`
	GenreBadgeAnimeGrouping     string            `json:"genreBadgeAnimeGrouping,omitempty"`     // split | animation | secondary; "" = split
	GenreBadgeMode              string            `json:"genreBadgeMode,omitempty"`              // off | text | icon | both
	GenreBadgeStyle             string            `json:"genreBadgeStyle,omitempty"`             // glass | square | plain | clean | tile | pill; "" = default
	GenreBadgeFont              string            `json:"genreBadgeFont,omitempty"`              // sans | serif | mono | display; "" = default
	GenreBadgeScale             int               `json:"genreBadgeScale,omitempty"`             // percent 70-300; 0 = 100
	GenreBadgeOffsetX           int               `json:"genreBadgeOffsetX,omitempty"`           // px nudge from the resolved corner
	GenreBadgeOffsetY           int               `json:"genreBadgeOffsetY,omitempty"`           //
	GenreBadgeBorderWidth       float64           `json:"genreBadgeBorderWidth,omitempty"`       // px; 0 = default hairline, <0 = off
	GenreBadgeBackgroundOpacity int               `json:"genreBadgeBackgroundOpacity,omitempty"` // 0-100; 0 = default
	GenreBadgeTileAccentColor   string            `json:"genreBadgeTileAccentColor,omitempty"`   // "#RRGGBB" for the tile style
	// One accent used to reach the label and the border together, so a colour
	// could be changed but not aimed. These four take an element each and fall
	// back to the tile accent, which keeps every existing config rendering as
	// it did.
	GenreBadgeLabelColor       string `json:"genreBadgeLabelColor,omitempty"`       // "#RRGGBB"; "" = the family accent
	GenreBadgeBorderColor      string `json:"genreBadgeBorderColor,omitempty"`      // "#RRGGBB"; "" = the style's own
	GenreBadgeBorderOpacity    int    `json:"genreBadgeBorderOpacity,omitempty"`    // 0-100; 0 = the style's own
	GenreBadgeBorderSourceTint bool   `json:"genreBadgeBorderSourceTint,omitempty"` // border takes the genre family's colour
	// GenreBadgeAccent places the accent on the plate. v2 ran it down the left
	// edge; "" keeps each style's own placement.
	GenreBadgeAccent string `json:"genreBadgeAccent,omitempty"` // left | top | none; "" = per style
	// GenreBadgeLabel picks what the plate says. v2 printed the first genre on
	// its own in capitals; "" keeps the list.
	GenreBadgeLabel string `json:"genreBadgeLabel,omitempty"` // primary | list | family; "" = list
	// GenreBadgeCase sets the label's casing independently of which label was
	// chosen. "" keeps what each label mode did on its own: capitals for the
	// first-only label, the source's spelling otherwise.
	GenreBadgeCase string `json:"genreBadgeCase,omitempty"` // upper | normal; "" = per label
	// GenreBadgeMaxGenres caps how many genres the list names. 0 lets the fit
	// check decide, which is a different job: a fixed count is editorial.
	GenreBadgeMaxGenres int `json:"genreBadgeMaxGenres,omitempty"` // 0 = auto; 1-3
	// GenreBadgeShortNames renames the long genres to their short forms, so a
	// list reads cleanly. Off keeps the source's own spelling.
	GenreBadgeShortNames bool `json:"genreBadgeShortNames,omitempty"`
}

const blurFeatherDefault = 100

// BottomFeather is the bottom blur's feather as a 0-100 percentage.
func (c Config) BottomFeather() int { return featherOrDefault(c.BottomBlurFeather) }

// TopFeather is the top blur's feather as a 0-100 percentage.
func (c Config) TopFeather() int { return featherOrDefault(c.TopBlurFeather) }

func featherOrDefault(p *int) int {
	if p == nil {
		return blurFeatherDefault
	}
	return *p
}

// Default returns a Config populated with production defaults.
func Default() Config {
	return Config{
		Size:                  SizeSmall,
		OutputFormat:          OutputAuto,
		OutputQuality:         render.DefaultQuality,
		ArtworkSource:         ArtworkTMDB,
		Language:              "en",
		TextPreference:        TextOriginal,
		Ratings:               []string{"tmdb", "imdb"},
		RatingsLayout:         LayoutBottom,
		BadgeStyle:            BadgePill,
		BadgeTheme:            ThemeDark,
		AgeRating:             true,
		MetaLineAgeRating:     true,
		MetaLineGenre:         true,
		RatingUnavailableMark: false,
		BadgeShadow:           true,
		AgeRatingPos:          "inherit",
		TrendingStyle:         TrendingArrowWord,
	}
}

// raw is the loose JSON shape we accept from profile config fields.
type raw struct {
	OutputFormat                  *string   `json:"outputFormat"`
	OutputQuality                 *int      `json:"outputQuality"`
	Size                          *string   `json:"size"`
	ArtworkSource                 *string   `json:"artworkSource"`
	ArtworkSourceMovie            *string   `json:"artworkSourceMovie"`
	ArtworkSourceSeries           *string   `json:"artworkSourceSeries"`
	ArtworkSourceAnime            *string   `json:"artworkSourceAnime"`
	Language                      *string   `json:"language"`
	FallbackLanguage              *string   `json:"fallbackLanguage"`
	LogoCountryOnly               *bool     `json:"logoCountryOnly"`
	TextPreference                *string   `json:"textPreference"`
	Ratings                       *[]string `json:"ratings"`
	RatingsLayout                 *string   `json:"ratingsLayout"`
	BadgeStyle                    *string   `json:"badgeStyle"`
	BadgeTheme                    *string   `json:"badgeTheme"`
	Badges                        []string  `json:"badges"`
	AgeRating                     *bool     `json:"ageRating"`
	GenrePlaceholder              *bool     `json:"genrePlaceholder"`
	AgeRatingPlaceholder          *bool     `json:"ageRatingPlaceholder"`
	RatingRingPlaceholder         *bool     `json:"ratingRingPlaceholder"`
	RatingRingPlaceholderColor    *string   `json:"ratingRingPlaceholderColor"`
	PlaceholderStyle              *string   `json:"placeholderStyle"`
	RatingUnavailableMark         *bool     `json:"ratingUnavailableMark"`
	BadgeShadow                   *bool     `json:"badgeShadow"`
	BadgeFrost                    *int      `json:"badgeFrost"`
	AgeRatingPos                  *string   `json:"ageRatingPos"`
	AgeRatingOffsetX              *int      `json:"ageRatingOffsetX"`
	AgeRatingOffsetY              *int      `json:"ageRatingOffsetY"`
	AgeRatingScale                *int      `json:"ageRatingScale"`
	ReleaseStatus                 *bool     `json:"releaseStatus"`
	ReleaseStatusPos              *string   `json:"releaseStatusPos"`
	ReleaseStatusOffsetX          *int      `json:"releaseStatusOffsetX"`
	ReleaseStatusOffsetY          *int      `json:"releaseStatusOffsetY"`
	ReleaseStatusScale            *int      `json:"releaseStatusScale"`
	ReleaseStatusHideDigital      *bool     `json:"releaseStatusHideDigital"`
	ReleaseStatusPreferDisc       *bool     `json:"releaseStatusPreferDisc"`
	TopRated                      *bool     `json:"topRated"`
	TopRatedPos                   *string   `json:"topRatedPos"`
	TopRatedOffsetX               *int      `json:"topRatedOffsetX"`
	TopRatedOffsetY               *int      `json:"topRatedOffsetY"`
	TopRatedScale                 *int      `json:"topRatedScale"`
	Awards                        *bool     `json:"awards"`
	AwardsPos                     *string   `json:"awardsPos"`
	AwardsOffsetX                 *int      `json:"awardsOffsetX"`
	AwardsOffsetY                 *int      `json:"awardsOffsetY"`
	AwardsScale                   *int      `json:"awardsScale"`
	AwardsBorderWidth             *float64  `json:"awardsBorderWidth"`
	Stinger                       *bool     `json:"stinger"`
	StingerPos                    *string   `json:"stingerPos"`
	StingerOffsetX                *int      `json:"stingerOffsetX"`
	StingerOffsetY                *int      `json:"stingerOffsetY"`
	StingerScale                  *int      `json:"stingerScale"`
	Genre                         *bool     `json:"genre"`
	GenrePos                      *string   `json:"genrePos"`
	Providers                     *bool     `json:"providers"`
	ProvidersCountry              *string   `json:"providersCountry"`
	NetworkTileColor              *string   `json:"networkTileColor"`
	ProvidersPos                  *string   `json:"providersPos"`
	ProvidersLayout               *string   `json:"providersLayout"`
	ProvidersAllow                *[]string `json:"providersAllow"`
	ProvidersMax                  *int      `json:"providersMax"`
	ProvidersLogos                *string   `json:"providersLogos"`
	ProvidersStyle                *string   `json:"providersStyle"`
	Studio                        *bool     `json:"studio"`
	StudioPos                     *string   `json:"studioPos"`
	StudioMax                     *int      `json:"studioMax"`
	StudioStyle                   *string   `json:"studioStyle"`
	StudioScale                   *int      `json:"studioScale"`
	StudioOffsetX                 *int      `json:"studioOffsetX"`
	StudioOffsetY                 *int      `json:"studioOffsetY"`
	ProvidersSubscriptionOnly     *bool     `json:"providersSubscriptionOnly"`
	ProviderBadgeScale            *int      `json:"providerBadgeScale"`
	ProviderBadgeOffsetX          *int      `json:"providerBadgeOffsetX"`
	ProviderBadgeOffsetY          *int      `json:"providerBadgeOffsetY"`
	RatingsMovie                  []string  `json:"ratingsMovie"`
	RatingsSeries                 []string  `json:"ratingsSeries"`
	RatingsAnime                  []string  `json:"ratingsAnime"`
	MetaLine                      *bool     `json:"metaLine"`
	MetaLineAgeRating             *bool     `json:"metaLineAgeRating"`
	MetaLineGenre                 *bool     `json:"metaLineGenre"`
	MetaLineScale                 *int      `json:"metaLineScale"`
	MetaLineOffsetX               *int      `json:"metaLineOffsetX"`
	MetaLineOffsetY               *int      `json:"metaLineOffsetY"`
	AggregateAccentWidth          *int      `json:"aggregateAccentWidth"`
	RatingBadgeDensity            *int      `json:"ratingBadgeDensity"`
	RatingBadgeGap                *int      `json:"ratingBadgeGap"`
	RatingIconGap                 *int      `json:"ratingIconGap"`
	RatingBadgeBorderSourceTint   *bool     `json:"ratingBadgeBorderSourceTint"`
	RatingBadgeBorderGlow         *bool     `json:"ratingBadgeBorderGlow"`
	RatingBadgeBorderGlowStrength *int      `json:"ratingBadgeBorderGlowStrength"`
	RatingBadgeBorderColor        *string   `json:"ratingBadgeBorderColor"`
	RatingValueColor              *string   `json:"ratingValueColor"`
	RatingBadgeBorderOpacity      *int      `json:"ratingBadgeBorderOpacity"`
	RatingBadgeBackgroundOpacity  *int      `json:"ratingBadgeBackgroundOpacity"`
	RatingBadgeBorderWidth        *int      `json:"ratingBadgeBorderWidth"`
	IconPlateFilled               *bool     `json:"iconPlateFilled"`
	IconOutlineColor              *string   `json:"iconOutlineColor"`
	IconOutlineWidth              *int      `json:"iconOutlineWidth"`
	NoBackgroundBadgeOutlineColor *string   `json:"noBackgroundBadgeOutlineColor"`
	NoBackgroundBadgeOutlineWidth *int      `json:"noBackgroundBadgeOutlineWidth"`
	NoBackgroundBadgeOutlineGlow  *bool     `json:"noBackgroundBadgeOutlineGlow"`
	AggregateBar                  *bool     `json:"aggregateBar"`
	AggregateBarPos               *string   `json:"aggregateBarPos"`
	Trending                      *bool     `json:"trending"`
	TrendingRank                  *bool     `json:"trendingRank"`
	TrendingRankScale             *int      `json:"trendingRankScale"`
	TrendingRankPos               *string   `json:"trendingRankPos"`
	TrendingRankBackgroundOpacity *int      `json:"trendingRankBackgroundOpacity"`
	TrendingRankBorderWidth       *float64  `json:"trendingRankBorderWidth"`
	TrendingRankBorderColor       *string   `json:"trendingRankBorderColor"`
	TrendingRankBorderOpacity     *int      `json:"trendingRankBorderOpacity"`
	TrendingStyle                 *string   `json:"trendingStyle"`
	BackdropAsPoster              *bool     `json:"backdropAsPoster"`
	HideCinemetaRating            *bool     `json:"hideCinemetaRating"`
	WatchedProgress               *bool     `json:"watchedProgress"`
	WatchedSource                 *string   `json:"watchedSource"`
	WatchedBarColor               *string   `json:"watchedBarColor"`
	WatchedBarScale               *int      `json:"watchedBarScale"`
	BackdropLogo                  *bool     `json:"backdropLogo"`
	LogoWidth                     *int      `json:"logoWidth"`
	LogoHeight                    *int      `json:"logoHeight"`
	LogoPos                       *int      `json:"logoPos"`
	LogoAnchor                    *string   `json:"logoAnchor"`
	LogoScrimSize                 *int      `json:"logoScrimSize"`
	LogoScrimOpacity              *int      `json:"logoScrimOpacity"`
	LogoShadowOffsetX             *int      `json:"logoShadowOffsetX"`
	LogoShadowOffsetY             *int      `json:"logoShadowOffsetY"`
	LogoShadowStyle               *string   `json:"logoShadowStyle"`
	LogoShadowColor               *string   `json:"logoShadowColor"`
	LogoFrost                     *bool     `json:"logoFrost"`
	LogoBottomMargin              *int      `json:"logoBottomMargin"`
	BottomFadeHeight              *int      `json:"bottomFadeHeight"`
	BottomFadeOpacity             *int      `json:"bottomFadeOpacity"`
	BottomFadeColor               *string   `json:"bottomFadeColor"`
	BottomBlurHeight              *int      `json:"bottomBlurHeight"`
	BottomBlurStrength            *int      `json:"bottomBlurStrength"`
	BottomBlurFeather             *int      `json:"bottomBlurFeather"`
	TopBlurHeight                 *int      `json:"topBlurHeight"`
	TopBlurStrength               *int      `json:"topBlurStrength"`
	TopBlurFeather                *int      `json:"topBlurFeather"`
	RatingRing                    *bool     `json:"ratingRing"`
	RatingRingPos                 *string   `json:"ratingRingPos"`
	RatingRingColor               *string   `json:"ratingRingColor"`

	rawGenre
	rawQuality
	rawTrending
	rawRating
	rawAggregate
	rawAge
	rawSurface
	rawRing
	rawRandom
}

// rawRandom is the loose parse shape for RandomPosterConfig.
type rawRandom struct {
	RandomPosterText           *string  `json:"randomPosterText"`
	RandomPosterLanguage       *string  `json:"randomPosterLanguage"`
	RandomPosterMinVoteCount   *int     `json:"randomPosterMinVoteCount"`
	RandomPosterMinVoteAverage *float64 `json:"randomPosterMinVoteAverage"`
	RandomPosterMinWidth       *int     `json:"randomPosterMinWidth"`
	RandomPosterMinHeight      *int     `json:"randomPosterMinHeight"`
	RandomPosterFallback       *string  `json:"randomPosterFallback"`
}

// rawGenre is the loose parse shape for GenreBadgeConfig, embedded in raw so its
// keys unmarshal from the same flat object.
type rawGenre struct {
	GenreFamilyColors           map[string]string `json:"genreFamilyColors"`
	GenreBadgeAnimeGrouping     *string           `json:"genreBadgeAnimeGrouping"`
	GenreBadgeMode              *string           `json:"genreBadgeMode"`
	GenreBadgeStyle             *string           `json:"genreBadgeStyle"`
	GenreBadgeFont              *string           `json:"genreBadgeFont"`
	GenreBadgeScale             *int              `json:"genreBadgeScale"`
	GenreBadgeOffsetX           *int              `json:"genreBadgeOffsetX"`
	GenreBadgeOffsetY           *int              `json:"genreBadgeOffsetY"`
	GenreBadgeBorderWidth       *float64          `json:"genreBadgeBorderWidth"`
	GenreBadgeBackgroundOpacity *int              `json:"genreBadgeBackgroundOpacity"`
	GenreBadgeTileAccentColor   *string           `json:"genreBadgeTileAccentColor"`
	GenreBadgeLabelColor        *string           `json:"genreBadgeLabelColor"`
	GenreBadgeBorderColor       *string           `json:"genreBadgeBorderColor"`
	GenreBadgeBorderOpacity     *int              `json:"genreBadgeBorderOpacity"`
	GenreBadgeBorderSourceTint  *bool             `json:"genreBadgeBorderSourceTint"`
	GenreBadgeAccent            *string           `json:"genreBadgeAccent"`
	GenreBadgeLabel             *string           `json:"genreBadgeLabel"`
	GenreBadgeCase              *string           `json:"genreBadgeCase"`
	GenreBadgeMaxGenres         *int              `json:"genreBadgeMaxGenres"`
	GenreBadgeShortNames        *bool             `json:"genreBadgeShortNames"`
}

// rawQuality and rawTrending mirror their config groups for parsing.
type rawQuality struct {
	QualityBadgesPos             *string `json:"qualityBadgesPos"`
	QualityBadgeScale            *int    `json:"qualityBadgeScale"`
	QualityBadgeOffsetX          *int    `json:"qualityBadgeOffsetX"`
	QualityBadgeOffsetY          *int    `json:"qualityBadgeOffsetY"`
	QualityBadgesStyle           *string `json:"qualityBadgesStyle"`
	QualityBadgesMax             *int    `json:"qualityBadgesMax"`
	QualityBadgesTileAccentColor *string `json:"qualityBadgesTileAccentColor"`
	QualityBadgesHidden          *bool   `json:"qualityBadgesHidden"`
	QualityBadgesMode            *string `json:"qualityBadgesMode"`
}

type rawTrending struct {
	TrendingTagStyle    *string `json:"trendingTagStyle"`
	TrendingPos         *string `json:"trendingPos"`
	TrendingOffsetX     *int    `json:"trendingOffsetX"`
	TrendingOffsetY     *int    `json:"trendingOffsetY"`
	TrendingScale       *int    `json:"trendingScale"`
	TrendingTextColor   *string `json:"trendingTextColor"`
	TrendingAccentColor *string `json:"trendingAccentColor"`
	TrendingTileColor   *string `json:"trendingTileColor"`
}

type rawAge struct {
	TopRatedBadgeStyle             *string  `json:"topRatedBadgeStyle"`
	TopRatedTileColor              *string  `json:"topRatedTileColor"`
	ReleaseStatusBadgeStyle        *string  `json:"releaseStatusBadgeStyle"`
	ReleaseStatusLabelColor        *string  `json:"releaseStatusLabelColor"`
	ReleaseStatusBackgroundOpacity *int     `json:"releaseStatusBackgroundOpacity"`
	ReleaseStatusCase              *string  `json:"releaseStatusCase"`
	ReleaseStatusFont              *string  `json:"releaseStatusFont"`
	ReleaseStatusDateFormat        *string  `json:"releaseStatusDateFormat"`
	ReleaseStatusBorderWidth       *float64 `json:"releaseStatusBorderWidth"`
	ReleaseStatusBorderColor       *string  `json:"releaseStatusBorderColor"`
	ReleaseStatusBorderOpacity     *int     `json:"releaseStatusBorderOpacity"`
	ReleaseStatusTileColor         *string  `json:"releaseStatusTileColor"`
	AgeRatingBadgeStyle            *string  `json:"ageRatingBadgeStyle"`
	AgeRatingTileColor             *string  `json:"ageRatingTileColor"`
	AgeRatingBackgroundOpacity     *int     `json:"ageRatingBackgroundOpacity"`
	AgeRatingBorderWidth           *float64 `json:"ageRatingBorderWidth"`
	AgeRatingBorderColor           *string  `json:"ageRatingBorderColor"`
	AgeRatingBorderOpacity         *int     `json:"ageRatingBorderOpacity"`
	AgeRatingLabelColor            *string  `json:"ageRatingLabelColor"`
}

type rawSurface struct {
	LogoBackground     *string `json:"logoBackground"`
	EpisodeArtworkMode *string `json:"episodeArtworkMode"`
}

type rawRing struct {
	RingScale            *int     `json:"ringScale"`
	RingOffsetX          *int     `json:"ringOffsetX"`
	RingOffsetY          *int     `json:"ringOffsetY"`
	RingCenterOpacity    *int     `json:"ringCenterOpacity"`
	RingValueSource      *string  `json:"ringValueSource"`
	RingProgressSource   *string  `json:"ringProgressSource"`
	RingGlow             *bool    `json:"ringGlow"`
	RingShape            *string  `json:"ringShape"`
	RingPerSource        *bool    `json:"ringPerSource"`
	RingLogoPosition     *string  `json:"ringLogoPosition"`
	RingCriticsPriority  []string `json:"ringCriticsPriority"`
	RingAudiencePriority []string `json:"ringAudiencePriority"`
}

type rawRating struct {
	RatingBadgeScale        *int               `json:"ratingBadgeScale"`
	StackedLineHidden       *bool              `json:"stackedLineHidden"`
	RatingIconHidden        *bool              `json:"ratingIconHidden"`
	RatingAccentBarHidden   *bool              `json:"ratingAccentBarHidden"`
	RatingsMax              *int               `json:"ratingsMax"`
	RatingBadgeOffsetX      *int               `json:"ratingBadgeOffsetX"`
	RatingBadgeOffsetY      *int               `json:"ratingBadgeOffsetY"`
	RatingOffsetXPillGlass  *int               `json:"ratingXOffsetPillGlass"`
	RatingOffsetYPillGlass  *int               `json:"ratingYOffsetPillGlass"`
	RatingOffsetXSquare     *int               `json:"ratingXOffsetSquare"`
	RatingOffsetYSquare     *int               `json:"ratingYOffsetSquare"`
	PosterEdgeOffset        *int               `json:"posterEdgeOffset"`
	ThumbnailSafeInset      *int               `json:"thumbnailSafeInset"`
	RatingsAnchored         *bool              `json:"ratingsAnchored"`
	BottomRatingsRow        *bool              `json:"bottomRatingsRow"`
	RatingsUniformWidth     *bool              `json:"ratingsUniformWidth"`
	RatingPresentation      *string            `json:"ratingPresentation"`
	RatingValueMode         *string            `json:"ratingValueMode"`
	RatingBadgeFont         *string            `json:"ratingBadgeFont"`
	RatingVoteCounts        *bool              `json:"ratingVoteCounts"`
	HideNativeScale         *bool              `json:"hideNativeScale"`
	MALEpisodeOnly          *bool              `json:"malEpisodeOnly"`
	RatingMinVotes          *bool              `json:"ratingMinVotes"`
	RatingMinVotesBySource  map[string]int     `json:"ratingMinVotesBySource"`
	IconShape               *string            `json:"iconShape"`
	SideRatingsPosition     *string            `json:"sideRatingsPosition"`
	SideRatingsOffset       *int               `json:"sideRatingsOffset"`
	RatingsMaxPerSide       *int               `json:"ratingsMaxPerSide"`
	RatingProviderOverrides map[string]string  `json:"ratingProviderOverrides"`
	RatingProviderIconScale map[string]int     `json:"ratingProviderIconScale"`
	RatingProviderIconURL   map[string]string  `json:"ratingProviderIconUrl"`
	CustomRatingLabel       *string            `json:"customRatingLabel"`
	CustomIconKeepRTMarks   *bool              `json:"customIconKeepRtMarks"`
	RatingProviderWeights   map[string]float64 `json:"ratingProviderWeights"`
}

type rawAggregate struct {
	AggregateAccentColor  *string `json:"aggregateAccentColor"`
	AggregateAccentMode   *string `json:"aggregateAccentMode"`
	AggregateValueColor   *string `json:"aggregateValueColor"`
	AggregateBarOffset    *int    `json:"aggregateBarOffset"`
	AggregateBarScale     *int    `json:"aggregateBarScale"`
	AggregateRatingSource *string `json:"aggregateRatingSource"`
	AggregatePillPos      *string `json:"aggregatePillPos"`
	AggregateAccentShape  *string `json:"aggregateAccentShape"`

	AggregateCriticsAccentColor  *string `json:"aggregateCriticsAccentColor"`
	AggregateAudienceAccentColor *string `json:"aggregateAudienceAccentColor"`
	AggregateCriticsValueColor   *string `json:"aggregateCriticsValueColor"`
	AggregateAudienceValueColor  *string `json:"aggregateAudienceValueColor"`
	AggregateDynamicStops        *string `json:"aggregateDynamicStops"`
	AggregateFillByScore         *bool   `json:"aggregateFillByScore"`
	AggregatePillBodyTint        *int    `json:"aggregatePillBodyTint"`
	AggregatePillIcon            *string `json:"aggregatePillIcon"`
	AggregateDualIcons           *bool   `json:"aggregateDualIcons"`
	AggregateAccentBarVisible    *bool   `json:"aggregateAccentBarVisible"`
	AggregateAccentBarOffset     *int    `json:"aggregateAccentBarOffset"`

	ScorebarStyle         *string  `json:"scorebarStyle"`
	ScorebarLowColor      *string  `json:"scorebarLowColor"`
	ScorebarMidColor      *string  `json:"scorebarMidColor"`
	ScorebarHighColor     *string  `json:"scorebarHighColor"`
	ScorebarLowThreshold  *float64 `json:"scorebarLowThreshold"`
	ScorebarHighThreshold *float64 `json:"scorebarHighThreshold"`
}

// Surfaces are the distinct render targets a single profile can style
// independently. They mirror the media-type path segments served by the API.
// This is the single source of truth for valid surfaces; server routing and
// validation derive from it rather than re-declaring the literals.
var Surfaces = []string{"poster", "backdrop", "thumbnail", "logo"}

// IsSurface reports whether name is a recognized render surface.
func IsSurface(name string) bool {
	for _, s := range Surfaces {
		if s == name {
			return true
		}
	}
	return false
}

// surfaceEnvelope is the optional per-surface wrapper. When a profile config
// carries a non-empty "surfaces" object, each render surface is configured
// independently. A flat config (no "surfaces" key) applies to every surface,
// preserving every profile saved before per-surface settings existed.
type surfaceEnvelope struct {
	Surfaces map[string]json.RawMessage `json:"surfaces"`
}

// ParseSurface resolves the Config for a single render surface from a profile
// config blob. The blob may be either the per-surface envelope
// {"surfaces":{"poster":{…},"backdrop":{…}}} or a legacy flat config that
// applies uniformly to every surface. A missing or unknown surface within an
// envelope falls back to the poster surface, then to Default(); a flat or empty
// blob is parsed as before.
func ParseSurface(data json.RawMessage, surface string) Config {
	if len(data) == 0 {
		return Default()
	}
	var env surfaceEnvelope
	if err := json.Unmarshal(data, &env); err == nil && len(env.Surfaces) > 0 {
		if sub, ok := env.Surfaces[surface]; ok {
			return Parse(sub)
		}
		// A surface the envelope never named still belongs to this profile, so
		// it takes the poster's look rather than the stock one.
		if sub, ok := env.Surfaces["poster"]; ok {
			slog.Warn("Config has no entry for this surface, so the poster's is used",
				"surface", surface)
			return Parse(sub)
		}
		slog.Warn("Config has no entry for this surface and no poster to fall back on",
			"surface", surface)
		return Default()
	}
	// Flat config — applies to every surface (legacy / live-preview shape).
	return Parse(data)
}

// Accepts reports whether Parse would read this config rather than fall back to
// defaults wholesale. Parse discards the entire blob when any one value carries
// the wrong JSON type, so a caller assembling a config from another source can
// use this to keep a single bad value from taking every other setting with it.
func Accepts(data json.RawMessage) bool {
	if len(data) == 0 {
		return true
	}
	var r raw
	return json.Unmarshal(data, &r) == nil
}

// Parse deserializes a flat profile config JSON blob into a normalized Config.
// Missing or invalid fields fall back to Default() values.
// An empty or nil blob returns Default().
func Parse(data json.RawMessage) Config {
	cfg := Default()
	if len(data) == 0 {
		return cfg
	}
	var r raw
	if err := json.Unmarshal(data, &r); err != nil {
		return cfg
	}
	if r.Size != nil {
		if v := normalizeMediaSize(*r.Size); v != "" {
			cfg.Size = v
		}
	}
	if r.OutputFormat != nil {
		if v := normalizeOutputFormat(*r.OutputFormat); v != "" {
			cfg.OutputFormat = v
		}
	}
	if r.OutputQuality != nil && *r.OutputQuality > 0 {
		cfg.OutputQuality = clampInt(*r.OutputQuality, 40, 100)
	}
	if r.ArtworkSource != nil {
		if v := normalizeArtworkSource(*r.ArtworkSource); v != "" {
			cfg.ArtworkSource = v
		}
	}
	if r.ArtworkSourceMovie != nil {
		if v := normalizeArtworkSource(*r.ArtworkSourceMovie); v != "" {
			cfg.ArtworkSourceMovie = v
		}
	}
	if r.ArtworkSourceSeries != nil {
		if v := normalizeArtworkSource(*r.ArtworkSourceSeries); v != "" {
			cfg.ArtworkSourceSeries = v
		}
	}
	if r.ArtworkSourceAnime != nil {
		if v := normalizeArtworkSource(*r.ArtworkSourceAnime); v != "" {
			cfg.ArtworkSourceAnime = v
		}
	}
	if r.Language != nil {
		if v, ok := configLanguage(*r.Language); ok {
			cfg.Language = v
			reportDroppedRegion("language", *r.Language, cfg.Language)
		}
	}
	if r.FallbackLanguage != nil {
		if v, ok := configLanguage(*r.FallbackLanguage); ok {
			cfg.FallbackLanguage = v
			reportDroppedRegion("fallbackLanguage", *r.FallbackLanguage, cfg.FallbackLanguage)
		}
	}
	if r.LogoCountryOnly != nil {
		cfg.LogoCountryOnly = *r.LogoCountryOnly
	}
	if r.TextPreference != nil {
		if v := normalizeTextPreference(*r.TextPreference); v != "" {
			cfg.TextPreference = v
		}
	}
	// A pointer so an explicit empty selection is distinguishable from the key
	// being absent. Deselecting every source has to mean no rating badges, not
	// a silent return to the default pair.
	if r.Ratings != nil {
		cfg.Ratings = dedupeStrings(*r.Ratings)
	}
	if r.RatingsLayout != nil {
		if v := normalizeRatingsLayout(*r.RatingsLayout); v != "" {
			cfg.RatingsLayout = v
		}
	}
	if r.BadgeStyle != nil {
		switch strings.ToLower(strings.TrimSpace(*r.BadgeStyle)) {
		case "pill":
			cfg.BadgeStyle = BadgePill
		case "square":
			cfg.BadgeStyle = BadgeSquare
		case "glass":
			cfg.BadgeStyle = BadgeGlass
		// v2 names these "No Background" and "Tile Dark".
		case "plain", "none", "no-background", "nobackground":
			cfg.BadgeStyle = BadgePlain
		case "tile":
			cfg.BadgeStyle = BadgeTile
		case "stacked":
			cfg.BadgeStyle = BadgeStacked
		}
	}
	if r.BadgeTheme != nil {
		switch strings.ToLower(strings.TrimSpace(*r.BadgeTheme)) {
		case "dark":
			cfg.BadgeTheme = ThemeDark
		case "light":
			cfg.BadgeTheme = ThemeLight
		}
	}
	// A v2 badge list carries features as well as quality tiles; split them so
	// the tiles are drawn and the features raise their own setting instead of
	// being printed as words. A setting the config states explicitly wins.
	var badgeFeatures map[string]bool
	if len(r.Badges) > 0 {
		cfg.Badges, badgeFeatures = normalizeBadges(r.Badges)
	}
	if badgeFeatures[featureAgeRating] && r.AgeRating == nil {
		cfg.AgeRating = true
	}
	if badgeFeatures[featureRelease] && r.ReleaseStatus == nil {
		cfg.ReleaseStatus = true
	}
	if badgeFeatures[featureTrending] && r.Trending == nil {
		cfg.Trending = true
	}
	if badgeFeatures[featureTopRated] && r.TopRated == nil {
		cfg.TopRated = true
	}
	if badgeFeatures[featureProviders] && r.Providers == nil {
		cfg.Providers = true
	}
	if r.AgeRating != nil {
		cfg.AgeRating = *r.AgeRating
	}
	if r.GenrePlaceholder != nil {
		cfg.GenrePlaceholder = *r.GenrePlaceholder
	}
	if r.AgeRatingPlaceholder != nil {
		cfg.AgeRatingPlaceholder = *r.AgeRatingPlaceholder
	}
	if r.RatingRingPlaceholder != nil {
		cfg.RatingRingPlaceholder = *r.RatingRingPlaceholder
	}
	if r.PlaceholderStyle != nil {
		if v := strings.ToLower(strings.TrimSpace(*r.PlaceholderStyle)); v == "value" || v == "marker" {
			cfg.PlaceholderStyle = v
		}
	}
	if r.BadgeShadow != nil {
		cfg.BadgeShadow = *r.BadgeShadow
	}
	if r.BadgeFrost != nil && *r.BadgeFrost != 0 {
		cfg.BadgeFrost = clampInt(*r.BadgeFrost, 0, 100)
	}
	if r.RatingUnavailableMark != nil {
		cfg.RatingUnavailableMark = *r.RatingUnavailableMark
	}
	if r.AgeRatingPos != nil {
		if p := badgePos(*r.AgeRatingPos); p != "" {
			cfg.AgeRatingPos = p
		}
	}
	if r.ReleaseStatus != nil {
		cfg.ReleaseStatus = *r.ReleaseStatus
	}
	if r.ReleaseStatusPos != nil {
		if p := badgePos(*r.ReleaseStatusPos); p != "" {
			cfg.ReleaseStatusPos = p
		}
	}
	if r.TopRated != nil {
		cfg.TopRated = *r.TopRated
	}
	if r.TopRatedPos != nil {
		if p := badgePos(*r.TopRatedPos); p != "" {
			cfg.TopRatedPos = p
		}
	}
	if r.Awards != nil {
		cfg.Awards = *r.Awards
	}
	if r.AwardsPos != nil {
		if p := badgePos(*r.AwardsPos); p != "" {
			cfg.AwardsPos = p
		}
	}
	if r.Stinger != nil {
		cfg.Stinger = *r.Stinger
	}
	if r.StingerPos != nil {
		if p := badgePos(*r.StingerPos); p != "" {
			cfg.StingerPos = p
		}
	}
	if r.Genre != nil {
		cfg.Genre = *r.Genre
	}
	if r.GenrePos != nil {
		if p := badgePos(*r.GenrePos); p != "" {
			cfg.GenrePos = p
		}
	}
	if r.Providers != nil {
		cfg.Providers = *r.Providers
	}
	if r.ProvidersCountry != nil && isCountryCode(strings.ToUpper(strings.TrimSpace(*r.ProvidersCountry))) {
		cfg.ProvidersCountry = strings.ToUpper(strings.TrimSpace(*r.ProvidersCountry))
	}
	if r.RatingRingPlaceholderColor != nil && isHexColor(*r.RatingRingPlaceholderColor) {
		cfg.RatingRingPlaceholderColor = strings.TrimSpace(*r.RatingRingPlaceholderColor)
	}
	if r.NetworkTileColor != nil && isHexColor(*r.NetworkTileColor) {
		cfg.NetworkTileColor = strings.TrimSpace(*r.NetworkTileColor)
	}
	if r.ProvidersPos != nil {
		if p := sixPos(*r.ProvidersPos); p != "" {
			cfg.ProvidersPos = p
		}
	}
	if r.ProvidersLayout != nil {
		switch strings.ToLower(strings.TrimSpace(*r.ProvidersLayout)) {
		case "column", "vertical", "stack", "stacked":
			cfg.ProvidersLayout = "column"
		case "row", "horizontal":
			cfg.ProvidersLayout = ""
		}
	}
	if r.ProvidersAllow != nil {
		var names []string
		for _, n := range dedupeStrings(*r.ProvidersAllow) {
			if n = strings.TrimSpace(n); n != "" && len(n) <= 60 && len(names) < 25 {
				names = append(names, n)
			}
		}
		cfg.ProvidersAllow = names
	}
	if r.ProvidersMax != nil && *r.ProvidersMax != 0 {
		cfg.ProvidersMax = clampInt(*r.ProvidersMax, 1, 5)
	}
	if r.ProvidersLogos != nil {
		switch strings.ToLower(strings.TrimSpace(*r.ProvidersLogos)) {
		case "full":
			cfg.ProvidersLogos = "full"
		case "icon", "icons":
			cfg.ProvidersLogos = ""
		}
	}
	if r.ProvidersStyle != nil {
		if v, ok := logoStyle(*r.ProvidersStyle); ok {
			cfg.ProvidersStyle = v
		}
	}
	if r.Studio != nil {
		cfg.Studio = *r.Studio
	}
	if r.StudioPos != nil {
		if p := sixPos(*r.StudioPos); p != "" {
			cfg.StudioPos = p
		}
	}
	if r.StudioMax != nil && *r.StudioMax != 0 {
		cfg.StudioMax = clampInt(*r.StudioMax, 1, 2)
	}
	if r.StudioStyle != nil {
		if v, ok := logoStyle(*r.StudioStyle); ok {
			cfg.StudioStyle = v
		}
	}
	if r.StudioScale != nil && *r.StudioScale != 0 {
		cfg.StudioScale = clampInt(*r.StudioScale, 70, 400)
	}
	if r.StudioOffsetX != nil {
		cfg.StudioOffsetX = clampInt(*r.StudioOffsetX, -1200, 1200)
	}
	if r.StudioOffsetY != nil {
		cfg.StudioOffsetY = clampInt(*r.StudioOffsetY, -1200, 1200)
	}
	if r.ProvidersSubscriptionOnly != nil {
		cfg.ProvidersSubscriptionOnly = *r.ProvidersSubscriptionOnly
	}
	if r.ProviderBadgeScale != nil && *r.ProviderBadgeScale != 0 {
		// 200 was not enough on a large or 4k poster, where the chips still read
		// as small. Rating badges go higher.
		cfg.ProviderBadgeScale = clampInt(*r.ProviderBadgeScale, 70, 400)
	}
	if r.ProviderBadgeOffsetX != nil {
		cfg.ProviderBadgeOffsetX = clampInt(*r.ProviderBadgeOffsetX, -1200, 1200)
	}
	if r.ProviderBadgeOffsetY != nil {
		cfg.ProviderBadgeOffsetY = clampInt(*r.ProviderBadgeOffsetY, -1200, 1200)
	}
	if len(r.RatingsMovie) > 0 {
		cfg.RatingsMovie = dedupeStrings(r.RatingsMovie)
	}
	if len(r.RatingsSeries) > 0 {
		cfg.RatingsSeries = dedupeStrings(r.RatingsSeries)
	}
	if len(r.RatingsAnime) > 0 {
		cfg.RatingsAnime = dedupeStrings(r.RatingsAnime)
	}
	if r.MetaLine != nil {
		cfg.MetaLine = *r.MetaLine
	}
	if r.MetaLineAgeRating != nil {
		cfg.MetaLineAgeRating = *r.MetaLineAgeRating
	}
	if r.MetaLineGenre != nil {
		cfg.MetaLineGenre = *r.MetaLineGenre
	}
	if r.MetaLineScale != nil && *r.MetaLineScale != 0 {
		cfg.MetaLineScale = clampInt(*r.MetaLineScale, 60, 200)
	}
	if r.MetaLineOffsetX != nil {
		cfg.MetaLineOffsetX = clampInt(*r.MetaLineOffsetX, -1200, 1200)
	}
	if r.MetaLineOffsetY != nil {
		cfg.MetaLineOffsetY = clampInt(*r.MetaLineOffsetY, -1200, 1200)
	}
	if r.AggregateAccentWidth != nil && *r.AggregateAccentWidth != 0 {
		cfg.AggregateAccentWidth = clampInt(*r.AggregateAccentWidth, 1, 8)
	}
	if r.RatingBadgeDensity != nil && *r.RatingBadgeDensity != 0 {
		cfg.RatingBadgeDensity = clampInt(*r.RatingBadgeDensity, 60, 140)
	}
	if r.RatingBadgeGap != nil && *r.RatingBadgeGap != 0 {
		cfg.RatingBadgeGap = clampInt(*r.RatingBadgeGap, 20, 300)
	}
	if r.RatingIconGap != nil && *r.RatingIconGap != 0 {
		cfg.RatingIconGap = clampInt(*r.RatingIconGap, 1, 300)
	}
	if r.RatingBadgeBorderGlow != nil {
		cfg.RatingBadgeBorderGlow = *r.RatingBadgeBorderGlow
	}
	if r.RatingBadgeBorderGlowStrength != nil && *r.RatingBadgeBorderGlowStrength != 0 {
		cfg.RatingBadgeBorderGlowStrength = clampInt(*r.RatingBadgeBorderGlowStrength, 1, 100)
	}
	if r.RatingBadgeBorderSourceTint != nil {
		cfg.RatingBadgeBorderSourceTint = *r.RatingBadgeBorderSourceTint
	}
	if r.RatingBadgeBorderColor != nil && isHexColor(*r.RatingBadgeBorderColor) {
		cfg.RatingBadgeBorderColor = strings.TrimSpace(*r.RatingBadgeBorderColor)
	}
	if r.RatingValueColor != nil && isHexColor(*r.RatingValueColor) {
		cfg.RatingValueColor = strings.TrimSpace(*r.RatingValueColor)
	}
	if r.RatingBadgeBorderOpacity != nil && *r.RatingBadgeBorderOpacity != 0 {
		cfg.RatingBadgeBorderOpacity = clampInt(*r.RatingBadgeBorderOpacity, 1, 100)
	}
	if r.RatingBadgeBackgroundOpacity != nil && *r.RatingBadgeBackgroundOpacity != 0 {
		cfg.RatingBadgeBackgroundOpacity = clampInt(*r.RatingBadgeBackgroundOpacity, 1, 100)
	}
	if r.RatingBadgeBorderWidth != nil && *r.RatingBadgeBorderWidth != 0 {
		cfg.RatingBadgeBorderWidth = clampInt(*r.RatingBadgeBorderWidth, -1, 6)
	}
	if r.IconPlateFilled != nil {
		cfg.IconPlateFilled = *r.IconPlateFilled
	}
	if r.IconOutlineColor != nil && isHexColor(*r.IconOutlineColor) {
		cfg.IconOutlineColor = strings.TrimSpace(*r.IconOutlineColor)
	}
	if r.IconOutlineWidth != nil && *r.IconOutlineWidth != 0 {
		cfg.IconOutlineWidth = clampInt(*r.IconOutlineWidth, 1, 6)
	}
	if r.NoBackgroundBadgeOutlineColor != nil && isHexColor(*r.NoBackgroundBadgeOutlineColor) {
		cfg.NoBackgroundBadgeOutlineColor = strings.TrimSpace(*r.NoBackgroundBadgeOutlineColor)
	}
	if r.NoBackgroundBadgeOutlineWidth != nil {
		cfg.NoBackgroundBadgeOutlineWidth = clampInt(*r.NoBackgroundBadgeOutlineWidth, 0, 6)
	}
	if r.NoBackgroundBadgeOutlineGlow != nil {
		cfg.NoBackgroundBadgeOutlineGlow = *r.NoBackgroundBadgeOutlineGlow
	}
	if r.AggregateBar != nil {
		cfg.AggregateBar = *r.AggregateBar
	}
	if r.AggregateBarPos != nil {
		switch strings.ToLower(strings.TrimSpace(*r.AggregateBarPos)) {
		case "top", "bottom":
			cfg.AggregateBarPos = strings.ToLower(strings.TrimSpace(*r.AggregateBarPos))
		}
	}
	if r.Trending != nil {
		cfg.Trending = *r.Trending
	}
	if r.TrendingRank != nil {
		cfg.TrendingRank = *r.TrendingRank
	}
	if r.TrendingRankScale != nil && *r.TrendingRankScale != 0 {
		cfg.TrendingRankScale = clampInt(*r.TrendingRankScale, 50, 200)
	}
	if r.TrendingRankPos != nil {
		switch v := strings.ToLower(strings.TrimSpace(*r.TrendingRankPos)); v {
		case "tl", "tr":
			cfg.TrendingRankPos = v
		}
	}
	if r.TrendingRankBackgroundOpacity != nil && *r.TrendingRankBackgroundOpacity != 0 {
		cfg.TrendingRankBackgroundOpacity = clampInt(*r.TrendingRankBackgroundOpacity, 1, 100)
	}
	cfg.TrendingRankBorderWidth = parseBorderWidth(r.TrendingRankBorderWidth)
	if r.TrendingRankBorderColor != nil && isHexColor(*r.TrendingRankBorderColor) {
		cfg.TrendingRankBorderColor = strings.TrimSpace(*r.TrendingRankBorderColor)
	}
	if r.TrendingRankBorderOpacity != nil && *r.TrendingRankBorderOpacity != 0 {
		cfg.TrendingRankBorderOpacity = clampInt(*r.TrendingRankBorderOpacity, 1, 100)
	}
	if r.TrendingStyle != nil {
		if v := normalizeTrendingStyle(*r.TrendingStyle); v != "" {
			cfg.TrendingStyle = v
		}
	}
	if r.BackdropAsPoster != nil {
		cfg.BackdropAsPoster = *r.BackdropAsPoster
	}
	if r.HideCinemetaRating != nil {
		cfg.HideCinemetaRating = *r.HideCinemetaRating
	}
	if r.WatchedProgress != nil {
		cfg.WatchedProgress = *r.WatchedProgress
	}
	if r.WatchedSource != nil {
		cfg.WatchedSource = normalizeWatchedSource(*r.WatchedSource)
	}
	if r.WatchedBarColor != nil && isHexColor(*r.WatchedBarColor) {
		cfg.WatchedBarColor = strings.TrimSpace(*r.WatchedBarColor)
	}
	if r.WatchedBarScale != nil && *r.WatchedBarScale != 0 {
		cfg.WatchedBarScale = clampInt(*r.WatchedBarScale, 25, 400)
	}
	if r.BackdropLogo != nil {
		cfg.BackdropLogo = *r.BackdropLogo
	}
	if r.LogoWidth != nil && *r.LogoWidth != 0 {
		cfg.LogoWidth = clampInt(*r.LogoWidth, 10, 100)
	}
	if r.LogoHeight != nil && *r.LogoHeight != 0 {
		cfg.LogoHeight = clampInt(*r.LogoHeight, 5, 60)
	}
	if r.LogoScrimSize != nil && *r.LogoScrimSize != 0 {
		cfg.LogoScrimSize = clampInt(*r.LogoScrimSize, 0, 200)
	}
	if r.LogoScrimOpacity != nil && *r.LogoScrimOpacity != 0 {
		cfg.LogoScrimOpacity = clampInt(*r.LogoScrimOpacity, 0, 100)
	}
	if r.LogoShadowOffsetX != nil {
		cfg.LogoShadowOffsetX = clampInt(*r.LogoShadowOffsetX, -200, 200)
	}
	if r.LogoShadowOffsetY != nil {
		cfg.LogoShadowOffsetY = clampInt(*r.LogoShadowOffsetY, -200, 200)
	}
	if r.LogoShadowStyle != nil {
		// "shadow" and the empty string are one value, so a profile naming the
		// default keeps the same cache key as one leaving it unset.
		switch v := strings.ToLower(strings.TrimSpace(*r.LogoShadowStyle)); v {
		case "extrude", "gel", "emboss":
			cfg.LogoShadowStyle = v
		case "shadow", "":
			cfg.LogoShadowStyle = ""
		}
	}
	if r.LogoShadowColor != nil && isHexColor(strings.TrimSpace(*r.LogoShadowColor)) {
		cfg.LogoShadowColor = strings.TrimSpace(*r.LogoShadowColor)
	}
	if r.LogoFrost != nil {
		cfg.LogoFrost = *r.LogoFrost
	}
	if r.LogoBottomMargin != nil && *r.LogoBottomMargin > 0 {
		cfg.LogoBottomMargin = clampInt(*r.LogoBottomMargin, 1, 40)
	}
	if r.BottomFadeHeight != nil && *r.BottomFadeHeight > 0 {
		cfg.BottomFadeHeight = clampInt(*r.BottomFadeHeight, 1, 100)
	}
	if r.BottomFadeOpacity != nil && *r.BottomFadeOpacity > 0 {
		cfg.BottomFadeOpacity = clampInt(*r.BottomFadeOpacity, 1, 100)
	}
	if r.BottomFadeColor != nil && isHexColor(strings.TrimSpace(*r.BottomFadeColor)) {
		cfg.BottomFadeColor = strings.TrimSpace(*r.BottomFadeColor)
	}
	if r.BottomBlurHeight != nil && *r.BottomBlurHeight > 0 {
		cfg.BottomBlurHeight = clampInt(*r.BottomBlurHeight, 1, 100)
	}
	if r.BottomBlurStrength != nil && *r.BottomBlurStrength > 0 {
		cfg.BottomBlurStrength = clampInt(*r.BottomBlurStrength, 1, 100)
	}
	if r.BottomBlurFeather != nil {
		if v := clampInt(*r.BottomBlurFeather, 0, 100); v != blurFeatherDefault {
			cfg.BottomBlurFeather = &v
		}
	}
	if r.TopBlurHeight != nil && *r.TopBlurHeight > 0 {
		cfg.TopBlurHeight = clampInt(*r.TopBlurHeight, 1, 100)
	}
	if r.TopBlurStrength != nil && *r.TopBlurStrength > 0 {
		cfg.TopBlurStrength = clampInt(*r.TopBlurStrength, 1, 100)
	}
	if r.TopBlurFeather != nil {
		if v := clampInt(*r.TopBlurFeather, 0, 100); v != blurFeatherDefault {
			cfg.TopBlurFeather = &v
		}
	}
	if r.LogoPos != nil && *r.LogoPos != 0 {
		cfg.LogoPos = clampInt(*r.LogoPos, 1, 100)
	}
	if r.LogoAnchor != nil {
		if v := strings.ToLower(strings.TrimSpace(*r.LogoAnchor)); v == "bottom" || v == "center" || v == "centre" {
			if v == "bottom" {
				cfg.LogoAnchor = "bottom"
			}
		}
	}
	if r.RatingRing != nil {
		cfg.RatingRing = *r.RatingRing
	}
	if r.RatingRingPos != nil {
		switch strings.ToLower(strings.TrimSpace(*r.RatingRingPos)) {
		case "tl", "tr", "bl", "br":
			cfg.RatingRingPos = strings.ToLower(strings.TrimSpace(*r.RatingRingPos))
		}
	}
	if r.RatingRingColor != nil && strings.TrimSpace(*r.RatingRingColor) != "" {
		cfg.RatingRingColor = strings.TrimSpace(*r.RatingRingColor)
	}
	parseGenre(&cfg, &r)
	parseQuality(&cfg, &r)
	parseTrending(&cfg, &r)
	parseRating(&cfg, &r)
	parseAggregate(&cfg, &r)
	parseAge(&cfg, &r)
	parseSurface(&cfg, &r)
	parseRing(&cfg, &r)
	parseRandom(&cfg, &r)
	cfg.Legacy = collectLegacy(data)
	return cfg
}

// sixPosAliases maps the spellings a v2 config uses for a placement onto the
// short token the renderer reads. v2 wrote the same six positions three ways —
// "top-left", "left-top" and "topLeft" — and an unrecognised token falls back
// to the default, which silently moves every badge in a migrated profile.
var sixPosAliases = map[string]string{
	"topleft": "tl", "lefttop": "tl",
	"topright": "tr", "righttop": "tr",
	"topcenter": "tc", "centertop": "tc", "topcentre": "tc",
	"bottomleft": "bl", "leftbottom": "bl",
	"bottomright": "br", "rightbottom": "br",
	"bottomcenter": "bc", "centerbottom": "bc", "bottomcentre": "bc",
}

// badgePos normalizes a corner placement for the badges that also accept
// "inherit" (meaning "wherever the renderer puts you by default"). It returns
// "" for anything it does not recognise, so the caller keeps the default rather
// than handing the renderer a token it will silently ignore.
func badgePos(v string) string {
	if strings.EqualFold(strings.TrimSpace(v), "inherit") {
		return "inherit"
	}
	return sixPos(v)
}

// scoreThreshold reads a score-bar threshold onto the 0-10 scale the renderer
// compares against. v2 writes these on a 0-100 scale, which fell outside the
// accepted range and left the threshold at its default.
func scoreThreshold(v *float64) (float64, bool) {
	if v == nil || *v <= 0 {
		return 0, false
	}
	f := *v
	if f > 10 && f <= 100 {
		f /= 10
	}
	if f <= 0 || f > 10 {
		return 0, false
	}
	return f, true
}

// RatingsCandidates is every source any kind of title might ask for. Provider
// selection happens before the anime lookup answers, so it cannot know which
// list will apply; fetching the union keeps an overridden source available for
// the moment the kind is known. Without overrides this is exactly Ratings.
// HasPerTypeRatings reports whether any per-kind override is set.
func HasPerTypeRatings(cfg Config) bool {
	return len(cfg.RatingsMovie) > 0 || len(cfg.RatingsSeries) > 0 || len(cfg.RatingsAnime) > 0
}

func RatingsCandidates(cfg Config) []string {
	if !HasPerTypeRatings(cfg) {
		return cfg.Ratings
	}
	seen := make(map[string]bool, len(cfg.Ratings))
	out := make([]string, 0, len(cfg.Ratings))
	for _, list := range [][]string{cfg.Ratings, cfg.RatingsMovie, cfg.RatingsSeries, cfg.RatingsAnime} {
		for _, r := range list {
			if r != "" && !seen[r] {
				seen[r] = true
				out = append(out, r)
			}
		}
	}
	return out
}

// RatingsCandidatesForType narrows the candidate sources to those a title of
// this content type could end up showing. Whether the title is an anime is not
// known until after the ratings are fetched, so the anime override stays in the
// set; the movie and series lists are mutually exclusive and the one that
// cannot apply is dropped.
//
// An unrecognised or empty content type narrows nothing, so a caller that does
// not know the type still gets every candidate rather than silently fewer.
func RatingsCandidatesForType(cfg Config, contentType string) []string {
	if !HasPerTypeRatings(cfg) {
		return cfg.Ratings
	}
	lists := [][]string{cfg.Ratings, cfg.RatingsAnime}
	switch strings.ToLower(strings.TrimSpace(contentType)) {
	case "series", "tv":
		lists = append(lists, cfg.RatingsSeries)
	case "movie":
		lists = append(lists, cfg.RatingsMovie)
	default:
		lists = append(lists, cfg.RatingsMovie, cfg.RatingsSeries)
	}

	seen := make(map[string]bool, len(cfg.Ratings))
	out := make([]string, 0, len(cfg.Ratings))
	for _, list := range lists {
		for _, r := range list {
			if r != "" && !seen[r] {
				seen[r] = true
				out = append(out, r)
			}
		}
	}
	return out
}

// RatingsFor returns the rating sources a title of this kind should show. An
// anime override wins over the series/movie one, because an anime is also a
// series and the more specific answer is the one asked for. An unset override
// falls through to Ratings, so configs that do not distinguish are unaffected.
func RatingsFor(cfg Config, contentType string, isAnime bool) []string {
	if isAnime {
		if list, set := ratingsOverride(cfg.RatingsAnime); set {
			return list
		}
	}
	switch strings.ToLower(strings.TrimSpace(contentType)) {
	case "series", "tv":
		if list, set := ratingsOverride(cfg.RatingsSeries); set {
			return list
		}
	case "movie":
		if list, set := ratingsOverride(cfg.RatingsMovie); set {
			return list
		}
	}
	return cfg.Ratings
}

// ratingsOverride reads a per-kind list, reporting whether one is configured at
// all. "none" is an explicit empty: a blank list means inherit, so it cannot
// also mean show nothing, and a kind that should show no ratings while another
// kind shows some has no other spelling. It is a value rather than an absence
// so it survives a round trip through the omitempty field.
func ratingsOverride(list []string) ([]string, bool) {
	if len(list) == 0 {
		return nil, false
	}
	out := make([]string, 0, len(list))
	for _, r := range list {
		if strings.EqualFold(strings.TrimSpace(r), RatingsNone) {
			continue
		}
		out = append(out, r)
	}
	return out, true
}

// HasPerTypeArtwork reports whether any per-kind artwork override is set.
func HasPerTypeArtwork(cfg Config) bool {
	return cfg.ArtworkSourceMovie != "" || cfg.ArtworkSourceSeries != "" || cfg.ArtworkSourceAnime != ""
}

// ArtworkSourceFor returns the provider that should supply the base artwork for
// a title of this kind, following the same precedence as RatingsFor: an anime
// override beats the series one, and an unset override falls through.
func ArtworkSourceFor(cfg Config, contentType string, isAnime bool) ArtworkSource {
	if isAnime && cfg.ArtworkSourceAnime != "" {
		return cfg.ArtworkSourceAnime
	}
	switch strings.ToLower(strings.TrimSpace(contentType)) {
	case "series", "tv":
		if cfg.ArtworkSourceSeries != "" {
			return cfg.ArtworkSourceSeries
		}
	case "movie":
		if cfg.ArtworkSourceMovie != "" {
			return cfg.ArtworkSourceMovie
		}
	}
	return cfg.ArtworkSource
}

// reportDroppedRegion records a configured language that named a region, since
// the region is discarded here and TMDB does tag artwork with one. At info
// because the count is the point: the configurator only offers bare two-letter
// codes, so a region can only arrive from a hand-written config or a v2
// profile, and a level production does not emit would answer nothing.
func reportDroppedRegion(field, raw, kept string) {
	trimmed := strings.ToLower(strings.TrimSpace(strings.ReplaceAll(raw, "_", "-")))
	if trimmed == kept || !strings.Contains(trimmed, "-") {
		return
	}
	slog.Info("Dropped the region from a configured language",
		"field", field, "requested", trimmed, "kept", kept)
}

// languageOverride bounds what a render URL may set the language to. The value
// joins the render cache key, and unbounded distinct input inflates it — the
// same reason the handler hashes an inline config and a cache-buster rather
// than keying on them raw. A two-letter code with an optional region, or the
// original-language token, caps the space at a few hundred values and matches
// what the configurator offers.
// OriginalLanguage asks for artwork in whichever language the title was made
// in. provider.OriginalLanguage carries the same token for the fetch side and
// a test pins the two together.
const OriginalLanguage = "original"

var languageOverride = regexp.MustCompile(`^[a-z]{2}(-[a-z]{2})?$`)

// ApplyLanguageOverride sets cfg.Language from a render URL parameter, reporting
// whether it did. It moves the language alone: a request asking for English says
// nothing about whether the caller wanted textless art.
//
// Rejection is silent here by design. The caller decides what a rejected value
// means, because this package knows nothing about HTTP.
func ApplyLanguageOverride(cfg *Config, raw string) bool {
	if cfg == nil {
		return false
	}
	v := strings.ToLower(strings.TrimSpace(strings.ReplaceAll(raw, "_", "-")))
	if v == "" {
		return false
	}
	if v != OriginalLanguage && !languageOverride.MatchString(v) {
		return false
	}
	cfg.Language = imageLanguage(v)
	reportDroppedRegion("langOverride", v, cfg.Language)
	return true
}

// configLanguage reduces a configured language to an image language, refusing
// anything that is not a language code or the original-language token.
func configLanguage(raw string) (string, bool) {
	if strings.TrimSpace(raw) == "" || len(raw) > 16 {
		return "", false
	}
	v := imageLanguage(raw)
	if v != OriginalLanguage && !languageOverride.MatchString(v) {
		return "", false
	}
	return v, true
}

// imageLanguage reduces a language tag to the base subtag that TMDB and Fanart
// tag images with. v2 profiles carry region-qualified tags such as fr-FR, which
// match no image language. "original" passes through unchanged.
func imageLanguage(v string) string {
	s := strings.ToLower(strings.TrimSpace(strings.ReplaceAll(v, "_", "-")))
	base, region, _ := strings.Cut(s, "-")
	if base == "us" {
		return "en"
	}
	// A region steers which country's artwork is preferred and joins the render
	// cache key, so only the two-letter shape is kept; anything else reduces to
	// the base and keeps the key space capped.
	if isTwoLetter(base) && isTwoLetter(region) {
		return base + "-" + region
	}
	return base
}

// isCountryCode reports whether v is two uppercase letters.
func isCountryCode(v string) bool { return v == strings.ToUpper(v) && isTwoLetter(strings.ToLower(v)) }

func isTwoLetter(v string) bool {
	if len(v) != 2 {
		return false
	}
	for i := 0; i < len(v); i++ {
		if v[i] < 'a' || v[i] > 'z' {
			return false
		}
	}
	return true
}

// qualityBadgesPos normalizes the quality-badge placement. v2 offers this one
// as a side rather than a corner — "auto", "left" or "right" — because the
// badges are always top-anchored, so a bare side resolves to the top corner on
// that side.
func qualityBadgesPos(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "left":
		return "tl"
	case "right":
		return "tr"
	case "auto":
		return ""
	}
	return sixPos(v)
}

// sixPos validates a six-position placement token, returning "" if invalid.
func sixPos(v string) string {
	v = strings.ToLower(strings.TrimSpace(v))
	switch v {
	case "tl", "tr", "bl", "br", "tc", "bc":
		return v
	}
	// Fold the separators v2 used so one table covers every spelling.
	folded := strings.NewReplacer("-", "", "_", "", " ", "").Replace(v)
	return sixPosAliases[folded]
}

// logoStyle reads the surface behind a service or studio logo: glass, plain, or "" for the tile.
func logoStyle(v string) (style string, ok bool) {
	switch v = strings.ToLower(strings.TrimSpace(v)); v {
	case "glass", "plain":
		return v, true
	case "tile":
		return "", true
	}
	return "", false
}

func parseQuality(cfg *Config, r *raw) {
	if r.QualityBadgesPos != nil {
		if p := qualityBadgesPos(*r.QualityBadgesPos); p != "" {
			cfg.QualityBadgesPos = p
		}
	}
	if r.QualityBadgeScale != nil && *r.QualityBadgeScale != 0 {
		cfg.QualityBadgeScale = clampInt(*r.QualityBadgeScale, 70, 400)
	}
	if r.QualityBadgeOffsetX != nil {
		cfg.QualityBadgeOffsetX = clampInt(*r.QualityBadgeOffsetX, -1200, 1200)
	}
	if r.QualityBadgeOffsetY != nil {
		cfg.QualityBadgeOffsetY = clampInt(*r.QualityBadgeOffsetY, -1200, 1200)
	}
	if r.QualityBadgesStyle != nil {
		switch v := strings.ToLower(strings.TrimSpace(*r.QualityBadgesStyle)); v {
		case "glass", "square", "plain", "media", "silver", "tile", "community-badge":
			cfg.QualityBadgesStyle = v
		}
	}
	// 0 means "no cap" here too; see RatingsMax.
	if r.QualityBadgesMax != nil && *r.QualityBadgesMax > 0 {
		m := clampInt(*r.QualityBadgesMax, 1, 20)
		cfg.QualityBadgesMax = &m
	}
	if r.QualityBadgesHidden != nil {
		cfg.QualityBadgesHidden = *r.QualityBadgesHidden
	}
	if r.QualityBadgesMode != nil {
		switch v := strings.ToLower(strings.TrimSpace(*r.QualityBadgesMode)); v {
		case "best":
			cfg.QualityBadgesMode = v
		case "", "all":
			cfg.QualityBadgesMode = ""
		}
	}
	if r.QualityBadgesTileAccentColor != nil && isHexColor(*r.QualityBadgesTileAccentColor) {
		cfg.QualityBadgesTileAccentColor = strings.TrimSpace(*r.QualityBadgesTileAccentColor)
	}
}

func parseTrending(cfg *Config, r *raw) {
	if r.TrendingPos != nil {
		if p := sixPos(*r.TrendingPos); p != "" {
			cfg.TrendingPos = p
		}
	}
	if r.TrendingTextColor != nil && isHexColor(*r.TrendingTextColor) {
		cfg.TrendingTextColor = strings.TrimSpace(*r.TrendingTextColor)
	}
	if r.TrendingTagStyle != nil {
		switch v := strings.ToLower(strings.TrimSpace(*r.TrendingTagStyle)); v {
		case "glass", "square", "plain", "pill":
			cfg.TrendingTagStyle = v
		}
	}
	if r.TrendingAccentColor != nil && isHexColor(*r.TrendingAccentColor) {
		cfg.TrendingAccentColor = strings.TrimSpace(*r.TrendingAccentColor)
	}
	if r.TrendingTileColor != nil && isHexColor(*r.TrendingTileColor) {
		cfg.TrendingTileColor = strings.TrimSpace(*r.TrendingTileColor)
	}
}

func parseRating(cfg *Config, r *raw) {
	if r.RatingBadgeScale != nil && *r.RatingBadgeScale != 0 {
		cfg.RatingBadgeScale = clampInt(*r.RatingBadgeScale, 70, 600)
	}
	if r.StackedLineHidden != nil {
		cfg.StackedLineHidden = *r.StackedLineHidden
	}
	if r.RatingAccentBarHidden != nil {
		cfg.RatingAccentBarHidden = *r.RatingAccentBarHidden
	}
	if r.RatingIconHidden != nil {
		cfg.RatingIconHidden = *r.RatingIconHidden
	}
	// A nil cap means "no cap", and the configurator sends 0 for that, so a
	// stored 0 has to keep every badge rather than drop them all.
	if r.RatingsMax != nil && *r.RatingsMax > 0 {
		m := clampInt(*r.RatingsMax, 1, 20)
		cfg.RatingsMax = &m
	}
	if r.RatingBadgeOffsetX != nil {
		cfg.RatingBadgeOffsetX = clampInt(*r.RatingBadgeOffsetX, -1200, 1200)
	}
	if r.RatingBadgeOffsetY != nil {
		cfg.RatingBadgeOffsetY = clampInt(*r.RatingBadgeOffsetY, -1200, 1200)
	}
	if r.RatingOffsetXPillGlass != nil {
		cfg.RatingOffsetXPillGlass = clampInt(*r.RatingOffsetXPillGlass, -1200, 1200)
	}
	if r.RatingOffsetYPillGlass != nil {
		cfg.RatingOffsetYPillGlass = clampInt(*r.RatingOffsetYPillGlass, -1200, 1200)
	}
	if r.RatingOffsetXSquare != nil {
		cfg.RatingOffsetXSquare = clampInt(*r.RatingOffsetXSquare, -1200, 1200)
	}
	if r.RatingOffsetYSquare != nil {
		cfg.RatingOffsetYSquare = clampInt(*r.RatingOffsetYSquare, -1200, 1200)
	}
	if r.PosterEdgeOffset != nil {
		cfg.PosterEdgeOffset = clampInt(*r.PosterEdgeOffset, 0, 80)
	}
	if r.ThumbnailSafeInset != nil {
		cfg.ThumbnailSafeInset = clampInt(*r.ThumbnailSafeInset, 0, 25)
	}
	if r.RatingsAnchored != nil {
		cfg.RatingsAnchored = *r.RatingsAnchored
	}
	if r.RatingsUniformWidth != nil {
		cfg.RatingsUniformWidth = *r.RatingsUniformWidth
	}
	if r.BottomRatingsRow != nil {
		cfg.BottomRatingsRow = *r.BottomRatingsRow
	}
	if r.RatingPresentation != nil {
		switch v := strings.ToLower(strings.TrimSpace(*r.RatingPresentation)); v {
		case "standard", "minimal", "average", "dual", "dual-minimal", "editorial", "scorebar", "none":
			cfg.RatingPresentation = v
		case "ring":
			// v2's "Compact Ring" shows one ring and no badge strip. v3 draws the
			// ring as its own overlay, so the preset is both settings together.
			cfg.RatingRing = true
			cfg.RatingPresentation = "none"
		}
	}
	if r.RatingMinVotes != nil {
		cfg.RatingMinVotes = *r.RatingMinVotes
	}
	if len(r.RatingMinVotesBySource) > 0 {
		m := make(map[string]int, len(r.RatingMinVotesBySource))
		for k, v := range r.RatingMinVotesBySource {
			if v < 0 {
				continue
			}
			m[strings.ToLower(strings.TrimSpace(k))] = v
		}
		cfg.RatingMinVotesBySource = m
	}
	if r.RatingVoteCounts != nil {
		cfg.RatingVoteCounts = *r.RatingVoteCounts
	}
	if r.HideNativeScale != nil {
		cfg.HideNativeScale = *r.HideNativeScale
	}
	if r.MALEpisodeOnly != nil {
		cfg.MALEpisodeOnly = *r.MALEpisodeOnly
	}
	if r.RatingValueMode != nil {
		// v2 wrote several spellings of the same mode, so fold separators away
		// before matching rather than listing every variant.
		v := strings.ToLower(strings.TrimSpace(*r.RatingValueMode))
		v = strings.NewReplacer("-", "", "_", "", " ", "").Replace(v)
		switch v {
		case "native", "normalized", "normalizedclean", "normalized100":
			cfg.RatingValueMode = v
		case "normalizedcleanten":
			cfg.RatingValueMode = "normalizedclean"
		case "normalizedhundred":
			cfg.RatingValueMode = "normalized100"
		}
	}
	if r.RatingBadgeFont != nil {
		cfg.RatingBadgeFont = normalizeBadgeFont(*r.RatingBadgeFont)
	}
	if r.IconShape != nil {
		switch v := strings.ToLower(strings.TrimSpace(*r.IconShape)); v {
		case "circle", "squircle", "rounded":
			cfg.IconShape = v
		case "original":
			cfg.IconShape = ""
		}
	}
	if r.SideRatingsPosition != nil {
		switch v := strings.ToLower(strings.TrimSpace(*r.SideRatingsPosition)); v {
		case "top", "middle", "bottom", "custom":
			cfg.SideRatingsPosition = v
		}
	}
	if r.SideRatingsOffset != nil {
		cfg.SideRatingsOffset = clampInt(*r.SideRatingsOffset, -400, 400)
	}
	if r.RatingsMaxPerSide != nil {
		cfg.RatingsMaxPerSide = clampInt(*r.RatingsMaxPerSide, 0, 20)
	}
	if len(r.RatingProviderOverrides) > 0 {
		var m map[string]string
		for k, v := range r.RatingProviderOverrides {
			if isHexColor(v) {
				if m == nil {
					m = make(map[string]string, len(r.RatingProviderOverrides))
				}
				m[strings.ToLower(strings.TrimSpace(k))] = strings.TrimSpace(v)
			}
		}
		cfg.RatingProviderOverrides = m
	}
	if len(r.RatingProviderIconScale) > 0 {
		var m map[string]int
		for k, v := range r.RatingProviderIconScale {
			if v <= 0 {
				continue
			}
			if m == nil {
				m = make(map[string]int, len(r.RatingProviderIconScale))
			}
			m[strings.ToLower(strings.TrimSpace(k))] = clampInt(v, 50, 150)
		}
		cfg.RatingProviderIconScale = m
	}
	if len(r.RatingProviderIconURL) > 0 {
		cfg.RatingProviderIconURL = parseIconURLs(r.RatingProviderIconURL)
	}
	if r.CustomRatingLabel != nil {
		cfg.CustomRatingLabel = parseCustomRatingLabel(*r.CustomRatingLabel)
	}
	if r.CustomIconKeepRTMarks != nil {
		cfg.CustomIconKeepRTMarks = *r.CustomIconKeepRTMarks
	}
	if len(r.RatingProviderWeights) > 0 {
		var m map[string]float64
		for k, v := range r.RatingProviderWeights {
			// NaN and infinities would poison every average that reads the
			// weight, so they're dropped rather than clamped to a guess.
			if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
				continue
			}
			if m == nil {
				m = make(map[string]float64, len(r.RatingProviderWeights))
			}
			m[strings.ToLower(strings.TrimSpace(k))] = math.Min(v, maxProviderWeight)
		}
		cfg.RatingProviderWeights = m
	}
}

// maxProviderWeight is a full share: one source carrying the whole score.
const maxProviderWeight = 100

func parseRing(cfg *Config, r *raw) {
	if r.RingScale != nil && *r.RingScale != 0 {
		cfg.RingScale = clampInt(*r.RingScale, 70, 250)
	}
	if r.RingOffsetX != nil {
		cfg.RingOffsetX = clampInt(*r.RingOffsetX, -1200, 1200)
	}
	if r.RingOffsetY != nil {
		cfg.RingOffsetY = clampInt(*r.RingOffsetY, -1200, 1200)
	}
	if r.AgeRatingOffsetX != nil {
		cfg.AgeRatingOffsetX = clampInt(*r.AgeRatingOffsetX, -1200, 1200)
	}
	if r.AgeRatingOffsetY != nil {
		cfg.AgeRatingOffsetY = clampInt(*r.AgeRatingOffsetY, -1200, 1200)
	}
	if r.AgeRatingScale != nil && *r.AgeRatingScale != 0 {
		cfg.AgeRatingScale = clampInt(*r.AgeRatingScale, 50, 300)
	}
	if r.ReleaseStatusOffsetX != nil {
		cfg.ReleaseStatusOffsetX = clampInt(*r.ReleaseStatusOffsetX, -1200, 1200)
	}
	if r.ReleaseStatusOffsetY != nil {
		cfg.ReleaseStatusOffsetY = clampInt(*r.ReleaseStatusOffsetY, -1200, 1200)
	}
	if r.ReleaseStatusScale != nil && *r.ReleaseStatusScale != 0 {
		cfg.ReleaseStatusScale = clampInt(*r.ReleaseStatusScale, 70, 400)
	}
	if r.ReleaseStatusHideDigital != nil {
		cfg.ReleaseStatusHideDigital = *r.ReleaseStatusHideDigital
	}
	if r.ReleaseStatusPreferDisc != nil {
		cfg.ReleaseStatusPreferDisc = *r.ReleaseStatusPreferDisc
	}
	if r.TopRatedOffsetX != nil {
		cfg.TopRatedOffsetX = clampInt(*r.TopRatedOffsetX, -1200, 1200)
	}
	if r.TopRatedOffsetY != nil {
		cfg.TopRatedOffsetY = clampInt(*r.TopRatedOffsetY, -1200, 1200)
	}
	if r.TopRatedScale != nil && *r.TopRatedScale != 0 {
		cfg.TopRatedScale = clampInt(*r.TopRatedScale, 70, 400)
	}
	if r.AwardsOffsetX != nil {
		cfg.AwardsOffsetX = clampInt(*r.AwardsOffsetX, -1200, 1200)
	}
	if r.AwardsOffsetY != nil {
		cfg.AwardsOffsetY = clampInt(*r.AwardsOffsetY, -1200, 1200)
	}
	if r.AwardsScale != nil && *r.AwardsScale != 0 {
		cfg.AwardsScale = clampInt(*r.AwardsScale, 70, 400)
	}
	cfg.AwardsBorderWidth = parseBorderWidth(r.AwardsBorderWidth)
	if r.StingerOffsetX != nil {
		cfg.StingerOffsetX = clampInt(*r.StingerOffsetX, -1200, 1200)
	}
	if r.StingerOffsetY != nil {
		cfg.StingerOffsetY = clampInt(*r.StingerOffsetY, -1200, 1200)
	}
	if r.StingerScale != nil && *r.StingerScale != 0 {
		cfg.StingerScale = clampInt(*r.StingerScale, 70, 400)
	}
	if r.TrendingOffsetX != nil {
		cfg.TrendingOffsetX = clampInt(*r.TrendingOffsetX, -1200, 1200)
	}
	if r.TrendingOffsetY != nil {
		cfg.TrendingOffsetY = clampInt(*r.TrendingOffsetY, -1200, 1200)
	}
	if r.TrendingScale != nil && *r.TrendingScale != 0 {
		cfg.TrendingScale = clampInt(*r.TrendingScale, 70, 400)
	}
	if r.RingCenterOpacity != nil && *r.RingCenterOpacity != 0 {
		// -1 is an invisible centre. 0 already means unset, so the state needs a
		// value of its own; the badge border spells the same thing the same way.
		cfg.RingCenterOpacity = clampInt(*r.RingCenterOpacity, -1, 100)
	}
	if r.RingValueSource != nil && strings.TrimSpace(*r.RingValueSource) != "" {
		cfg.RingValueSource = strings.ToLower(strings.TrimSpace(*r.RingValueSource))
	}
	if r.RingProgressSource != nil && strings.TrimSpace(*r.RingProgressSource) != "" {
		cfg.RingProgressSource = strings.ToLower(strings.TrimSpace(*r.RingProgressSource))
	}
	if r.RingGlow != nil {
		glow := *r.RingGlow
		cfg.RingGlow = &glow
	}
	if r.RingShape != nil {
		if v := strings.ToLower(strings.TrimSpace(*r.RingShape)); RingShapes[v] {
			cfg.RingShape = v
		}
	}
	if r.RingPerSource != nil {
		cfg.RingPerSource = *r.RingPerSource
	}
	if r.RingLogoPosition != nil {
		if v := strings.ToLower(strings.TrimSpace(*r.RingLogoPosition)); v == "above" || v == "below" {
			cfg.RingLogoPosition = v
		}
	}
	if v := normalizeSourceOrder(r.RingCriticsPriority); len(v) > 0 {
		cfg.RingCriticsPriority = v
	}
	if v := normalizeSourceOrder(r.RingAudiencePriority); len(v) > 0 {
		cfg.RingAudiencePriority = v
	}
}

// normalizeSourceOrder cleans a provider-priority list: lowercased, trimmed,
// blanks dropped, first mention of a source wins.
func normalizeSourceOrder(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	lowered := make([]string, 0, len(in))
	for _, s := range in {
		lowered = append(lowered, strings.ToLower(s))
	}
	return dedupeStrings(lowered)
}

func parseSurface(cfg *Config, r *raw) {
	if r.LogoBackground != nil {
		switch v := strings.ToLower(strings.TrimSpace(*r.LogoBackground)); v {
		case "transparent", "dark":
			cfg.LogoBackground = v
		}
	}
	if r.EpisodeArtworkMode != nil {
		switch v := strings.ToLower(strings.TrimSpace(*r.EpisodeArtworkMode)); v {
		case "still", "series", "streaming":
			cfg.EpisodeArtworkMode = v
		}
	}
}

func parseAge(cfg *Config, r *raw) {
	if r.AgeRatingBadgeStyle != nil {
		switch v := strings.ToLower(strings.TrimSpace(*r.AgeRatingBadgeStyle)); v {
		case "glass", "square", "plain", "tile", "media", "silver":
			cfg.AgeRatingBadgeStyle = v
		}
	}
	if r.AgeRatingTileColor != nil && isHexColor(*r.AgeRatingTileColor) {
		cfg.AgeRatingTileColor = strings.TrimSpace(*r.AgeRatingTileColor)
	}
	if r.AgeRatingBackgroundOpacity != nil && *r.AgeRatingBackgroundOpacity != 0 {
		cfg.AgeRatingBackgroundOpacity = clampInt(*r.AgeRatingBackgroundOpacity, 1, 100)
	}
	if r.AgeRatingBorderWidth != nil {
		// Same three states and the same ceiling as the genre badge, whose
		// control this one is a copy of.
		switch w := *r.AgeRatingBorderWidth; {
		case w < 0:
			cfg.AgeRatingBorderWidth = -1 // sentinel: border off
		case w > 0:
			if w > 8 {
				w = 8
			}
			cfg.AgeRatingBorderWidth = w
		}
	}
	if r.AgeRatingBorderColor != nil && isHexColor(*r.AgeRatingBorderColor) {
		cfg.AgeRatingBorderColor = strings.TrimSpace(*r.AgeRatingBorderColor)
	}
	if r.AgeRatingBorderOpacity != nil && *r.AgeRatingBorderOpacity != 0 {
		cfg.AgeRatingBorderOpacity = clampInt(*r.AgeRatingBorderOpacity, 1, 100)
	}
	if r.AgeRatingLabelColor != nil && isHexColor(*r.AgeRatingLabelColor) {
		cfg.AgeRatingLabelColor = strings.TrimSpace(*r.AgeRatingLabelColor)
	}
	if r.TopRatedBadgeStyle != nil {
		switch v := strings.ToLower(strings.TrimSpace(*r.TopRatedBadgeStyle)); v {
		case "glass", "square", "plain", "tile", "silver":
			cfg.TopRatedBadgeStyle = v
		}
	}
	if r.TopRatedTileColor != nil && isHexColor(*r.TopRatedTileColor) {
		cfg.TopRatedTileColor = strings.TrimSpace(*r.TopRatedTileColor)
	}
	if r.ReleaseStatusBadgeStyle != nil {
		switch v := strings.ToLower(strings.TrimSpace(*r.ReleaseStatusBadgeStyle)); v {
		case "glass", "square", "plain", "tile", "silver", "pill":
			cfg.ReleaseStatusBadgeStyle = v
		}
	}
	if r.ReleaseStatusLabelColor != nil && isHexColor(*r.ReleaseStatusLabelColor) {
		cfg.ReleaseStatusLabelColor = strings.TrimSpace(*r.ReleaseStatusLabelColor)
	}
	if r.ReleaseStatusBackgroundOpacity != nil && *r.ReleaseStatusBackgroundOpacity != 0 {
		cfg.ReleaseStatusBackgroundOpacity = clampInt(*r.ReleaseStatusBackgroundOpacity, 1, 100)
	}
	if r.ReleaseStatusCase != nil {
		switch v := strings.ToLower(strings.TrimSpace(*r.ReleaseStatusCase)); v {
		case "upper", "normal", "title":
			cfg.ReleaseStatusCase = v
		}
	}
	if r.ReleaseStatusFont != nil {
		cfg.ReleaseStatusFont = normalizeBadgeFont(*r.ReleaseStatusFont)
	}
	if r.ReleaseStatusDateFormat != nil {
		switch v := strings.ToLower(strings.TrimSpace(*r.ReleaseStatusDateFormat)); v {
		case "day-month", "month-day":
			cfg.ReleaseStatusDateFormat = v
		}
	}
	cfg.ReleaseStatusBorderWidth = parseBorderWidth(r.ReleaseStatusBorderWidth)
	if r.ReleaseStatusBorderColor != nil && isHexColor(*r.ReleaseStatusBorderColor) {
		cfg.ReleaseStatusBorderColor = strings.TrimSpace(*r.ReleaseStatusBorderColor)
	}
	if r.ReleaseStatusBorderOpacity != nil && *r.ReleaseStatusBorderOpacity != 0 {
		cfg.ReleaseStatusBorderOpacity = clampInt(*r.ReleaseStatusBorderOpacity, 1, 100)
	}
	if r.ReleaseStatusTileColor != nil && isHexColor(*r.ReleaseStatusTileColor) {
		cfg.ReleaseStatusTileColor = strings.TrimSpace(*r.ReleaseStatusTileColor)
	}
}

func parseAggregate(cfg *Config, r *raw) {
	if r.AggregateAccentMode != nil {
		switch v := strings.ToLower(strings.TrimSpace(*r.AggregateAccentMode)); v {
		// "dynamic" colours the bar by score, which is what the score bands
		// already do, so it is accepted and falls through to them.
		case "custom", "genre", "source", "dynamic":
			cfg.AggregateAccentMode = v
		}
	}
	if r.AggregateAccentColor != nil && isHexColor(*r.AggregateAccentColor) {
		cfg.AggregateAccentColor = strings.TrimSpace(*r.AggregateAccentColor)
	}
	if r.AggregateValueColor != nil && isHexColor(*r.AggregateValueColor) {
		cfg.AggregateValueColor = strings.TrimSpace(*r.AggregateValueColor)
	}
	if r.AggregateBarOffset != nil {
		cfg.AggregateBarOffset = clampInt(*r.AggregateBarOffset, -1200, 1200)
	}
	if r.AggregateBarScale != nil && *r.AggregateBarScale != 0 {
		cfg.AggregateBarScale = clampInt(*r.AggregateBarScale, 25, 400)
	}
	if r.AggregatePillPos != nil {
		if p := sixPos(*r.AggregatePillPos); p != "" {
			cfg.AggregatePillPos = p
		}
	}
	if r.AggregateAccentShape != nil {
		switch v := strings.ToLower(strings.TrimSpace(*r.AggregateAccentShape)); v {
		case "outline", "strip":
			cfg.AggregateAccentShape = v
		}
	}
	if r.AggregateCriticsAccentColor != nil && isHexColor(*r.AggregateCriticsAccentColor) {
		cfg.AggregateCriticsAccentColor = strings.TrimSpace(*r.AggregateCriticsAccentColor)
	}
	if r.AggregateAudienceAccentColor != nil && isHexColor(*r.AggregateAudienceAccentColor) {
		cfg.AggregateAudienceAccentColor = strings.TrimSpace(*r.AggregateAudienceAccentColor)
	}
	if r.AggregateCriticsValueColor != nil && isHexColor(*r.AggregateCriticsValueColor) {
		cfg.AggregateCriticsValueColor = strings.TrimSpace(*r.AggregateCriticsValueColor)
	}
	if r.AggregateAudienceValueColor != nil && isHexColor(*r.AggregateAudienceValueColor) {
		cfg.AggregateAudienceValueColor = strings.TrimSpace(*r.AggregateAudienceValueColor)
	}
	if r.AggregateDynamicStops != nil {
		if stops := strings.TrimSpace(*r.AggregateDynamicStops); ParseDynamicStops(stops) != nil {
			cfg.AggregateDynamicStops = stops
		}
	}
	if r.AggregateFillByScore != nil {
		cfg.AggregateFillByScore = *r.AggregateFillByScore
	}
	if r.AggregatePillBodyTint != nil {
		cfg.AggregatePillBodyTint = clampInt(*r.AggregatePillBodyTint, 0, 100)
	}
	if r.AggregatePillIcon != nil {
		cfg.AggregatePillIcon = strings.ToLower(strings.TrimSpace(*r.AggregatePillIcon))
	}
	if r.AggregateDualIcons != nil {
		cfg.AggregateDualIcons = *r.AggregateDualIcons
	}
	if r.AggregateAccentBarVisible != nil {
		visible := *r.AggregateAccentBarVisible
		cfg.AggregateAccentBarVisible = &visible
	}
	if r.AggregateAccentBarOffset != nil {
		cfg.AggregateAccentBarOffset = clampInt(*r.AggregateAccentBarOffset, -40, 40)
	}
	if r.AggregateRatingSource != nil {
		switch v := strings.ToLower(strings.TrimSpace(*r.AggregateRatingSource)); v {
		case "overall", "critics", "audience":
			cfg.AggregateRatingSource = v
		}
	}
	if r.ScorebarStyle != nil {
		switch v := strings.ToLower(strings.TrimSpace(*r.ScorebarStyle)); v {
		case "progress", "solid", "gradient", "dynamic":
			cfg.ScorebarStyle = v
		}
	}
	if r.ScorebarLowColor != nil && isHexColor(*r.ScorebarLowColor) {
		cfg.ScorebarLowColor = strings.TrimSpace(*r.ScorebarLowColor)
	}
	if r.ScorebarMidColor != nil && isHexColor(*r.ScorebarMidColor) {
		cfg.ScorebarMidColor = strings.TrimSpace(*r.ScorebarMidColor)
	}
	if r.ScorebarHighColor != nil && isHexColor(*r.ScorebarHighColor) {
		cfg.ScorebarHighColor = strings.TrimSpace(*r.ScorebarHighColor)
	}
	if v, ok := scoreThreshold(r.ScorebarLowThreshold); ok {
		cfg.ScorebarLowThreshold = v
	}
	if v, ok := scoreThreshold(r.ScorebarHighThreshold); ok {
		cfg.ScorebarHighThreshold = v
	}
}

// parseRandom reads the random-poster filters, validating enums and clamping
// numeric floors.
func parseRandom(cfg *Config, r *raw) {
	if r.RandomPosterText != nil {
		switch v := strings.ToLower(strings.TrimSpace(*r.RandomPosterText)); v {
		case "any", "text", "textless":
			cfg.RandomPosterText = v
		}
	}
	if r.RandomPosterLanguage != nil {
		switch v := strings.ToLower(strings.TrimSpace(*r.RandomPosterLanguage)); v {
		case "any", "requested":
			cfg.RandomPosterLanguage = v
		case "fallback":
			// v2's "fallback" prefers the requested language but takes any when
			// nothing matches, which is what "requested" already does here.
			cfg.RandomPosterLanguage = "requested"
		}
	}
	if r.RandomPosterMinVoteCount != nil {
		cfg.RandomPosterMinVoteCount = clampInt(*r.RandomPosterMinVoteCount, 0, 100000)
	}
	if r.RandomPosterMinVoteAverage != nil && *r.RandomPosterMinVoteAverage >= 0 && *r.RandomPosterMinVoteAverage <= 10 {
		cfg.RandomPosterMinVoteAverage = *r.RandomPosterMinVoteAverage
	}
	if r.RandomPosterMinWidth != nil {
		cfg.RandomPosterMinWidth = clampInt(*r.RandomPosterMinWidth, 0, 10000)
	}
	if r.RandomPosterMinHeight != nil {
		cfg.RandomPosterMinHeight = clampInt(*r.RandomPosterMinHeight, 0, 10000)
	}
	if r.RandomPosterFallback != nil {
		switch v := strings.ToLower(strings.TrimSpace(*r.RandomPosterFallback)); v {
		case "best", "original":
			cfg.RandomPosterFallback = v
		}
	}
}

// clampInt bounds v to [lo, hi].
func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// parseGenre reads the genre-badge styling controls, validating enums and
// clamping numeric ranges so a hostile or stale value can't distort a render.
func parseGenre(cfg *Config, r *raw) {
	if len(r.GenreFamilyColors) > 0 {
		var m map[string]string
		for k, v := range r.GenreFamilyColors {
			if isHexColor(v) {
				if m == nil {
					m = make(map[string]string, len(r.GenreFamilyColors))
				}
				m[strings.ToLower(strings.TrimSpace(k))] = strings.TrimSpace(v)
			}
		}
		cfg.GenreFamilyColors = m
	}
	if r.GenreBadgeAnimeGrouping != nil {
		// The aliases are v2's own: it folded several spellings onto these three.
		switch v := strings.ToLower(strings.TrimSpace(*r.GenreBadgeAnimeGrouping)); v {
		case "grouped", "group", "merge", "animationonly":
			cfg.GenreBadgeAnimeGrouping = "animation"
		case "replace", "secondarygenre", "replacesecondary":
			cfg.GenreBadgeAnimeGrouping = "secondary"
		case "split", "animation", "secondary":
			cfg.GenreBadgeAnimeGrouping = v
		}
	}
	if r.GenreBadgeMode != nil {
		switch v := strings.ToLower(strings.TrimSpace(*r.GenreBadgeMode)); v {
		case "off", "text", "icon", "both":
			cfg.GenreBadgeMode = v
		}
	}
	if r.GenreBadgeStyle != nil {
		switch v := strings.ToLower(strings.TrimSpace(*r.GenreBadgeStyle)); v {
		case "glass", "square", "plain", "clean", "tile", "pill":
			cfg.GenreBadgeStyle = v
		}
	}
	if r.GenreBadgeFont != nil {
		cfg.GenreBadgeFont = normalizeBadgeFont(*r.GenreBadgeFont)
	}
	if r.GenreBadgeScale != nil && *r.GenreBadgeScale != 0 {
		cfg.GenreBadgeScale = clampInt(*r.GenreBadgeScale, 70, 300)
	}
	if r.GenreBadgeOffsetX != nil {
		cfg.GenreBadgeOffsetX = clampInt(*r.GenreBadgeOffsetX, -1200, 1200)
	}
	if r.GenreBadgeOffsetY != nil {
		cfg.GenreBadgeOffsetY = clampInt(*r.GenreBadgeOffsetY, -1200, 1200)
	}
	if r.GenreBadgeBorderWidth != nil {
		switch w := *r.GenreBadgeBorderWidth; {
		case w < 0:
			cfg.GenreBadgeBorderWidth = -1 // sentinel: border off
		case w > 0:
			if w > 8 {
				w = 8
			}
			cfg.GenreBadgeBorderWidth = w
		}
	}
	if r.GenreBadgeBackgroundOpacity != nil && *r.GenreBadgeBackgroundOpacity != 0 {
		cfg.GenreBadgeBackgroundOpacity = clampInt(*r.GenreBadgeBackgroundOpacity, 1, 100)
	}
	if r.GenreBadgeTileAccentColor != nil && isHexColor(*r.GenreBadgeTileAccentColor) {
		cfg.GenreBadgeTileAccentColor = strings.TrimSpace(*r.GenreBadgeTileAccentColor)
	}
	if r.GenreBadgeLabelColor != nil && isHexColor(*r.GenreBadgeLabelColor) {
		cfg.GenreBadgeLabelColor = strings.TrimSpace(*r.GenreBadgeLabelColor)
	}
	if r.GenreBadgeBorderColor != nil && isHexColor(*r.GenreBadgeBorderColor) {
		cfg.GenreBadgeBorderColor = strings.TrimSpace(*r.GenreBadgeBorderColor)
	}
	if r.GenreBadgeBorderOpacity != nil && *r.GenreBadgeBorderOpacity != 0 {
		cfg.GenreBadgeBorderOpacity = clampInt(*r.GenreBadgeBorderOpacity, 1, 100)
	}
	if r.GenreBadgeBorderSourceTint != nil {
		cfg.GenreBadgeBorderSourceTint = *r.GenreBadgeBorderSourceTint
	}
	if r.GenreBadgeAccent != nil {
		switch v := strings.ToLower(strings.TrimSpace(*r.GenreBadgeAccent)); v {
		// "side" and "bar" are what a v2 config calls the left stripe.
		case "left", "side", "bar":
			cfg.GenreBadgeAccent = "left"
		case "top", "cap":
			cfg.GenreBadgeAccent = "top"
		case "none", "off":
			cfg.GenreBadgeAccent = "none"
		}
	}
	if r.GenreBadgeLabel != nil {
		switch v := strings.ToLower(strings.TrimSpace(*r.GenreBadgeLabel)); v {
		case "primary", "first", "single":
			cfg.GenreBadgeLabel = "primary"
		case "list", "all":
			cfg.GenreBadgeLabel = "list"
		case "family", "group":
			cfg.GenreBadgeLabel = "family"
		}
	}
	if r.GenreBadgeCase != nil {
		switch v := strings.ToLower(strings.TrimSpace(*r.GenreBadgeCase)); v {
		case "upper", "caps", "uppercase":
			cfg.GenreBadgeCase = "upper"
		case "normal", "source", "as-written":
			cfg.GenreBadgeCase = "normal"
		}
	}
	if r.GenreBadgeMaxGenres != nil && *r.GenreBadgeMaxGenres != 0 {
		cfg.GenreBadgeMaxGenres = clampInt(*r.GenreBadgeMaxGenres, 1, 3)
	}
	if r.GenreBadgeShortNames != nil {
		cfg.GenreBadgeShortNames = *r.GenreBadgeShortNames
	}
}

// isHexColor reports whether s is a "#RGB" or "#RRGGBB" color string.
// DynamicStop is one point on the score-to-colour ramp the dynamic aggregate
// accent mode follows.
type DynamicStop struct {
	Score float64 // 0-100
	Color string  // "#RRGGBB"
}

// ParseDynamicStops reads a v2 stop list such as
// "0:#7f1d1d,40:#dc2626,75:#84cc16" into stops ordered by score. It returns nil
// when nothing usable is present, so a malformed value falls back to the
// built-in bands rather than rendering an arbitrary colour.
func ParseDynamicStops(raw string) []DynamicStop {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	var stops []DynamicStop
	for _, part := range strings.Split(raw, ",") {
		scoreText, colorText, ok := strings.Cut(strings.TrimSpace(part), ":")
		if !ok {
			continue
		}
		score, err := strconv.ParseFloat(strings.TrimSpace(scoreText), 64)
		if err != nil || score < 0 || score > 100 {
			continue
		}
		colorText = strings.TrimSpace(colorText)
		if !isHexColor(colorText) {
			continue
		}
		stops = append(stops, DynamicStop{Score: score, Color: colorText})
	}
	if len(stops) == 0 {
		return nil
	}
	sort.Slice(stops, func(i, j int) bool { return stops[i].Score < stops[j].Score })
	return stops
}

func isHexColor(s string) bool {
	s = strings.TrimSpace(s)
	if len(s) != 4 && len(s) != 7 {
		return false
	}
	if s[0] != '#' {
		return false
	}
	for _, c := range s[1:] {
		isDigit := c >= '0' && c <= '9'
		isLowerHex := c >= 'a' && c <= 'f'
		isUpperHex := c >= 'A' && c <= 'F'
		if !isDigit && !isLowerHex && !isUpperHex {
			return false
		}
	}
	return true
}

// renderVersion invalidates every cached render when the compositor's output
// changes for a config that itself did not change. Without it a fix to how an
// existing setting is drawn keeps serving the old image until the cache TTL
// expires, which reads as the fix not having shipped.
//
// Bump this whenever a change alters rendered pixels for an unchanged config.
// It costs a full re-render, so it is not for changes that only affect configs
// whose own key already moved.
//
// A bump wipes the entire render cache, every title, every config, at once, so
// an instance under real traffic goes from warm to cold in one deploy. Bump it
// only when pixel output actually changed.
const renderVersion = "r23"

// normalizeBadgeFont maps a badge font choice to its stored form: one of
// sans, serif, mono or display, or "" for the built-in face. Anything else,
// including "default", is the built-in face.
// parseBorderWidth reads a border width: <0 is off (-1), 0 or nil the style's
// hairline, anything else px capped at 8.
func parseBorderWidth(v *float64) float64 {
	switch {
	case v == nil || *v == 0:
		return 0
	case *v < 0:
		return -1
	case *v > 8:
		return 8
	}
	return *v
}

func normalizeBadgeFont(v string) string {
	switch v = strings.ToLower(strings.TrimSpace(v)); v {
	case "sans", "serif", "mono", "display":
		return v
	}
	return ""
}

var trendingRankDay atomic.Pointer[func() string]

// SetTrendingRankDay tells CacheKey which day's trending list ranks come from.
func SetTrendingRankDay(f func() string) { trendingRankDay.Store(&f) }

// CacheKey returns a deterministic hex string for the config, suitable for use
// as part of a render cache key. The key is stable: same logical config always
// produces the same key regardless of field insertion order.
func CacheKey(cfg Config) string {
	// Canonical serialization: sort ratings and badges, then marshal.
	type canonical struct {
		Size                          MediaSize      `json:"size"`
		ArtworkSource                 ArtworkSource  `json:"artworkSource"`
		ArtworkSourceMovie            ArtworkSource  `json:"artworkSourceMovie"`
		ArtworkSourceSeries           ArtworkSource  `json:"artworkSourceSeries"`
		ArtworkSourceAnime            ArtworkSource  `json:"artworkSourceAnime"`
		Language                      string         `json:"language"`
		FallbackLanguage              string         `json:"fallbackLanguage"`
		LogoCountryOnly               bool           `json:"logoCountryOnly,omitempty"`
		TextPreference                TextPreference `json:"textPreference"`
		Ratings                       []string       `json:"ratings"`
		RatingsLayout                 RatingsLayout  `json:"ratingsLayout"`
		BadgeStyle                    BadgeStyle     `json:"badgeStyle"`
		BadgeTheme                    BadgeTheme     `json:"badgeTheme"`
		Badges                        []string       `json:"badges"`
		AgeRating                     bool           `json:"ageRating"`
		GenrePlaceholder              bool           `json:"genrePlaceholder"`
		AgeRatingPlaceholder          bool           `json:"ageRatingPlaceholder"`
		RatingRingPlaceholder         bool           `json:"ratingRingPlaceholder"`
		RatingRingPlaceholderColor    string         `json:"ratingRingPlaceholderColor"`
		PlaceholderStyle              string         `json:"placeholderStyle"`
		RatingUnavailableMark         bool           `json:"ratingUnavailableMark"`
		BadgeShadow                   bool           `json:"badgeShadow"`
		BadgeFrost                    int            `json:"badgeFrost,omitempty"`
		AgeRatingPos                  string         `json:"ageRatingPos"`
		AgeRatingOffsetX              int            `json:"ageRatingOffsetX,omitempty"`
		AgeRatingOffsetY              int            `json:"ageRatingOffsetY,omitempty"`
		AgeRatingScale                int            `json:"ageRatingScale,omitempty"`
		ReleaseStatusOffsetX          int            `json:"releaseStatusOffsetX,omitempty"`
		ReleaseStatusOffsetY          int            `json:"releaseStatusOffsetY,omitempty"`
		ReleaseStatusScale            int            `json:"releaseStatusScale,omitempty"`
		ReleaseStatusHideDigital      bool           `json:"releaseStatusHideDigital,omitempty"`
		ReleaseStatusPreferDisc       bool           `json:"releaseStatusPreferDisc,omitempty"`
		TopRatedOffsetX               int            `json:"topRatedOffsetX,omitempty"`
		TopRatedOffsetY               int            `json:"topRatedOffsetY,omitempty"`
		TopRatedScale                 int            `json:"topRatedScale,omitempty"`
		AwardsOffsetX                 int            `json:"awardsOffsetX,omitempty"`
		AwardsOffsetY                 int            `json:"awardsOffsetY,omitempty"`
		AwardsScale                   int            `json:"awardsScale,omitempty"`
		AwardsBorderWidth             float64        `json:"awardsBorderWidth,omitempty"`
		StingerOffsetX                int            `json:"stingerOffsetX,omitempty"`
		StingerOffsetY                int            `json:"stingerOffsetY,omitempty"`
		StingerScale                  int            `json:"stingerScale,omitempty"`
		ReleaseStatus                 bool           `json:"releaseStatus"`
		TopRated                      bool           `json:"topRated,omitempty"`
		TopRatedPos                   string         `json:"topRatedPos,omitempty"`
		Awards                        bool           `json:"awards,omitempty"`
		AwardsPos                     string         `json:"awardsPos,omitempty"`
		Stinger                       bool           `json:"stinger,omitempty"`
		StingerPos                    string         `json:"stingerPos,omitempty"`
		ReleaseStatusPos              string         `json:"releaseStatusPos"`
		Genre                         bool           `json:"genre"`
		GenrePos                      string         `json:"genrePos"`
		Providers                     bool           `json:"providers"`
		ProvidersCountry              string         `json:"providersCountry"`
		ProvidersPos                  string         `json:"providersPos"`
		ProvidersLayout               string         `json:"providersLayout,omitempty"`
		ProvidersAllow                []string       `json:"providersAllow,omitempty"`
		ProvidersMax                  int            `json:"providersMax,omitempty"`
		ProvidersLogos                string         `json:"providersLogos,omitempty"`
		ProvidersStyle                string         `json:"providersStyle,omitempty"`
		Studio                        bool           `json:"studio,omitempty"`
		StudioPos                     string         `json:"studioPos,omitempty"`
		StudioMax                     int            `json:"studioMax,omitempty"`
		StudioStyle                   string         `json:"studioStyle,omitempty"`
		StudioScale                   int            `json:"studioScale,omitempty"`
		StudioOffsetX                 int            `json:"studioOffsetX,omitempty"`
		StudioOffsetY                 int            `json:"studioOffsetY,omitempty"`
		ProvidersSubscriptionOnly     bool           `json:"providersSubscriptionOnly,omitempty"`
		ProviderBadgeScale            int            `json:"providerBadgeScale"`
		ProviderBadgeOffsetX          int            `json:"providerBadgeOffsetX"`
		ProviderBadgeOffsetY          int            `json:"providerBadgeOffsetY"`
		NetworkTileColor              string         `json:"networkTileColor"`
		RatingsMovie                  []string       `json:"ratingsMovie"`
		RatingsSeries                 []string       `json:"ratingsSeries"`
		RatingsAnime                  []string       `json:"ratingsAnime"`
		MetaLine                      bool           `json:"metaLine"`
		MetaLineAgeRating             bool           `json:"metaLineAgeRating"`
		MetaLineGenreOff              bool           `json:"metaLineGenreOff,omitempty"`
		MetaLineScale                 int            `json:"metaLineScale"`
		MetaLineOffsetX               int            `json:"metaLineOffsetX,omitempty"`
		MetaLineOffsetY               int            `json:"metaLineOffsetY,omitempty"`
		AggregateAccentWidth          int            `json:"aggregateAccentWidth"`
		RatingBadgeDensity            int            `json:"ratingBadgeDensity"`
		RatingBadgeGap                int            `json:"ratingBadgeGap,omitempty"`
		RatingIconGap                 int            `json:"ratingIconGap,omitempty"`
		RatingBadgeBorderColor        string         `json:"ratingBadgeBorderColor"`
		RatingValueColor              string         `json:"ratingValueColor,omitempty"`
		RatingBadgeBorderOpacity      int            `json:"ratingBadgeBorderOpacity"`
		RatingBadgeBackgroundOpacity  int            `json:"ratingBadgeBackgroundOpacity"`
		RatingBadgeBorderWidth        int            `json:"ratingBadgeBorderWidth"`
		IconPlateFilled               bool           `json:"iconPlateFilled"`
		IconOutlineColor              string         `json:"iconOutlineColor"`
		IconOutlineWidth              int            `json:"iconOutlineWidth"`
		NoBackgroundBadgeOutlineColor string         `json:"noBackgroundBadgeOutlineColor"`
		NoBackgroundBadgeOutlineWidth int            `json:"noBackgroundBadgeOutlineWidth"`
		NoBackgroundBadgeOutlineGlow  bool           `json:"noBackgroundBadgeOutlineGlow"`
		AggregateBar                  bool           `json:"aggregateBar"`
		AggregateBarPos               string         `json:"aggregateBarPos"`
		Trending                      bool           `json:"trending"`
		TrendingRank                  bool           `json:"trendingRank,omitempty"`
		TrendingRankScale             int            `json:"trendingRankScale,omitempty"`
		TrendingRankPos               string         `json:"trendingRankPos,omitempty"`
		TrendingRankBackgroundOpacity int            `json:"trendingRankBackgroundOpacity,omitempty"`
		TrendingRankBorderWidth       float64        `json:"trendingRankBorderWidth,omitempty"`
		TrendingRankBorderColor       string         `json:"trendingRankBorderColor,omitempty"`
		TrendingRankBorderOpacity     int            `json:"trendingRankBorderOpacity,omitempty"`
		// The rank changes daily, so a render showing one is keyed to its day.
		TrendingRankDay    string        `json:"trendingRankDay,omitempty"`
		TrendingStyle      TrendingStyle `json:"trendingStyle"`
		BackdropAsPoster   bool          `json:"backdropAsPoster"`
		WatchedBarColor    string        `json:"watchedBarColor,omitempty"`
		WatchedBarScale    int           `json:"watchedBarScale,omitempty"`
		BackdropLogo       bool          `json:"backdropLogo"`
		LogoWidth          int           `json:"logoWidth"`
		LogoHeight         int           `json:"logoHeight"`
		LogoPos            int           `json:"logoPos"`
		LogoAnchor         string        `json:"logoAnchor"`
		LogoScrimSize      int           `json:"logoScrimSize,omitempty"`
		LogoScrimOpacity   int           `json:"logoScrimOpacity,omitempty"`
		LogoShadowOffsetX  int           `json:"logoShadowOffsetX,omitempty"`
		LogoShadowOffsetY  int           `json:"logoShadowOffsetY,omitempty"`
		LogoShadowStyle    string        `json:"logoShadowStyle,omitempty"`
		LogoShadowColor    string        `json:"logoShadowColor,omitempty"`
		LogoFrost          bool          `json:"logoFrost,omitempty"`
		LogoBottomMargin   int           `json:"logoBottomMargin,omitempty"`
		BottomFadeHeight   int           `json:"bottomFadeHeight,omitempty"`
		BottomFadeOpacity  int           `json:"bottomFadeOpacity,omitempty"`
		BottomFadeColor    string        `json:"bottomFadeColor,omitempty"`
		BottomBlurHeight   int           `json:"bottomBlurHeight,omitempty"`
		BottomBlurStrength int           `json:"bottomBlurStrength,omitempty"`
		BottomBlurFeather  *int          `json:"bottomBlurFeather,omitempty"`
		TopBlurHeight      int           `json:"topBlurHeight,omitempty"`
		TopBlurStrength    int           `json:"topBlurStrength,omitempty"`
		TopBlurFeather     *int          `json:"topBlurFeather,omitempty"`
		RatingRing         bool          `json:"ratingRing"`
		RatingRingPos      string        `json:"ratingRingPos"`
		RatingRingColor    string        `json:"ratingRingColor"`
		OutputFormat       OutputFormat  `json:"outputFormat,omitempty"`
		OutputQuality      int           `json:"outputQuality,omitempty"`
		// Grouped components keep their omitempty tags, so a config with none of
		// these set hashes exactly as it did before the fields existed.
		GenreBadgeConfig
		QualityBadgeConfig
		TrendingConfig
		RatingBadgeConfig
		AggregateConfig
		AgeRatingConfig
		PerSurfaceBaseConfig
		RatingRingConfig
		RandomPosterConfig
	}
	// Ratings and quality badges draw in configured order, and the row caps keep
	// the first N, so the order belongs in the key.
	ratings := cfg.Ratings
	badges := cfg.Badges

	c := canonical{
		Size:                          cfg.Size,
		ArtworkSource:                 cfg.ArtworkSource,
		ArtworkSourceMovie:            cfg.ArtworkSourceMovie,
		ArtworkSourceSeries:           cfg.ArtworkSourceSeries,
		ArtworkSourceAnime:            cfg.ArtworkSourceAnime,
		Language:                      cfg.Language,
		FallbackLanguage:              cfg.FallbackLanguage,
		LogoCountryOnly:               cfg.LogoCountryOnly,
		TextPreference:                cfg.TextPreference,
		Ratings:                       ratings,
		RatingsLayout:                 cfg.RatingsLayout,
		BadgeStyle:                    cfg.BadgeStyle,
		BadgeTheme:                    cfg.BadgeTheme,
		Badges:                        badges,
		AgeRating:                     cfg.AgeRating,
		GenrePlaceholder:              cfg.GenrePlaceholder,
		AgeRatingPlaceholder:          cfg.AgeRatingPlaceholder,
		RatingRingPlaceholder:         cfg.RatingRingPlaceholder,
		RatingRingPlaceholderColor:    cfg.RatingRingPlaceholderColor,
		PlaceholderStyle:              cfg.PlaceholderStyle,
		RatingUnavailableMark:         cfg.RatingUnavailableMark,
		BadgeShadow:                   cfg.BadgeShadow,
		BadgeFrost:                    cfg.BadgeFrost,
		AgeRatingPos:                  cfg.AgeRatingPos,
		AgeRatingOffsetX:              cfg.AgeRatingOffsetX,
		AgeRatingOffsetY:              cfg.AgeRatingOffsetY,
		AgeRatingScale:                cfg.AgeRatingScale,
		ReleaseStatusOffsetX:          cfg.ReleaseStatusOffsetX,
		ReleaseStatusOffsetY:          cfg.ReleaseStatusOffsetY,
		ReleaseStatusScale:            cfg.ReleaseStatusScale,
		ReleaseStatusHideDigital:      cfg.ReleaseStatusHideDigital,
		ReleaseStatusPreferDisc:       cfg.ReleaseStatusPreferDisc,
		TopRatedOffsetX:               cfg.TopRatedOffsetX,
		TopRatedOffsetY:               cfg.TopRatedOffsetY,
		TopRatedScale:                 cfg.TopRatedScale,
		AwardsOffsetX:                 cfg.AwardsOffsetX,
		AwardsOffsetY:                 cfg.AwardsOffsetY,
		AwardsScale:                   cfg.AwardsScale,
		AwardsBorderWidth:             cfg.AwardsBorderWidth,
		StingerOffsetX:                cfg.StingerOffsetX,
		StingerOffsetY:                cfg.StingerOffsetY,
		StingerScale:                  cfg.StingerScale,
		ReleaseStatus:                 cfg.ReleaseStatus,
		TopRated:                      cfg.TopRated,
		TopRatedPos:                   cfg.TopRatedPos,
		Awards:                        cfg.Awards,
		AwardsPos:                     cfg.AwardsPos,
		Stinger:                       cfg.Stinger,
		StingerPos:                    cfg.StingerPos,
		ReleaseStatusPos:              cfg.ReleaseStatusPos,
		Genre:                         cfg.Genre,
		GenrePos:                      cfg.GenrePos,
		Providers:                     cfg.Providers,
		ProvidersCountry:              cfg.ProvidersCountry,
		ProvidersPos:                  cfg.ProvidersPos,
		ProvidersLayout:               cfg.ProvidersLayout,
		ProvidersAllow:                cfg.ProvidersAllow,
		ProvidersMax:                  cfg.ProvidersMax,
		ProvidersLogos:                cfg.ProvidersLogos,
		ProvidersStyle:                cfg.ProvidersStyle,
		Studio:                        cfg.Studio,
		StudioPos:                     cfg.StudioPos,
		StudioMax:                     cfg.StudioMax,
		StudioStyle:                   cfg.StudioStyle,
		StudioScale:                   cfg.StudioScale,
		StudioOffsetX:                 cfg.StudioOffsetX,
		StudioOffsetY:                 cfg.StudioOffsetY,
		ProvidersSubscriptionOnly:     cfg.ProvidersSubscriptionOnly,
		ProviderBadgeScale:            cfg.ProviderBadgeScale,
		ProviderBadgeOffsetX:          cfg.ProviderBadgeOffsetX,
		ProviderBadgeOffsetY:          cfg.ProviderBadgeOffsetY,
		NetworkTileColor:              cfg.NetworkTileColor,
		RatingsMovie:                  cfg.RatingsMovie,
		RatingsSeries:                 cfg.RatingsSeries,
		RatingsAnime:                  cfg.RatingsAnime,
		MetaLine:                      cfg.MetaLine,
		MetaLineAgeRating:             cfg.MetaLineAgeRating,
		MetaLineGenreOff:              !cfg.MetaLineGenre,
		MetaLineScale:                 cfg.MetaLineScale,
		MetaLineOffsetX:               cfg.MetaLineOffsetX,
		MetaLineOffsetY:               cfg.MetaLineOffsetY,
		AggregateAccentWidth:          cfg.AggregateAccentWidth,
		RatingBadgeDensity:            cfg.RatingBadgeDensity,
		RatingBadgeGap:                cfg.RatingBadgeGap,
		RatingIconGap:                 cfg.RatingIconGap,
		RatingBadgeBorderColor:        cfg.RatingBadgeBorderColor,
		RatingValueColor:              cfg.RatingValueColor,
		RatingBadgeBorderOpacity:      cfg.RatingBadgeBorderOpacity,
		RatingBadgeBackgroundOpacity:  cfg.RatingBadgeBackgroundOpacity,
		RatingBadgeBorderWidth:        cfg.RatingBadgeBorderWidth,
		IconPlateFilled:               cfg.IconPlateFilled,
		IconOutlineColor:              cfg.IconOutlineColor,
		IconOutlineWidth:              cfg.IconOutlineWidth,
		NoBackgroundBadgeOutlineColor: cfg.NoBackgroundBadgeOutlineColor,
		NoBackgroundBadgeOutlineWidth: cfg.NoBackgroundBadgeOutlineWidth,
		NoBackgroundBadgeOutlineGlow:  cfg.NoBackgroundBadgeOutlineGlow,
		AggregateBar:                  cfg.AggregateBar,
		AggregateBarPos:               cfg.AggregateBarPos,
		Trending:                      cfg.Trending,
		TrendingRank:                  cfg.TrendingRank,
		TrendingRankScale:             cfg.TrendingRankScale,
		TrendingRankPos:               cfg.TrendingRankPos,
		TrendingRankBackgroundOpacity: cfg.TrendingRankBackgroundOpacity,
		TrendingRankBorderWidth:       cfg.TrendingRankBorderWidth,
		TrendingRankBorderColor:       cfg.TrendingRankBorderColor,
		TrendingRankBorderOpacity:     cfg.TrendingRankBorderOpacity,
		TrendingStyle:                 cfg.TrendingStyle,
		BackdropAsPoster:              cfg.BackdropAsPoster,
		WatchedBarColor:               cfg.WatchedBarColor,
		WatchedBarScale:               cfg.WatchedBarScale,
		BackdropLogo:                  cfg.BackdropLogo,
		LogoScrimSize:                 cfg.LogoScrimSize,
		LogoScrimOpacity:              cfg.LogoScrimOpacity,
		LogoShadowOffsetX:             cfg.LogoShadowOffsetX,
		LogoShadowOffsetY:             cfg.LogoShadowOffsetY,
		LogoShadowStyle:               cfg.LogoShadowStyle,
		LogoShadowColor:               cfg.LogoShadowColor,
		LogoFrost:                     cfg.LogoFrost,
		LogoBottomMargin:              cfg.LogoBottomMargin,
		BottomFadeHeight:              cfg.BottomFadeHeight,
		BottomFadeOpacity:             cfg.BottomFadeOpacity,
		BottomFadeColor:               cfg.BottomFadeColor,
		BottomBlurHeight:              cfg.BottomBlurHeight,
		BottomBlurStrength:            cfg.BottomBlurStrength,
		BottomBlurFeather:             cfg.BottomBlurFeather,
		TopBlurHeight:                 cfg.TopBlurHeight,
		TopBlurStrength:               cfg.TopBlurStrength,
		TopBlurFeather:                cfg.TopBlurFeather,
		LogoWidth:                     cfg.LogoWidth,
		LogoHeight:                    cfg.LogoHeight,
		LogoPos:                       cfg.LogoPos,
		LogoAnchor:                    cfg.LogoAnchor,
		RatingRing:                    cfg.RatingRing,
		RatingRingPos:                 cfg.RatingRingPos,
		RatingRingColor:               cfg.RatingRingColor,
		OutputFormat:                  cfg.OutputFormat,
		OutputQuality:                 cfg.OutputQuality,
		GenreBadgeConfig:              cfg.GenreBadgeConfig,
		QualityBadgeConfig:            cfg.QualityBadgeConfig,
		TrendingConfig:                cfg.TrendingConfig,
		RatingBadgeConfig:             cfg.RatingBadgeConfig,
		AggregateConfig:               cfg.AggregateConfig,
		AgeRatingConfig:               cfg.AgeRatingConfig,
		PerSurfaceBaseConfig:          cfg.PerSurfaceBaseConfig,
		RatingRingConfig:              cfg.RatingRingConfig,
		RandomPosterConfig:            cfg.RandomPosterConfig,
	}
	if c.TrendingRank {
		if f := trendingRankDay.Load(); f != nil {
			c.TrendingRankDay = (*f)()
		}
	}
	b, _ := json.Marshal(c)
	// Fold any preserved-but-unmodeled fields into the key so two migrated
	// configs that differ only in a not-yet-honoured field don't collide in the
	// cache. Legacy-free configs hash exactly as before.
	if merged, err := mergeLegacy(b, cfg.Legacy); err == nil {
		b = merged
	}
	sum := sha256.Sum256(append([]byte(renderVersion+"|"), b...))
	return hex.EncodeToString(sum[:])
}

// CanonicalJSON returns the canonical JSON representation of cfg, suitable for
// export and import round-trips. Ratings and Badges keep their configured order,
// which is the order they draw in.
func CanonicalJSON(cfg Config) (json.RawMessage, error) {
	out := cfg
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(out); err != nil {
		return nil, err
	}
	marshalled := bytes.TrimRight(buf.Bytes(), "\n")
	// Re-attach preserved fields so an export/import round-trip keeps every key a
	// migrated config carried, not just the ones v3 models today.
	merged, err := mergeLegacy(marshalled, out.Legacy)
	if err != nil {
		return nil, err
	}
	return json.RawMessage(merged), nil
}

func normalizeMediaSize(v string) MediaSize {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "small", "compact", "stremio":
		return SizeSmall
	case "normal", "standard", "default":
		return SizeNormal
	case "large":
		return SizeLarge
	case "4k", "uhd", "ultra", "verylarge":
		return Size4K
	}
	return ""
}

func normalizeOutputFormat(v string) OutputFormat {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "auto", "":
		return OutputAuto
	case "jpeg", "jpg":
		return OutputJPEG
	case "png":
		return OutputPNG
	}
	return ""
}

func normalizeArtworkSource(v string) ArtworkSource {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "tmdb":
		return ArtworkTMDB
	case "fanart":
		return ArtworkFanart
	case "cinemeta", "imdb":
		return ArtworkCinemeta
	case "omdb":
		return ArtworkOMDB
	case "random":
		return ArtworkRandom
	case "kitsu":
		return ArtworkKitsu
	case "mediux":
		return ArtworkMediux
	}
	return ""
}

func normalizeTextPreference(v string) TextPreference {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "original":
		return TextOriginal
	case "clean":
		return TextClean
	case "textless":
		return TextTextless
	case "alternative":
		return TextAlternative
	case "random":
		return TextRandom
	}
	return ""
}

// normalizeWatchedSource returns "mdblist", or "" for Trakt, the default.
func normalizeWatchedSource(v string) string {
	if strings.EqualFold(strings.TrimSpace(v), "mdblist") {
		return "mdblist"
	}
	return ""
}

func normalizeTrendingStyle(v string) TrendingStyle {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "arrow-word", "arrowword", "arrow_word":
		return TrendingArrowWord
	case "flame-word", "flameword", "flame_word":
		return TrendingFlameWord
	case "word", "word-only", "wordonly":
		return TrendingWord
	case "arrow", "arrow-only", "arrowonly":
		return TrendingArrow
	case "flame", "flame-only", "flameonly":
		return TrendingFlame
	}
	return ""
}

func normalizeRatingsLayout(v string) RatingsLayout {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "top":
		return LayoutTop
	case "bottom":
		return LayoutBottom
	case "left":
		return LayoutLeft
	case "right":
		return LayoutRight
	// "left-right" is the spelling a v2 config carries for the same layout.
	case "split-side", "splittside", "split_side", "left-right", "leftright", "left_right":
		return LayoutSplitSide
	case "top-bottom", "topbottom", "top_bottom":
		return LayoutTopBottom
	// v2 gave the backdrop and thumbnail their own layout names. "center" is a
	// horizontally centred row, which is what the bottom strip already draws;
	// "right vertical" is the single right-hand column.
	case "center", "centre", "centered", "centred":
		return LayoutBottom
	case "right-vertical", "rightvertical", "right_vertical", "right vertical":
		return LayoutRight
	case "left-vertical", "leftvertical", "left_vertical", "left vertical":
		return LayoutLeft
	case "none", "hidden", "off":
		return LayoutNone
	}
	return ""
}

func dedupeStrings(in []string) []string {
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}

// maxIconURLs bounds how many sources one profile can point at custom marks.
const (
	maxIconURLs   = 32
	maxIconURLLen = 1024
)

// parseIconURLs keeps the entries whose value is an absolute http(s) URL.
func parseIconURLs(in map[string]string) map[string]string {
	var m map[string]string
	for k, v := range in {
		k = strings.ToLower(strings.TrimSpace(k))
		v = strings.TrimSpace(v)
		if k == "" || v == "" || len(v) > maxIconURLLen || len(m) >= maxIconURLs {
			continue
		}
		u, err := url.Parse(v)
		if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || u.User != nil {
			continue
		}
		if m == nil {
			m = make(map[string]string, len(in))
		}
		m[k] = v
	}
	return m
}

// customRatingLabelMax bounds the label so it fits on one badge.
const customRatingLabelMax = 12

// parseCustomRatingLabel keeps printable characters, trimmed and capped.
func parseCustomRatingLabel(raw string) string {
	var b strings.Builder
	n := 0
	for _, r := range strings.TrimSpace(raw) {
		if n == customRatingLabelMax {
			break
		}
		if unicode.IsPrint(r) {
			b.WriteRune(r)
			n++
		}
	}
	return strings.TrimSpace(b.String())
}
