package loopback

// m25d_test.go — THE M25d NOTIFICATIONS-PAGE PROBE HARNESS (decision 133's
// page — the owner's four-part order part D): the notifications page's whole
// story through the REAL chain — the m22b harness (the localnode at the
// SYNC_REF pin behind the production Lane A/Lane B stack) +
// scripts/probe-notificationspage.mjs as the browser side. The probe seeds
// its own world through the page's own surfaces (the local-first law: the
// four API-mintable kinds through the page's fetch + the two backdated rows
// through the harness's direct writer against the LOCALNODE's file — the M14
// battery's own pattern), then walks the doc shape, the login round-trip, the
// seeded feed through the M14 fragment arm, the S191 filter chips + the hash
// deep-links, the palette (the moved probe-online arm), the island rail, the
// OFFLINE reload from the mirror, the reconnect convergence, the FA pass (the
// two-round law applied to the fragment's me-cache language), zero page
// errors. The gate: HIBANA_M25D_PROBE=1 (the desktop.yml probe lane sets it).

import (
	"os"
	"path/filepath"
	"testing"
)

// TestM25dNotificationsPageProbe drives the NOTIFICATIONS page's whole story
// through scripts/probe-notificationspage.mjs: the doc shape (the M25d round's
// island embed — htmx KEPT, alpine + idiomorph + the web shell stripped), the
// login round-trip, the seeded six-kind world (the honest split: the five
// mirror-carried kinds in the fragment + the stale kind in the chrome-cached
// JSON — the badge's surface), the S191 chips + the deep-links, the palette +
// the rail (the moved probe-online arms), the OFFLINE reload from the mirror,
// the reconnect, the FA pass, zero page errors.
func TestM25dNotificationsPageProbe(t *testing.T) {
	if os.Getenv("HIBANA_M25D_PROBE") != "1" {
		t.Skip("the M25d notifications-page probe: opt-in (boots localnode + Playwright Chromium; the desktop.yml probe lane sets HIBANA_M25D_PROBE=1)")
	}
	w := m22bBootWorld(t)
	outDir := os.Getenv("HIBANA_M25D_OUT")
	if outDir == "" {
		outDir = filepath.Join(os.TempDir(), "probe-notificationspage")
	}
	m22bRunProbe(t, w, "probe-notificationspage.mjs", outDir, m17bSrc(t))
	t.Logf("M25d notifications-page probe: ALL GREEN (results: %s)", filepath.Join(outDir, "results.json"))
}
