package store

// write_settings.go — THE D-06 SETTINGS FAMILY'S WRITE CORES (M25b, the
// desktop data half; the owner's four-part order part C's first build
// slice): the trash purge/empty arms' LOCAL TRUTH + the queued ops, and the
// PATCH prefs arm's SEATS + its queued op. The parity sources (hibana-source
// at the M25b pin, v0.4.1.78):
//
//      src/routes/settings.ts:274  POST /api/settings/trash/purge
//      src/routes/settings.ts:298  POST /api/settings/trash/empty
//      src/routes/settings.ts:188  PATCH /api/settings (prefsSchema)
//
// THE TRASH ARMS' LOCAL TRUTH (the spec's law): the project/note/todo rows
// drop from the mirror immediately + the AP-32 null-out sweep applies
// LOCALLY WITH the local stamps — byte-parity with the seamed web behavior
// (v0.4.1.78 landed the two `updated_at = ?` stamps the audit found; the
// sweep + the stamps are the same transaction shape the web half landed —
// the sweep is what lets every OTHER desktop learn the attach died, and
// the stamp is what lets THIS desktop serve the swept note's new truth).
// The mirror has no FK cascades (the DDL is flat by design — the pull owns
// consistency), so the empty arm's explicit project_archives sweep ports
// verbatim (S253's named sweep — the web's own byte) and the purge arm
// relies on the same residue doctrine the server's cron purge does
// (SYNC.md §4: the pull re-syncs what a hard delete orphaned; the trash
// view never surfaces residue).
//
// THE PATCH ARM'S SEATS (the D-04=A local-first law, generalized from the
// sheet's SetLanguage precedent):
//   - language_pref routes through THE SEAT THE SHEET OWNS — the
//     ui.language_pending meta row (LangPendingMetaKey, the string twin of
//     internal/ui's constant — the chromeNames precedent: both packages
//     pin the shared row name with named provenance). The in-memory override
//     + the hibana:lang event ride the shell-wired hook (the localapi's
//     SetLangApply — main.go wires bridge.SetLangSeed + EventsEmit, so the
//     sheet's segmented control and the page's own flip never disagree).
//     The seat's lifecycle stays the SHEET'S own: the loop's
//     FlushPendingLanguage ships the owed PATCH and clears the row on its
//     2xx (the queued op ships the same value first — LWW by nature, both
//     writes agree by construction).
//   - timezone / dash_show_* / dash_order ride THIS family's own pending
//     row (SettingsPrefsPendingKey — a JSON object of the validated
//     fields). The drain's 2xx on settings.patch clears it (sync/outbox.go
//     clearsSettingsSeats) and the round's RefreshChrome re-caches the
//     overview with the server's confirmed truth — the local truth wins
//     until the round refresh confirms.
//
// The users table itself is NEVER served (the scope registry's law) — no
// mirror row is written by this file; the seats are meta rows and the
// queued ops are outbox rows, both account-scoped (ResetAccount prunes
// them with the account — the keepMeta list names only device rows).

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
)

// LangPendingMetaKey is the mirror meta row carrying the LOCAL-FIRST
// language override — the string twin of internal/ui.LangPendingMetaKey
// ("ui.language_pending", the sheet's own constant). Both packages pin the
// row name; the ui package owns the in-memory seat + the flush, this
// family writes the row exactly as the sheet's own persist hook does (the
// chromeNames precedent — sync.chromeRefreshPaths and
// localapi.chromeNames both pin the cache-row names).
const LangPendingMetaKey = "ui.language_pending"

// SettingsPrefsPendingKey is the D-06 family's own seat: a JSON object of
// the validated non-language prefs (timezone, dash_show_*,
// dash_order) owed to the server. Fields the refreshed cache already
// confirms are indistinguishable from the cache — the seat exists exactly
// while a queued settings.patch is un-landed (the drain's 2xx clears the
// row whole).
const SettingsPrefsPendingKey = "settings.prefs_pending"

// SettingsAvatarPendingKey is the avatar seat's row: AvatarSeatPending
// while a queued upload is un-landed (the composed me/overview slices mark
// avatar_path with the honest pending marker), AvatarSeatCleared while a
// queued delete is un-landed (the composed slices answer null). Absent =
// no avatar op is owed — the cached truth serves verbatim.
const SettingsAvatarPendingKey = "settings.avatar_pending"

// The seat's vocabulary.
const (
	AvatarSeatPending = "pending" // a queued avatar PUT is un-landed
	AvatarSeatCleared = "cleared" // a queued avatar DELETE is un-landed
)

