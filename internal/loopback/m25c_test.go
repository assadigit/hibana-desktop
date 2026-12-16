package loopback

// m25c_test.go — THE M25c SETTINGS-PAGE PROBE HARNESS (the D-06 settings
// family's page half): the settings page's whole offline story through the
// REAL chain — the m22b harness (the localnode at the SYNC_REF pin behind
// the production Lane A/Lane B stack) + scripts/probe-settingspage.mjs as
// the browser side. The probe seeds its own world through the page's own
// surfaces (the local-first law: two tags through the page's own fetch + a
// project created + soft-deleted for the trash panel), then walks the doc
// shape, the login round-trip, the ONLINE cards over the owned arms, the
// OFFLINE reload from the island + the mirror/chrome cache, the offline
// queued writes (the prefs PATCH + the trash purge + the avatar trio's
// instant bytes), the honest offline cards, the reconnect convergence (the
// drain + the GITHUB-ONLY avatar hold), the FA pass, zero page errors.
// The gate: HIBANA_M25C_PROBE=1 (the desktop.yml probe lane sets it).

import (
	"os"
	"path/filepath"
	"testing"
)

// TestM25cSettingsPageProbe drives the SETTINGS page's offline story through
// scripts/probe-settingspage.mjs: the doc shape (the D-06 round's island
// embed), the login round-trip, the seeded world through the page's own
// surfaces (the chips through the M25c chips arm), the OFFLINE reload from
// the mirror + the chrome cache, the offline queued write family (the
// timezone flip + the trash purge + the avatar trio), the honest dead-wire
// cards, the reconnect convergence, the FA pass, zero page errors.
func TestM25cSettingsPageProbe(t *testing.T) {
	if os.Getenv("HIBANA_M25C_PROBE") != "1" {
		t.Skip("the M25c settings-page probe: opt-in (boots localnode + Playwright Chromium; the desktop.yml probe lane sets HIBANA_M25C_PROBE=1)")
	}
	w := m22bBootWorld(t)
	outDir := os.Getenv("HIBANA_M25C_OUT")
	if outDir == "" {
		outDir = filepath.Join(os.TempDir(), "probe-settingspage")
	}
	m22bRunProbe(t, w, "probe-settingspage.mjs", outDir, m17bSrc(t))
	t.Logf("M25c settings-page probe: ALL GREEN (results: %s)", filepath.Join(outDir, "results.json"))
}
