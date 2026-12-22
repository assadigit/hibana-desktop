package localapi

// identity_cache_test.go — THE M40/S2 IDENTITY CACHING LAW's battery (the
// spec §B4): the A0 grammar arms (the version recipe D-193 + the charset
// guard + the match predicate — the lib/http.ts twins) + the three byte
// routes' FOUR-WAY serve contract (match-serve immutable ·
// mismatch-online-refetch · mismatch-offline-1h · miss-offline-404 + the
// miss-online wire fill) over the light mirror harness (the localapi_test.go
// seedMirror shape). The queued-upload arms (the instant cache write class)
// live where they lived — the difftest family; this battery owns the LAW.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/store"
)

const (
	ccHour      = "private, max-age=3600"
	ccImmutable = "private, max-age=31536000, immutable"
)

// identitySeed builds the light mirror for the serve-law battery: one
// project p1 with a CURRENT logo_path, one spark folder f1 with a CURRENT
// banner_path, and the cached me chrome carrying avatar_path — the three
// rows the family's byte routes key their freshness truth on.
func identitySeed(t *testing.T) *store.Store {
	t.Helper()
	s := seedMirror(t)
	if err := s.SetMediaDir(t.TempDir() + "/media"); err != nil {
		t.Fatalf("the media dir wiring (the cache lane's own file layer): %v", err)
	}
	ctx := context.Background()
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := s.DB().ExecContext(ctx, q, args...); err != nil {
			t.Fatalf("seed %q: %v", q, err)
		}
	}
	exec(`UPDATE projects SET logo_path = 'project-logos/p1/logo-1700000000-ab12cd34.png' WHERE id = 'p1'`)
	exec(`INSERT INTO spark_folders (id, user_id, name, sort_order, created_at, icon, color_fill, color_text, banner_path)
              VALUES ('f1','u-1','Folder',0,'2026-01-01T00:00:00.000Z',NULL,'#F0CCCC','#682727','banners/f1/banner-1700000000-fe12aa34.png')`)
	if err := s.PutChrome(ctx, "me", "application/json", "",
		`{"user":{"id":"2","username":"owner","avatar_path":"avatars/2/avatar-1700000000-cd34ef56.png"}}`); err != nil {
		t.Fatalf("the me chrome seed: %v", err)
	}
	return s
}

// stubFetcher is the ONLINE wire seam: it records the path it was asked
// for (the wire URL carries NO ?v — a fill wants the current bytes) and
// answers the fresh generation.
func stubFetcher(t *testing.T, wantPath string, body []byte) MediaFetcher {
	t.Helper()
	return func(ctx context.Context, p string) (*api.MediaResult, error) {
		if p != wantPath {
			t.Errorf("the wire fetch URL must be the bare route (NO ?v): got %q want %q", p, wantPath)
		}
		return &api.MediaResult{Status: http.StatusOK, ContentType: "image/png", Body: body}, nil
	}
}

// getCC reads one serve's verdict back.
func getCC(t *testing.T, rec *httptest.ResponseRecorder) (string, string) {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", rec.Code, rec.Body.String())
	}
	return rec.Header().Get("Cache-Control"), rec.Body.String()
}

// ---- (1) THE A0 GRAMMAR — the version recipe + the charset guard -------------