// AvatarMediaKind is the media queue's avatar row kind (mediaPathFor routes
// it to PUT /api/settings/avatar; the cache key is the bare "avatar" — one
// user per mirror, the me-row's own single-avatar law).
const AvatarMediaKind = "avatar"

// AvatarCacheKey is the media cache row the avatar bytes live in (the
// instant write at enqueue + the drained upload's after-life + the file
// GET's on-demand wire fill — all one key).
const AvatarCacheKey = "avatar"

// AvatarPendingPath is the honestly-named marker the composed me/overview
// slices answer for avatar_path while a queued upload is un-landed — never
// a fake server path (the page renders `pic = !!user.avatar_path` and the
// file GET serves the REAL queued bytes; the string names itself).
const AvatarPendingPath = "desktop-pending-avatar"

// SettingsWriteResult is the trash arms' outcome (the wire's own shapes:
// the purge answers {ok,kind,id}, the empty answers {ok,purgedProjects,
// purgedNotes,purgedTodos}).
type SettingsWriteResult struct {
	OK             bool
	Code           WriteCode
	Kind           string // the purge's kind, verbatim
	ID             string // the purge's id, verbatim
	PurgedProjects int
	PurgedNotes    int
	PurgedTodos    int
}

// The purge tables — PURGE_TABLES at the pin (settings.ts:271).
const purgeKindProject = "project"
const purgeKindNote = "note"
const purgeKindTodo = "todo"

