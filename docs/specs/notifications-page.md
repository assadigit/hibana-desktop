> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

# SPEC — Decision 133's notifications page offline (the M25d round: the owner's four-part order part D, the LAST section-A gateway page)

**Goal.** The register's last section-A gateway page — row 21, notifications.html — joins the
island as a bundled document: the whole page (the derived feed + the S191 filter chips + the
hash deep-links) renders from the MIRROR through the M14-owned fragment arm, online and
offline, at the SAME island pin `7f6e8fe3` (web v0.4.1.78 — NO re-pin, NO web session: the
audit found no server-side need). The page's whole data story is ALREADY owned (M14 + S15);
the round is the page half only. The four-part order closes here.

**The audit:** `docs/audits/2026-12-16-notifications-audit.md` (the page's own surface map,
the data verdict, the zero-mutation map, the 143-class host inventory — the round's real work).

## §1 Scope — IN

1. **The island embed** (`scripts/sync-island.mjs`): notifications.html through the pipeline
   at the pin — the M6 tasks-shape strip/keep: the 19 shared sheets → the ONE board-bundle
   insert; htmx KEPT (the page's own transport, the S24 class); alpine + idiomorph + boot +
   hib-init + mobile-nav + install-prompt STRIPPED (zero x-data, zero hx-morph — verified at
   the pin); the restored chrome chain KEPT (queue + app + touch-drag + the i18n trio + nav +
   palette + zen + micro + go-to); the page's own controller `js/notifications-page.js` KEPT
   (the manifest's ONE new file); the inserts: the icon.svg favicon + the board-bundle link +
   desktop-login.css + the desktop-owned script block before htmx + the login gate after
   `<body>` (the page carries exactly one — verified) + the Kanban back link at the main's
   head (the tasks.html twin anchor).
2. **The Lane A lane**: `NotificationsMiddleware` (internal/ui/authinject.go, the
   indexMiddleware shape) + the dispatch pair (`/notifications` + `/notifications.html` →
   `/notifications.html`, internal/router/laneA.go) + the loopback pair
   (internal/loopback/loopback.go's islandDocPaths) + the `TestIslandPathsRedirectBack` walk
   pair.
3. **The 143-class amendment wave** (one recorded reason each — the audit §3's 18-row map):
   - `scripts/probe-online.mjs`: stageSignIn → `/login.html` direct (the boot-guard-bounce
     arm RETIRES; the landing assert → the fetch-level `GET /api/auth/me` proof); the palette
     arm → the M25d probe; the rail arms RETIRE (TestIslandPathsRedirectBack owns the handoff;
     the island rail is the probe's check); the create-write host → the card page's post-login
     context; the notifications feed arm RETIRES (the probe owns the story); the i18n stamping
     + stageSecurity + stageOffline hosts → `/signup.html`; the offline rail-click arm RETIRES;
     the offline walk's notifications row LEAVES; stageDeadSession → `/login.html` direct (the
     302 arm RETIRES; the re-sign-in round-trip keeps its teeth).
   - `scripts/probe-airplane.mjs`: the gateway park → `/signup.html`.
   - `scripts/cdp/g1-smoke.mjs`: the chain's first page → `/signup.html`; the redirect hop →
     `/register` (the web's own 301 shape); the marker walk adjusts.
   - The Go tests: the token arm + the normalization hosts → `/signup.html`/`/reset.html`;
     the five-pages walk's redirect hop + router_test's redirect test → `/register`; the
     router_test Lane D walk's notifications row LEAVES; the blocklist query hop →
     `/signup.html`; the dead fixture arms retire-with-comment (the M16 `/timeline` style).
4. **The probe**: `scripts/probe-notificationspage.mjs` (the m22b/M25c template — the m22b
   harness at the SYNC_REF pin behind the production Lane A/Lane B stack) +
   `internal/loopback/m25d_test.go` (`TestM25dNotificationsPageProbe`, the
   `HIBANA_M25D_PROBE` gate) + the desktop.yml probe lane line (the F-7 atomicity: the probe
   + its lane line in the SAME commit). The checklist: the doc shape (the gate + the back
   link + htmx KEPT + alpine/idiomorph/boot/hib-init/mobile-nav/install-prompt stripped +
   the controller + the 19-sheet bundle) · the unauth boot paints the island's login gate ·
   the login round-trip · the seeded world (the six kinds: the API-mintable rows through the
   page's own fetch + the two backdated rows through the harness's direct localnode write —
   the M14 battery's own split) · the feed renders the three severity groups + the empty
   group omits · the filter chips act + the counts · the hash deep-link (`#urgent`) · the
   OFFLINE reload (the kill → the fragment from the MIRROR; the offline page NEVER shows) ·
   the palette on the island page (the Ctrl+K + the search hits — the moved arm) · the rail
   on the island page (the chrome-cache partial renders + the island links) · the badge's
   honest cached class · the reconnect (the revive → the SyncNow → the fragment re-renders
   the same truth — the two-round law observed where a cached read must see a write) · the
   FA pass (`SetLanguage('fa')` + the reload → `dir=rtl` + the wire's own FA titles
   فوری/به‌زودی/توجه + the Persian digits) · ZERO page errors. **GREEN ×2 CONSECUTIVE**
   against the real localnode at the pin.
5. **The PARITY flips** (the hand-maintained register, the M22b row class): the section-A
   PAGE ROW 21's Mode cell `OFFLINE (read)` → `OFFLINE` + the row's cells carry the M25d
   record (the bundled island document; htmx the page's OWN transport; the feed over the
   M14 mirror arm; the badge over the chrome cache) — **the endpoint counts DO NOT move**
   (all the page's endpoint rows are already OFFLINE — the M25d note records the no-move
   arithmetic) · the M25d note lands after the M25c note · the counts line's move history
   gains the M25d sentence · the generator seed's row 21 flips with the same round (the
   "the generator seed mirrors the flipped state" law).
6. **The release** through the merge law: CI green ×2 at the pushed head (all five lanes)
   → the `--no-ff` merge to main (BOTH versions in the message) → the autorelease bumps the
   patch (`v0.1.100-desktop` — the ladder's own arithmetic) + the tag → the tag lane ALL
   SIX green → every asset digest re-checked against the release API → `/releases/latest`
   answers. The RELEASE_PAT rides the repaired seal (the M25c renewal).
7. **The records tail**: RECON §60 + the PROGRESS M25d header/row + the worklog entry + the
   NEXT-SESSION-PROMPT (whatever the owner orders next — the four-part order D closes here;
   ask).

## §2 Scope — OUT

- ANY web half (no re-pin, no hibana-source release — the pin's bytes are the page's bytes;
  the audit verified the empty pin-vs-main diff).
- Any new localapi arm, outbox op kind, media-queue kind, migration, store_v5 ladder
  amendment, S14 scenario bump, or battery (the fragment arm is M14's; the JSON/counts arms
  are S15's chrome cache; the route is read-only at the pin — verified).
- The dashboard/projects interaction-layer pages (decisions 134/137's own deferrals).
- The auth pages' own embeds (login/signup/reset/confirm stay the honest gateway remainder —
  the pre-auth surfaces ARE the gateway's own class).

## §3 The build order (one session, the C1 checkpoints)

1. The embed + the sync run + the island gate ×2 (the manifest 123 → 124 files).
2. The Lane A lane + the loopback pair + the island-walk pair + the Go test amendments (one
   commit — the lane's own wiring never lands without its walks).
3. The probe-online + airplane + g1-smoke amendments (one commit — the 143-class wave).
4. The probe + its lane line (one commit — the F-7 atomicity) + the probe GREEN ×2.
5. The PARITY flips + the seed mirror (one commit).
6. The release through the merge law (CI green ×2 → the merge → the autorelease → the tag
   lane → the digests).
7. The records tail (RECON §60 + PROGRESS + the worklog + the NEXT-SESSION-PROMPT).

## §4 Done-criteria (the exit checklist)

- [ ] The island gate `--check` OK ×2 at 124 files @ the pin (the doc + the manifest's one
      new file; the strip/keep ops byte-recorded).
- [ ] `/notifications` + `/notifications.html` serve the island doc through Lane A
      (the middleware + the dispatch + the loopback pair); `TestIslandPathsRedirectBack`
      walks both routes.
- [ ] The 18-row 143-class amendment map executed, one recorded reason each (the audit §3's
      own inventory — every retirement keeps its teeth elsewhere: the island probe, the Go
      walk, or the fetch-level proofs).
- [ ] probe-notificationspage GREEN ×2 CONSECUTIVE (the whole checklist above) against the
      real localnode at the pin; `node --check` on every touched script.
- [ ] TestS10OnlineProbes green ×2 (the amended five stages through the real gateway chain).
- [ ] The airplane E2E's park assert green on the new host (the lane's own proof).
- [ ] The PARITY row-21 flip + the M25d note + the no-move counts sentence + the seed's
      row-21 mirror.
- [ ] The standing teeth at every change: gofmt = the 34 legacy files exactly (NEVER
      `-w` a legacy-list file) · the tab-vs-space law (patch Go files through byte-exact
      scripts, never a whitespace-normalizing editor) · `go vet` linux + windows ·
      `go test -race ./...` EXIT=0 with 0 `--- SKIP:` lines (decision 108) · the secrets
      scan of every staged diff · the D-165 yaml parse-check before the workflow push.
- [ ] CI green ×2 at the pushed head (all five lanes).
- [ ] The release v0.1.100-desktop cut through the merge law; the tag lane ALL SIX green;
      every asset digest re-checked MATCH; `/releases/latest` answers.
- [ ] The records tail complete (RECON §60 + the PROGRESS M25d header/row + the worklog +
      the NEXT-SESSION-PROMPT).