func TestIdentityGrammar(t *testing.T) {
	cases := []struct {
		path string
		want string
	}{
		{"project-logos/p1/logo-1700000000-ab12cd34.png", "logo-1700000000-ab12cd34.png"},
		{"avatars/2/avatar-1700000000-cd34ef56.png", "avatar-1700000000-cd34ef56.png"},
		{"banners/f1/banner-1700000000-fe12aa34.png", "banner-1700000000-fe12aa34.png"},
		{"logo-1.png", "logo-1.png"}, // no slash — the whole path is the basename
		{"a/b/", ""},                 // empty basename — no version
		{"", ""},                     // empty path — no version
		{"a/b/odd name.png", ""},     // the charset guard: a space serves NO version
		{"a/b/under_score-dash.dot", "under_score-dash.dot"},
	}
	for _, c := range cases {
		if got := identityVersion(c.path); got != c.want {
			t.Errorf("identityVersion(%q) = %q, want %q", c.path, got, c.want)
		}
	}
	// The img-site builder: stamped iff a version exists, plain otherwise.
	if got := identityFileURL("/api/projects/p1/logo/file", "project-logos/p1/logo-1700000000-ab12cd34.png"); got != "/api/projects/p1/logo/file?v=logo-1700000000-ab12cd34.png" {
		t.Errorf("identityFileURL stamped: %q", got)
	}
	if got := identityFileURL("/api/projects/p1/logo/file", "a/b/odd name.png"); got != "/api/projects/p1/logo/file" {
		t.Errorf("identityFileURL odd path: %q (the plain URL — no param)", got)
	}
	if got := identityFileURL("/api/projects/p1/logo/file", ""); got != "/api/projects/p1/logo/file" {
		t.Errorf("identityFileURL empty path: %q", got)
	}
	// The match predicate: absent ?v never matches; a match needs the row's
	// CURRENT basename; the guard holds on both sides.
	cur := "project-logos/p1/logo-1700000000-ab12cd34.png"
	if !identityVersionMatch("logo-1700000000-ab12cd34.png", cur) {
		t.Error("the current basename must match")
	}
	if identityVersionMatch("", cur) {
		t.Error("an absent ?v never matches (the 1h fallback)")
	}
	if identityVersionMatch("logo-stale.png", cur) {
		t.Error("a stale ?v never matches")
	}
	if identityVersionMatch("odd name.png", "a/b/odd name.png") {
		t.Error("the charset guard: an odd basename never matches")
	}
}

// ---- (2) THE LOGO ROUTE — the four-way contract + the wire fill --------------