// PurgeTrashItem is POST /api/settings/trash/purge's core (settings.ts:274):
// the 404 guard (only a row ALREADY soft-deleted is reachable — a live item
// must go through its own delete flow first), then the hard DELETE + the
// AP-32 sweep (kind=project) WITH the local stamp — byte-parity with the
// seamed web behavior — and the queued op, all ONE transaction. The
// screenshot BYTES arm (purgeShotBytes) is a server-side best-effort the
// desktop never owns (the bytes live in the assets repo; the drain's 2xx
// makes the server sweep them).
func (s *Store) PurgeTrashItem(ctx context.Context, userID, kind, id, now string) (SettingsWriteResult, error) {
	if kind != purgeKindProject && kind != purgeKindNote && kind != purgeKindTodo {
		return SettingsWriteResult{OK: false, Code: WriteInvalidInput}, nil
	}
	table := map[string]string{purgeKindProject: "projects", purgeKindNote: "quick_notes", purgeKindTodo: "sadhana_tasks"}[kind]
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SettingsWriteResult{}, err
	}
	defer tx.Rollback()

	var one int
	if err := tx.QueryRowContext(ctx,
		fmt.Sprintf(`SELECT 1 FROM %s WHERE id = ? AND user_id = ? AND deleted_at IS NOT NULL`, table),
		id, userID).Scan(&one); err == sql.ErrNoRows {
		return SettingsWriteResult{OK: false, Code: WriteNotFound}, nil
	} else if err != nil {
		return SettingsWriteResult{}, err
	}
	if _, err := tx.ExecContext(ctx,
		fmt.Sprintf(`DELETE FROM %s WHERE id = ? AND user_id = ?`, table), id, userID); err != nil {
		return SettingsWriteResult{}, fmt.Errorf("store: trash purge %s: %w", table, err)
	}
	// AP-32 + the S05 stamp (v0.4.1.78's seam, byte-parity): attached notes
	// must not keep a dead project id, and the sweep is VISIBLE state of
	// those notes — the same statement stamps their updated_at so the pull
	// re-serves them and the attach chip dies in the mirror too.
	if kind == purgeKindProject {
		if _, err := tx.ExecContext(ctx,
			`UPDATE quick_notes SET project_id = NULL, updated_at = ? WHERE project_id = ?`, now, id); err != nil {
			return SettingsWriteResult{}, fmt.Errorf("store: trash purge sweep: %w", err)
		}
	}
	op := OutboxOp{Op: "POST", Entity: "settings.trash_purge", EntityID: id,
		Payload: fmt.Sprintf(`{"kind":%s,"id":%s}`, jsonStr(kind), jsonStr(id))}
	canceled, err := coalesceTx(ctx, tx, op, "settings", "trash_purge")
	if err != nil {
		return SettingsWriteResult{}, err
	}
	if !canceled {
		if err := insertOutboxTx(ctx, tx, op); err != nil {
			return SettingsWriteResult{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return SettingsWriteResult{}, err
	}
	return SettingsWriteResult{OK: true, Kind: kind, ID: id}, nil
}

// EmptyTrash is POST /api/settings/trash/empty's core (settings.ts:298): the
// pre-counts (the answer's own numbers — the counts the LOCAL drops
// produce), then ONE transaction — the AP-32 sweep (stamped, the user-scoped
// twin of the purge's seam), the S253 project_archives sweep (the web's own
// explicit byte — the mirror has no FK, so the named sweep ports verbatim),
// the three families' DELETEs, and the queued op.
func (s *Store) EmptyTrash(ctx context.Context, userID, now string) (SettingsWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SettingsWriteResult{}, err
	}
	defer tx.Rollback()

	count := func(table string) (int, error) {
		var n int
		if err := tx.QueryRowContext(ctx,
			fmt.Sprintf(`SELECT COUNT(*) FROM %s WHERE user_id = ? AND deleted_at IS NOT NULL`, table),
			userID).Scan(&n); err != nil {
			return 0, err
		}
		return n, nil
	}
	projects, err := count("projects")
	if err != nil {
		return SettingsWriteResult{}, err
	}
	notes, err := count("quick_notes")
	if err != nil {
		return SettingsWriteResult{}, err
	}
	todos, err := count("sadhana_tasks")
	if err != nil {
		return SettingsWriteResult{}, err
	}
	// AP-32 + the S05 stamp (v0.4.1.78's seam): the user-scoped sweep runs
	// BEFORE the projects DELETE (the subquery reads the rows being
	// removed) exactly as the web's transaction does — byte-parity.
	if _, err := tx.ExecContext(ctx,
		`UPDATE quick_notes SET project_id = NULL, updated_at = ?
                 WHERE user_id = ? AND project_id IN
                   (SELECT id FROM projects WHERE user_id = ? AND deleted_at IS NOT NULL)`,
		now, userID, userID); err != nil {
		return SettingsWriteResult{}, fmt.Errorf("store: trash empty sweep: %w", err)
	}
	// S253 (audit DB-3): project_archives has NO FK (0046) — the web sweeps
	// this user's purged projects' archive rows explicitly; the flat mirror
	// DDL needs the same named sweep (never a silent orphan).
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM project_archives WHERE project_id IN
                   (SELECT id FROM projects WHERE user_id = ? AND deleted_at IS NOT NULL)`,
		userID); err != nil {
		return SettingsWriteResult{}, fmt.Errorf("store: trash empty archives sweep: %w", err)
	}
	for _, table := range []string{"projects", "quick_notes", "sadhana_tasks"} {
		if _, err := tx.ExecContext(ctx,
			fmt.Sprintf(`DELETE FROM %s WHERE user_id = ? AND deleted_at IS NOT NULL`, table),
			userID); err != nil {
			return SettingsWriteResult{}, fmt.Errorf("store: trash empty %s: %w", table, err)
		}
	}
	op := OutboxOp{Op: "POST", Entity: "settings.trash_empty", EntityID: "trash"}
	canceled, err := coalesceTx(ctx, tx, op, "settings", "trash_empty")
	if err != nil {
		return SettingsWriteResult{}, err
	}
	if !canceled {
		if err := insertOutboxTx(ctx, tx, op); err != nil {
			return SettingsWriteResult{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return SettingsWriteResult{}, err
	}
	return SettingsWriteResult{OK: true, PurgedProjects: projects, PurgedNotes: notes, PurgedTodos: todos}, nil
}

// SetAvatarSeat writes the avatar seat's verdict (the queued PUT's "pending"
// / the queued DELETE's "cleared") — the write the localapi's arms make
// beside their queue writes; the drains clear it on the op's 2xx.
func (s *Store) SetAvatarSeat(ctx context.Context, verdict string) error {
	return s.SetMeta(ctx, SettingsAvatarPendingKey, verdict)
}

// ClearAvatarSeat dissolves the seat (the drained op's 2xx — the server's
// own mint is the truth; the next RefreshChrome re-caches it).
func (s *Store) ClearAvatarSeat(ctx context.Context) error {
	return s.DeleteMeta(ctx, SettingsAvatarPendingKey)
}

// ClearAvatarSeatUnlessQueued dissolves the seat only when no avatar upload
// is still queued (the id-window ordering law's drain side, the logo
// family's own): a delete that lands while a NEWER put is pending must not
// mask the newer intent — the seat keeps the pending truth until the
// upload itself drains. An unreadable identity degrades to the plain clear
// (the account is gone; nothing is owed).
func (s *Store) ClearAvatarSeatUnlessQueued(ctx context.Context) error {
	if uid, ok, err := s.MirrorUserID(ctx); err == nil && ok && s.MediaQueueHas(ctx, AvatarMediaKind, uid) {
		return nil // a newer upload is still queued — the seat stands
	}
	return s.ClearAvatarSeat(ctx)
}

// DeleteAvatar is DELETE /api/settings/avatar's core (settings.ts:242): the
// seat's cleared verdict + THE UN-LANDED UPLOAD CANCEL (the id-window
// ordering law — the logo family's own class: a pending media-queue avatar
// PUT is MOOT once the remove wins locally; letting the stuck upload drain
// later would RE-SET the avatar the user just removed) + the queued op, all
// ONE transaction.
func (s *Store) DeleteAvatar(ctx context.Context, userID string) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM media_queue WHERE kind = ? AND target_id = ? AND state != ?`,
		AvatarMediaKind, userID, MediaQueueStateDead); err != nil {
		return fmt.Errorf("store: delete avatar (cancel upload): %w", err)
	}
	if err := putMetaTx(ctx, tx, SettingsAvatarPendingKey, AvatarSeatCleared); err != nil {
		return fmt.Errorf("store: avatar seat: %w", err)
	}
	if err := insertOutboxTx(ctx, tx, OutboxOp{
		Op: "DELETE", Entity: "settings.avatar.delete", EntityID: "avatar",
	}); err != nil {
		return err
	}
	return tx.Commit()
}

