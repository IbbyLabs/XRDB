package compose

import (
	"image"
	"sync/atomic"

	"xrdb_rewrite/internal/provider"
)

// serviceWordmarks maps providerMatchKey to the service's wide logo on TMDB.
var serviceWordmarks = map[string]string{
	"netflix":             "/wwemzKWzjKYJFfCeiB57q3r4Bcm.png",
	"amazonprimevideo":    "/w7HfLNm9CWwRmAMU58udl2L7We7.png",
	"primevideo":          "/w7HfLNm9CWwRmAMU58udl2L7We7.png",
	"disney+":             "/1edZOYAfoyZyZ3rklNSiUpXX30Q.png",
	"max":                 "/nmU0UMDJB3dRRQSTUqawzF2Od1a.png",
	"hulu":                "/pqUTCleNUiTLAVlelGxUgWn1ELh.png",
	"appletv+":            "/bngHRFi794mnMq34gfVcm9nDxN1.png",
	"appletv":             "/bngHRFi794mnMq34gfVcm9nDxN1.png",
	"paramount+":          "/fi83B1oztoS47xxcemFdPMhIzK.png",
	"paramount+essential": "/fi83B1oztoS47xxcemFdPMhIzK.png",
	"peacock":             "/gIAcGTjKKr0KOHL5s4O36roJ8p7.png",
	"peacockpremium+":     "/gIAcGTjKKr0KOHL5s4O36roJ8p7.png",
	"crunchyroll":         "/qqyXcZlJQKlRmAD1TCKV7mGLQlt.png",
	"starz":               "/qx3Y9LCaK4mq1ykFuDIfjshlo3U.png",
	"mgm+":                "/89TXvQzvoKvyqD9EEogohzMJ8D6.png",
	"amc+":                "/hECpNxPnJowi91GQ1uAXevmk2g1.png",
	"shudder":             "/Ap2jtXPy3QlLMi1GYLtasq7VoN3.png",
	"mubi":                "/ltHubSF7YTefDDE62BNlxROYnxc.png",
	"britbox":             "/n8YeTJow7qmgfjgoQ51Xi2MQezB.png",
	"discovery+":          "/1D1bS3Dyw4ScYnFWTlBOvJXC3nb.png",
	"nowtv":               "/oRTdpuqVyVjQAE1h72BEE5Zxo5E.png",
	"nowtvcinema":         "/oRTdpuqVyVjQAE1h72BEE5Zxo5E.png",
	"now":                 "/oRTdpuqVyVjQAE1h72BEE5Zxo5E.png",
	"bbciplayer":          "/an0NpVNUK445AWDQTaLIFuL3isE.png",
	"itvx":                "/9NZkB99XBofL8XCBV19lKEfhAkU.png",
	"channel4":            "/hbifXPpM55B1fL5wPo7t72vzN78.png",
	"amazonvideo":         "/w7HfLNm9CWwRmAMU58udl2L7We7.png",
	"appletvstore":        "/bngHRFi794mnMq34gfVcm9nDxN1.png",
	"youtube":             "/i9YpTodhXMOAYo0TZrP0UrHeunc.png",
	"tubitv":              "/8OAFRLPQ4w888UDkDtnXpdnRfEQ.png",
	"tubi":                "/8OAFRLPQ4w888UDkDtnXpdnRfEQ.png",
	"plutotv":             "/6xI75dFULiEks0Dqm3Uag7CiC29.png",
}

// serviceIconSize matches the square icon tiles.
var serviceIconSize = logoStripSize{tileH: 44, padX: 11, radius: 9, maxW: 88, maxH: 28, bareMaxW: 100, bareMaxH: 38}

var serviceWordmarkSize = logoStripSize{tileH: 68, padX: 17, radius: 14, maxW: 138, maxH: 44, bareMaxW: 156, bareMaxH: 52}

// oneWordmarkEach drops a service whose wordmark an earlier one already draws,
// such as a rental store sharing its brand with a subscription.
func oneWordmarkEach(providers []provider.WatchProvider) []provider.WatchProvider {
	seen := map[string]bool{}
	out := make([]provider.WatchProvider, 0, len(providers))
	for _, p := range providers {
		mark := serviceWordmarks[providerMatchKey(p.Name)]
		if mark != "" && seen[mark] {
			continue
		}
		seen[mark] = true
		out = append(out, p)
	}
	return out
}

// drawServiceLogos draws the services as wordmarks, or as icons in a style
// other than the tile.
func drawServiceLogos(base *image.NRGBA, shown []provider.WatchProvider, scale float64, occ *occupancy, opts providerBadgeOpts) bool {
	size := serviceIconSize
	if opts.logos == "full" {
		size = serviceWordmarkSize
	}
	strip := logoStripOpts{
		size: size, style: opts.style, pos: opts.pos,
		offsetX: opts.offsetX, offsetY: opts.offsetY,
		tileColor: opts.tileColor, noShadow: opts.noShadow, frost: opts.frost, column: opts.column,
	}
	var outage atomic.Bool
	marks := fetchMarks(len(shown), func(i int) logoMark {
		if opts.logos == "full" {
			raw, down := fetchTMDBLogo(wideLogoSize, serviceWordmarks[providerMatchKey(shown[i].Name)])
			if raw != nil {
				return strip.markFor(raw)
			}
			if down {
				outage.Store(true)
			}
		}
		if raw := fetchProviderLogo(shown[i].LogoPath); raw != nil {
			return strip.markFor(raw)
		}
		return logoMark{label: shortProviderName(shown[i].Name)}
	})
	drawLogoStrip(base, marks, scale, occ, strip)
	return !outage.Load()
}