func TestLogoFileServeLaw(t *testing.T) {
	const v1 = "PNG-BYTES-GENERATION-ONE"
	const v2 = "PNG-BYTES-GENERATION-TWO"
	const cur = "logo-1700000000-ab12cd34.png"
	ctx := context.Background()

	t.Run("match_serve_immutable", func(t *testing.T) {
		s := identitySeed(t)
		if err := s.PutMediaFile(ctx, "logo:p1", "image/png", []byte(v1)); err != nil {
			t.Fatalf("cache seed: %v", err)
		}
		reg := New(s)
		rec := serveLocal(t, reg, http.MethodGet, "/api/projects/p1/logo/file?v="+cur)
		cc, body := getCC(t, rec)
		if cc != ccImmutable {
			t.Errorf("the match arm must answer immutable: %q", cc)
		}
		if body != v1 {
			t.Errorf("the cached generation must serve: %q", body)
		}
	})

	t.Run("mismatch_offline_1h", func(t *testing.T) {
		s := identitySeed(t)
		if err := s.PutMediaFile(ctx, "logo:p1", "image/png", []byte(v1)); err != nil {
			t.Fatalf("cache seed: %v", err)
		}
		reg := New(s) // no mediaFetch — OFFLINE
		rec := serveLocal(t, reg, http.MethodGet, "/api/projects/p1/logo/file?v=logo-stale.png")
		cc, body := getCC(t, rec)
		if cc != ccHour {
			t.Errorf("the offline mismatch must keep the 1h law WITHOUT the immutable claim: %q", cc)
		}
		if body != v1 {
			t.Errorf("the old logo beats the broken glyph: %q", body)
		}
		// the absent ?v is the same class (the stale page's own shape)
		rec = serveLocal(t, reg, http.MethodGet, "/api/projects/p1/logo/file")
		cc, _ = getCC(t, rec)
		if cc != ccHour {
			t.Errorf("the absent-?v offline serve must keep the 1h law: %q", cc)
		}
	})

	t.Run("mismatch_online_refetch", func(t *testing.T) {
		s := identitySeed(t)
		if err := s.PutMediaFile(ctx, "logo:p1", "image/png", []byte(v1)); err != nil {
			t.Fatalf("cache seed: %v", err)
		}
		reg := New(s)
		reg.SetMediaFetcher(stubFetcher(t, "/api/projects/p1/logo/file", []byte(v2)))
		rec := serveLocal(t, reg, http.MethodGet, "/api/projects/p1/logo/file?v=logo-stale.png")
		cc, body := getCC(t, rec)
		if cc != ccImmutable {
			t.Errorf("the refetched CURRENT generation serves under the NEW version's immutable law: %q", cc)
		}
		if body != v2 {
			t.Errorf("the wire's fresh bytes must serve: %q", body)
		}
		// the cache overwrite: the fill landed under the same key
		got, _, ok, err := s.GetMediaFile(ctx, "logo:p1")
		if err != nil || !ok || string(got) != v2 {
			t.Errorf("the cache overwrite: ok=%v body=%q err=%v", ok, got, err)
		}
	})

	t.Run("miss_offline_404", func(t *testing.T) {
		s := identitySeed(t) // the row has a CURRENT logo_path but NO cached bytes
		reg := New(s)        // no mediaFetch — OFFLINE
		rec := serveLocal(t, reg, http.MethodGet, "/api/projects/p1/logo/file?v="+cur)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("a cold cache OFFLINE answers the honest 404: %d %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("miss_online_fill", func(t *testing.T) {
		s := identitySeed(t)
		reg := New(s)
		reg.SetMediaFetcher(stubFetcher(t, "/api/projects/p1/logo/file", []byte(v2)))
		rec := serveLocal(t, reg, http.MethodGet, "/api/projects/p1/logo/file?v="+cur)
		cc, body := getCC(t, rec)
		if cc != ccImmutable {
			t.Errorf("a fill whose ?v matches the row serves immutable: %q", cc)
		}
		if body != v2 {
			t.Errorf("the wire fill: %q", body)
		}
		// the fill landed: the SECOND serve reads the cache (the stub is
		// gone — a nil fetcher proves no second wire touch)
		reg.SetMediaFetcher(nil)
		rec = serveLocal(t, reg, http.MethodGet, "/api/projects/p1/logo/file?v="+cur)
		cc, body = getCC(t, rec)
		if cc != ccImmutable || body != v2 {
			t.Errorf("one wire touch per generation: cc=%q body=%q", cc, body)
		}
	})
}

// ---- (3) THE AVATAR ROUTE — the same law on the cached me's avatar_path ------

func TestAvatarFileServeLaw(t *testing.T) {
	const v1 = "PNG-AVATAR-ONE"
	const v2 = "PNG-AVATAR-TWO"
	const cur = "avatar-1700000000-cd34ef56.png"
	ctx := context.Background()

	t.Run("match_serve_immutable", func(t *testing.T) {
		s := identitySeed(t)
		if err := s.PutMediaFile(ctx, store.AvatarCacheKey, "image/png", []byte(v1)); err != nil {
			t.Fatalf("cache seed: %v", err)
		}
		reg := New(s)
		rec := serveLocal(t, reg, http.MethodGet, "/api/settings/avatar/file?v="+cur)
		cc, body := getCC(t, rec)
		if cc != ccImmutable {
			t.Errorf("the match arm: %q", cc)
		}
		if body != v1 {
			t.Errorf("the cached generation: %q", body)
		}
	})

	t.Run("mismatch_offline_1h", func(t *testing.T) {
		s := identitySeed(t)
		if err := s.PutMediaFile(ctx, store.AvatarCacheKey, "image/png", []byte(v1)); err != nil {
			t.Fatalf("cache seed: %v", err)
		}
		reg := New(s)
		rec := serveLocal(t, reg, http.MethodGet, "/api/settings/avatar/file?v=avatar-stale.png")
		cc, body := getCC(t, rec)
		if cc != ccHour {
			t.Errorf("the offline mismatch: %q", cc)
		}
		if body != v1 {
			t.Errorf("the old avatar beats the broken glyph: %q", body)
		}
	})

	t.Run("mismatch_online_refetch", func(t *testing.T) {
		s := identitySeed(t)
		if err := s.PutMediaFile(ctx, store.AvatarCacheKey, "image/png", []byte(v1)); err != nil {
			t.Fatalf("cache seed: %v", err)
		}
		reg := New(s)
		reg.SetMediaFetcher(stubFetcher(t, "/api/settings/avatar/file", []byte(v2)))
		rec := serveLocal(t, reg, http.MethodGet, "/api/settings/avatar/file?v=avatar-stale.png")
		cc, body := getCC(t, rec)
		if cc != ccImmutable {
			t.Errorf("the refetched generation: %q", cc)
		}
		if body != v2 {
			t.Errorf("the wire's fresh bytes: %q", body)
		}
		if got, _, ok, err := s.GetMediaFile(ctx, store.AvatarCacheKey); err != nil || !ok || string(got) != v2 {
			t.Errorf("the cache overwrite: ok=%v body=%q err=%v", ok, got, err)
		}
	})

	t.Run("miss_offline_404", func(t *testing.T) {
		s := identitySeed(t) // the me chrome carries a path but NO cached bytes
		reg := New(s)
		rec := serveLocal(t, reg, http.MethodGet, "/api/settings/avatar/file?v="+cur)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("the cold cache OFFLINE: %d %s", rec.Code, rec.Body.String())
		}
	})
}