// PatchSettings is PATCH /api/settings's core (settings.ts:188): the
// validated body's seats + the queued op, ONE transaction. payload is the
// RAW request body verbatim (the wire's own body — the drain replays it
// byte-for-byte); fields is the validated subset the seats carry (the
// non-language fields — language_pref is the SHEET's seat, written here
// under its own row name; calendar_pref never seats: the wire DERIVES it
// from language and never stores the submitted value).
func (s *Store) PatchSettings(ctx context.Context, payload string, fields map[string]json.RawMessage, lang string, hasLang bool) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// The non-language fields' seat: the pending row keeps only the fields
	// this PATCH actually sets (a later PATCH may set a different subset —
	// the outbox's own patch-merge law overlays the payloads; the seat
	// overlays the same way so the composed GETs answer the merged truth).
	seat := map[string]json.RawMessage{}
	for k, v := range fields {
		if k == "language_pref" || k == "calendar_pref" {
			continue // the language rides the sheet's own row; calendar derives
		}
		seat[k] = v
	}
	if len(seat) > 0 {
		if err := putMetaTx(ctx, tx, SettingsPrefsPendingKey, seatJSON(seat)); err != nil {
			return fmt.Errorf("store: settings patch seat: %w", err)
		}
	}
	// The language seat: the sheet's own row, written exactly as its persist
	// hook writes it (the flush's 2xx owns the clear — the queued op ships
	// the same value first, LWW by nature).
	if hasLang {
		if err := putMetaTx(ctx, tx, LangPendingMetaKey, lang); err != nil {
			return fmt.Errorf("store: settings patch language seat: %w", err)
		}
	}
	op := OutboxOp{Op: "PATCH", Entity: "settings.patch", EntityID: "prefs", Payload: payload}
	canceled, err := coalesceTx(ctx, tx, op, "settings", "patch")
	if err != nil {
		return err
	}
	if !canceled {
		if err := insertOutboxTx(ctx, tx, op); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// SettingsPrefsSeat reads the pending-prefs seat (nil when nothing is owed).
func (s *Store) SettingsPrefsSeat(ctx context.Context) (map[string]json.RawMessage, bool, error) {
	v, ok, err := s.GetMeta(ctx, SettingsPrefsPendingKey)
	if err != nil || !ok || v == "" {
		return nil, false, err
	}
	var seat map[string]json.RawMessage
	if err := json.Unmarshal([]byte(v), &seat); err != nil || seat == nil {
		return nil, false, nil // an unparseable seat is no seat — the cache serves
	}
	return seat, true, nil
}

// AvatarSeat reads the avatar seat's verdict ("" when nothing is owed).
func (s *Store) AvatarSeat(ctx context.Context) (string, error) {
	v, ok, err := s.GetMeta(ctx, SettingsAvatarPendingKey)
	if err != nil || !ok {
		return "", err
	}
	return v, nil
}

// jsonStr quotes one JSON string literal (the payload's own kind/id pair).
func jsonStr(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

// seatJSON marshals the seat deterministically (Go's map-ordered marshal —
// the row is the localapi's own seat, never a wire byte).
func seatJSON(m map[string]json.RawMessage) string {
	b, err := json.Marshal(m)
	if err != nil {
		return "{}"
	}
	return string(b)
}

// putMetaTx is SetMeta inside a caller's transaction (the seat + the queued
// op land atomically — the same one-transaction law every write core
// follows).
func putMetaTx(ctx context.Context, tx *sql.Tx, key, value string) error {
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO meta (key, value) VALUES (?, ?)
                 ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, value); err != nil {
		return err
	}
	return nil
}
