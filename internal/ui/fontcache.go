package ui

import (
	"net/http"
	"strings"
)

// fontcache.go — THE FONT HEARTATTACK FIX (WEB-13 item 4, the desktop's own
// belt). The owner's report: "i was checking fonts, then it got reset to
// tahoma/aria (became styleless) I had to quit the app and start .exe again
// … it was like a font heartattack and hiccup."
//
// THE DIAGNOSED CHAIN (the root, from the wails v2.17.0 source's own words):
//
//  1. The island's font bytes ride the wails.localhost asset lane, where
//     http.ServeContent over an embed.FS answers with NO cache validators at
//     all — embed's ModTime is the zero time (no Last-Modified), no ETag, no
//     Cache-Control. The WebView therefore treats every woff2 as instantly
//     stale and RE-FETCHES the whole used set on every navigation — a fresh
//     burst of lazy font fetches (the @font-face unicode-range loads fire on
//     every attr flip) through the WebResourceRequested COM pipeline on
//     EVERY page load, unlike the web (whose own lane stamps fonts
//     'public, max-age=86400, stale-while-revalidate=604800' — server.ts
//     cacheControlFor + the prod _headers rule; the desktop never had the
//     twin).
//
//  2. That pipeline is the lane whose own wails authors documented the hang
//     class TWICE — responsewriter_windows.go rewrites any 304 to a 500
//     ("WebView2 has problems when a request returns a 304 status code and
//     the WebView2 is going to hang for other requests including IPC
//     calls"), and request_windows.go strips the revalidation conditionals
//     for the same reason. A burst of parallel font fetches + one stall =
//     the documented hang = every later fetch (fonts, PATCHes, page loads)
//     never lands = the faces never resolve and the stacks fall through
//     Vazir/General Sans to Tahoma/Arial — "reset to tahoma/aria, became
//     styleless" — and only a restart cures (a fresh WebView2 + a warm
//     cache), exactly the owner's experience.
//
// THE BELT: stamp the web's own cache policy on the font/vendor bytes
// BEFORE the asset handler runs. A pre-set header survives — the wails
// handler only sets Content-Type when absent (assethandler.go
// serveFSFile's own guard) and http.ServeContent never touches
// Cache-Control. After the first load the WebView disk-caches every font
// for a day and serves stale-while-revalidating after that, so the
// per-navigation burst collapses to the first launch per island pin — out
// of the hang window. PARITY, not invention: the value is the web's own
// cacheControlFor answer for the vendor/woff2 families, byte-for-byte
// (server.ts:53-54 + the prod _headers rule "images and fonts only change
// on deploy and get 1d + a week of stale-while-revalidate").
//
// The other half of the fix is island-borne (both sides): the modal's
// font flip now KICKS the chosen face's load ahead of the attr flip
// (notebook-settings.js — the fetch starts at the click, not at paint),
// and the canvas menu's kick gained a both-scripts sample (its FA modes
// were a silent no-op). This file is the desktop-only half.

// fontCacheControl is the web's own policy for the font/vendor byte
// families (server.ts cacheControlFor + the prod _headers rule) and, since
// WEB-14, the /audio/* family (the web's own _headers rule for the typing-
// sounds MP3s — the same value).
const fontCacheControl = "public, max-age=86400, stale-while-revalidate=604800"

// FontCacheMiddleware stamps the font/vendor cache policy on the island's
// font-carrying paths before the asset handler answers. It never intercepts:
// every request still falls through to the wrapped handler — the middleware
// only pre-sets the header the wails lane would never set itself.
func (a *API) FontCacheMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet || r.Method == http.MethodHead {
			if webFontCachePath(r.URL.Path) {
				w.Header().Set("Cache-Control", fontCacheControl)
			}
		}
		next.ServeHTTP(w, r)
	})
}

// webFontCachePath answers whether the path is one of the web's
// cacheControlFor vendor/woff2 arms: the /fonts/ pack, the vendor stack's
// own files (Vazir + General Sans), and any other woff2/woff the island
// carries. WEB-14 adds the web's own /audio/* arm (the typing-sounds
// round's _headers rule — the SAME policy value, byte-for-byte): the four
// Scribo MP3s the typing-sound engine pools fetch on EVERY page load once
// a device opts in (14 preload="auto" Audio elements per page) would ride
// the validator-less wails lane — the exact burst class this belt exists
// for, and the pools re-land it on every navigation without the stamp.
// Everything else keeps the wails lane's own (absent) policy —
// the pages stay no-store by their own lanes, the API routes carry their
// own no-store stamps, and the ?v=-busted app css/js keep their
// revalidating behavior (the SW owns them).
func webFontCachePath(p string) bool {
	if strings.HasPrefix(p, "/fonts/") {
		return true
	}
	if strings.HasPrefix(p, "/vendor/") {
		return true
	}
	// WEB-14: the web's own /audio/* rule (public/_headers @ the pin) —
	// same 1d + SWR value the fonts carry.
	if strings.HasPrefix(p, "/audio/") {
		return true
	}
	return strings.HasSuffix(p, ".woff2") || strings.HasSuffix(p, ".woff")
}