// ---- (4) THE BANNER ROUTE (D-192) — the same law + the wire arm --------------

func TestBannerFileServeLaw(t *testing.T) {
	const v1 = "PNG-BANNER-ONE"
	const v2 = "PNG-BANNER-TWO"
	const cur = "banner-1700000000-fe12aa34.png"
	ctx := context.Background()

	t.Run("match_serve_immutable", func(t *testing.T) {
		s := identitySeed(t)
		if err := s.PutMediaFile(ctx, "banner:f1", "image/png", []byte(v1)); err != nil {
			t.Fatalf("cache seed: %v", err)
		}
		reg := New(s)
		rec := serveLocal(t, reg, http.MethodGet, "/api/projects/sparks/folders/f1/banner/file?v="+cur)
		cc, body := getCC(t, rec)
		if cc != ccImmutable {
			t.Errorf("the match arm: %q", cc)
		}
		if body != v1 {
			t.Errorf("the cached generation: %q", body)
		}
	})

	t.Run("mismatch_offline_1h", func(t *testing.T) {
		s := identitySeed(t)
		if err := s.PutMediaFile(ctx, "banner:f1", "image/png", []byte(v1)); err != nil {
			t.Fatalf("cache seed: %v", err)
		}
		reg := New(s)
		rec := serveLocal(t, reg, http.MethodGet, "/api/projects/sparks/folders/f1/banner/file?v=banner-stale.png")
		cc, body := getCC(t, rec)
		if cc != ccHour {
			t.Errorf("the offline mismatch: %q", cc)
		}
		if body != v1 {
			t.Errorf("the old banner beats the broken glyph: %q", body)
		}
	})

	t.Run("mismatch_online_refetch", func(t *testing.T) {
		s := identitySeed(t)
		if err := s.PutMediaFile(ctx, "banner:f1", "image/png", []byte(v1)); err != nil {
			t.Fatalf("cache seed: %v", err)
		}
		reg := New(s)
		reg.SetMediaFetcher(stubFetcher(t, "/api/projects/sparks/folders/f1/banner/file", []byte(v2)))
		rec := serveLocal(t, reg, http.MethodGet, "/api/projects/sparks/folders/f1/banner/file?v=banner-stale.png")
		cc, body := getCC(t, rec)
		if cc != ccImmutable {
			t.Errorf("the refetched generation: %q", cc)
		}
		if body != v2 {
			t.Errorf("the wire's fresh bytes: %q", body)
		}
		if got, _, ok, err := s.GetMediaFile(ctx, "banner:f1"); err != nil || !ok || string(got) != v2 {
			t.Errorf("the cache overwrite: ok=%v body=%q err=%v", ok, got, err)
		}
	})

	t.Run("miss_offline_404", func(t *testing.T) {
		s := identitySeed(t) // the row has a CURRENT banner_path but NO cache
		reg := New(s)
		rec := serveLocal(t, reg, http.MethodGet, "/api/projects/sparks/folders/f1/banner/file?v="+cur)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("the cold cache OFFLINE: %d %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("miss_online_fill", func(t *testing.T) {
		s := identitySeed(t)
		reg := New(s)
		reg.SetMediaFetcher(stubFetcher(t, "/api/projects/sparks/folders/f1/banner/file", []byte(v2)))
		rec := serveLocal(t, reg, http.MethodGet, "/api/projects/sparks/folders/f1/banner/file?v="+cur)
		cc, body := getCC(t, rec)
		if cc != ccImmutable {
			t.Errorf("a fill whose ?v matches the row serves immutable: %q", cc)
		}
		if body != v2 {
			t.Errorf("the wire fill: %q", body)
		}
		reg.SetMediaFetcher(nil)
		rec = serveLocal(t, reg, http.MethodGet, "/api/projects/sparks/folders/f1/banner/file?v="+cur)
		cc, body = getCC(t, rec)
		if cc != ccImmutable || body != v2 {
			t.Errorf("one wire touch per generation: cc=%q body=%q", cc, body)
		}
	})
}
