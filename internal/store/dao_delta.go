package store

// The delta-page apply (S14 — SYNC.md §3–§4 + spec §8.4): ONE page of
// GET /api/sync/changes lands in ONE SQLite transaction, in this order:
//
//      upserts  the delta collections in parent-first order (projects before
//               strategies before sprints before dev_tasks — the v4-era tables
//               still carry their FKs, so children must not arrive before
//               parents; defer_foreign_keys=ON is the belt for same-page
//               ordering the order cannot express);
//      sets     the whole-table families, replaced set-by-set — a local row
//               with an UNSYNCED OUTBOX ENTRY is PRESERVED (spec §8.4: never
//               overwrite a row that has an unsynced outbox entry), and the
//               served rows insert with ON CONFLICT DO NOTHING so a preserved
//               row is never clobbered (the next pull after the op drains
//               reconciles);
//      tombs    the tombstone phase per SYNC.md §4 (newer-upsert-wins,
//               soft-deleted rows stay, unmirrored entities ignored, the
//               delete-vs-edit conflict rule);
//      aging    local trash rows older than the server's own 7-day retention
//               are swept (SYNC.md §4's design note, the "age out" option);
//      state    on the FINAL page (next_cursor null) the scope's watermark
//               (cursor = the pull's server_time) lands IN THIS transaction —
//               SYNC.md §3's "store server_time as the new watermark only
//               after the whole page set is applied".
//
// The outbox seam (the §8.4 rule) is checked at apply time, in the same
// transaction: the dirty map is read from the outbox INSIDE the tx, so the
// "row has an unsynced outbox entry" verdict is consistent with the writes
// it governs. A standing outbox row in ANY state (pending / inflight /
// dead) counts as unsynced work — a dead row is exactly as un-landed as a
// pending one, and Retry can revive it at any time.
//
// Rows arrive as map[string]any (the wire JSON decoded); unknown keys are
// ignored ("clients ignore unknown keys", SYNC.md §6) and every applied
// column comes from a compile-time allow-list — the same lists the drift
// gate pins to the server's delta-collections.ts.

import (
        "context"
        "database/sql"
        "encoding/json"
        "fmt"
        "strconv"
        "strings"
)

// jsonUnmarshalString is json.Unmarshal over a string payload (the local
// one-line form the overlay/payload readers share).
func jsonUnmarshalString(payload string, v any) error {
        return json.Unmarshal([]byte(payload), v)
}

// DeltaTombstone is one wire tombstone: "row <entity_id> left table
// <entity> at <deleted_at>" (SYNC.md §1).
type DeltaTombstone struct {
        Entity    string `json:"entity"`
        EntityID  string `json:"entity_id"`
        DeletedAt string `json:"deleted_at"`
}

// DeltaPage is one decoded page of upserts + tombstones (server_time and
// the cursor are the engine's bookkeeping, not the store's).
type DeltaPage struct {
        Upserts    map[string][]map[string]any `json:"upserts"`
        Tombstones []DeltaTombstone            `json:"tombstones"`
}

// DeltaApplyResult reports what one page's apply did (the Sync sheet's and
// the round's counts ride these).
type DeltaApplyResult struct {
        Upserted        int      // delta rows upserted (incl. rebased ones)
        SetsReplaced    int      // whole-table sets replaced
        SetRows         int      // rows carried by those sets
        Deleted         int      // rows removed by tombstones (hard deletes)
        Tombstones      int      // tombstones applied (incl. no-op belt rows)
        SkippedDirty    int      // rows kept local (an unsynced outbox entry owns them)
        Conflicts       []string // "entity id" — delete-vs-edit rows now in conflicts
        ChangedOnServer []string // "entity id" — locally-dirty items the server moved past their base
        TrashAgedOut    int      // local trash rows swept by the 7-day retention
}

// ---------------------------------------------------------------------------
// The served column allow-lists (delta-collections.ts — the drift gate's
// contract; TestDeltaColumnListsPinsServedContract walks these against the
// source tree).
// ---------------------------------------------------------------------------

// deltaUpsertOrder is the parent-first apply order for the delta
// collections (SYNC.md §2's tables; parents before children because the
// v4-era kanban tables kept their FKs — strategies reference projects,
// sprints reference strategies).
var deltaUpsertOrder = []string{"projects", "strategies", "sprints", "dev_tasks",
        "sadhana_tasks", "quick_notes", "note_folders", "vault_notes",
        // M13 (the clients round's desktop half): the `clients` scope's two delta
        // collections ride LAST — parent-first holds (the family references
        // projects alone, and projects walks first), and the v9-era mirror
        // tables carry no FKs so the order is belt, not constraint.
        "tasks", "payments",
        // M16 (the reports round's desktop half): the `reports` scope's two delta
        // collections ride LAST-LAST — the same belt (both tables reference
        // projects alone, no FKs in the mirror), and the append order mirrors
        // the server's own scope append (decision 149b: `reports` appended after
        // `clients`; the family never reorders the pre-M16 prefix).
        "hurdles", "backlog_docs",
        // M17 (the canvas round's desktop half): the `canvas` scope's ONE
        // delta collection rides LAST-LAST-LAST — the same belt (a standalone
        // table, no FKs, user_id direct-scoped), and the append order mirrors
        // the server's own scope append (decision 149b: `canvas` appended
        // after `reports`; the family never reorders the pre-M17 prefix).
        "canvas_elements",
        // M22 (the mirror-v12 round's desktop half): the `detail` scope's
        // THREE delta collections ride LAST-LAST-LAST-LAST — the same belt
        // (links + project_history_log reference projects alone, no FKs in
        // the mirror; screenshots is the EXISTING kanban whole-set table —
        // its delta upsert is the dual-serve finding's other half), and the
        // append order mirrors the server's own scope append (decision
        // 149b: `detail` appended after `canvas`; the family never reorders
        // the pre-M22 prefix).
        "links", "screenshots", "project_history_log"}

// deltaColumns pins each delta collection's served column set.
var deltaColumns = map[string][]string{
        "projects": {"id", "user_id", "title", "description", "type", "status", "sort_order",
                "latest_note", "progress_percent", "archived_state", "client_name", "due_date",
                "reminders_enabled", "folder_id", "logo_path", "cover_shot_id", "pinned_at",
                "created_at", "updated_at", "deleted_at"},
        "dev_tasks": {"id", "project_id", "title", "status", "priority", "category_id",
                "sprint_id", "sort_order", "created_at", "done_at", "start_at", "end_at",
                "search_tags", "updated_at", "due_at", "due_origin_at"},
        "sprints": {"id", "project_id", "name", "started_at", "ended_at", "created_at",
                "is_draft", "version", "description", "status", "emoji", "due_at",
                "due_origin_at", "updated_at", "strategy_id"},
        "strategies": {"id", "project_id", "name", "description", "priority", "status",
                "emoji", "sort_order", "created_at", "updated_at"},
        "sadhana_tasks": {"id", "user_id", "quadrant", "title", "emoji", "fuzzy",
                "due_date", "due_time", "done", "deleted_at", "pinned", "cleared_at",
                "position", "progress", "note", "recurring", "recur_type", "recur_config",
                "recur_last", "created_at", "updated_at"},
        "quick_notes": {"id", "user_id", "kind", "title", "content", "deleted_at",
                "created_at", "updated_at", "project_id", "sort_order", "color", "note_date",
                "sticky", "done"},
        "note_folders": {"id", "user_id", "parent_id", "name", "sort_order",
                "created_at", "updated_at", "icon"},
        "vault_notes": {"id", "user_id", "folder_id", "title", "content", "tags",
                "starred", "deleted_at", "created_at", "updated_at", "icon", "sort_order"},
        // M13 — the `clients` scope's two delta collections (delta-collections.ts's
        // explicit allow-lists verbatim; no user_id — the rows scope through the
        // projects JOIN server-side, the dev_tasks precedent; no deleted_at — the
        // family is hard-DELETE-only, its tombstones ride module.ts's seams).
        "tasks": {"id", "project_id", "title", "done", "due_date",
                "created_at", "completed_at", "updated_at"},
        "payments": {"id", "project_id", "label", "amount", "currency",
                "status", "paid_at", "created_at", "updated_at"},
        // M16 — the `reports` scope's two delta collections (the same allow-list
        // law; hurdles' updated_at is 0077's stamp [nullable — the honest
        // window], backlog_docs' is 0033's own [NOT NULL — born stamped]).
        "hurdles": {"id", "project_id", "text", "status", "sort_order",
                "created_at", "solved_at", "updated_at"},
        "backlog_docs": {"id", "project_id", "title", "content",
                "created_at", "updated_at"},
        // M17 — the `canvas` scope's one delta collection (the 19-field
        // allow-list verbatim; user_id SERVED — the direct-scoping quick_notes
        // precedent; deleted is the 0/1 flag — a soft delete is visible row
        // state, the mirror keeps the row until the sweep's canvas_element
        // tombstone arrives).
        "canvas_elements": {"id", "user_id", "type", "x", "y", "width", "height",
                "color", "content", "font_size", "text_align", "promoted_project_id",
                "z_index", "deleted", "locked", "angle", "board", "created_at",
                "updated_at"},
        // M22 — the `detail` scope's three delta collections (delta-
        // collections.ts's explicit allow-lists verbatim; no user_id — the
        // rows scope through the projects JOIN server-side, the hurdles/
        // backlog_docs precedent; no deleted_at — the family is hard-DELETE-
        // only, links' one explicit delete writes its own 'link' tombstone
        // [M21's seam], the two screenshot deletes already tombstone the
        // S25-era entity, history never deletes [the cascade rides the
        // project tombstone]). screenshots' order here is the DETAIL delta's
        // own serve order — the same column set the kanban whole set serves,
        // order apart; the wholeSet registry's pinned cols carry the whole
        // serve's own order + the same stamp key at the tail (the dual-serve
        // finding's LWW agreement).
        "links": {"id", "project_id", "label", "url", "created_at", "updated_at"},
        "screenshots": {"id", "project_id", "github_path", "mime_type", "caption",
                "resolved", "task_id", "bytes", "filename", "created_at", "updated_at"},
        // history's updated_at is the WIRE ALIAS (h.created_at AS updated_at —
        // the born-stamped append-only family's watermark, the M17 canvas
        // class); the mirror stores it as its own column so the row's local
        // stamp reads exactly what the wire serves.
        "project_history_log": {"id", "project_id", "note", "actor", "created_at",
                "updated_at"},
}

// deltaTableFamily maps the served collection name to the outbox entity
// family that addresses the same rows (decision 54's vocabulary: dev_tasks
// rows are addressed by "devtask.*" ops, projects by "project.*", …).
var deltaTableFamily = map[string]string{
        "projects": "project", "dev_tasks": "devtask", "sprints": "sprint",
        "strategies": "strategy", "sadhana_tasks": "sadhana_task",
        "quick_notes": "quick_note", "note_folders": "note_folder",
        "vault_notes": "vault_note",
        // M13: the clients family's outbox vocabulary — rung 3's Lane B write
        // families MUST spell themselves "task"/"payment" (the tombstone kinds'
        // own names, tombstoneFamily below); until then no op family exists and
        // the dirty seam reads these rows clean.
        "tasks": "task", "payments": "payment",
        // M16: the reports family's tombstone kinds reserved the same way
        // ('hurdle' + 'backlog_doc', tombstoneFamily below). No outbox family
        // writes them this round (the reports round is READ-tier — the page's
        // Lane B arms; the write families are a future rung), so the dirty
        // seam reads these rows clean today.
        "hurdles": "hurdle", "backlog_docs": "backlog_doc",
        // M17: the canvas family's outbox vocabulary — the sync write family's
        // ops spell themselves "canvas_element" (the tombstone kind's own
        // name, tombstoneFamily below; the M15 clients-write precedent). The
        // document-table conflict model: the Lane B sync arm's per-element op
        // carries verb "sync" (never "patch"), so the delta apply's dirty
        // seam keeps the LOCAL row (the LWW truth — the client-supplied
        // updated_at is the whole contract) until the drain ships it; the
        // server's own LWW merges, the next pull re-serves the winner.
        "canvas_elements": "canvas_element",
        // M22: the detail family's outbox vocabularies — links' offline
        // writes spell themselves "link" (the tombstone kind's own name,
        // tombstoneFamily below — the M22 write family's spelling) and
        // screenshots' are the S25-era "screenshot" spelling (the standing
        // wholeSingletonFamily mapping — the caption/resolved/pin/delete
        // arms the M18 gallery round already records). project_history_log
        // has NO outbox family by design: the table is INSERT-only at every
        // site (append-only journal — the writes that would queue are the
        // links/screenshot arms alone), so the dirty seam reads its rows
        // clean forever.
        "links": "link", "screenshots": "screenshot", "project_history_log": "project_history",
}

// deltaPK is each upsert table's conflict key (single-column ids everywhere).
var deltaPK = map[string]string{
        "projects": "id", "dev_tasks": "id", "sprints": "id", "strategies": "id",
        "sadhana_tasks": "id", "quick_notes": "id", "note_folders": "id",
        "vault_notes": "id", "tasks": "id", "payments": "id",
        "hurdles": "id", "backlog_docs": "id",
        "canvas_elements": "id",
        "links": "id", "screenshots": "id", "project_history_log": "id",
}

// wholeSets is the whole-table family registry (SYNC.md §2) with each
// family's preserve rule expressed over the dirty map:
//
//      singleton tables (tags, categories, screenshots, project_archives,
//        spark_folders): preserve the local row whose id a queued op of the
//        family addresses (entity_id == id, or the composite's tail for the
//        archive family's "projectId:archiveId" convention);
//      project_categories: preserve EVERY row of a project that has a queued
//        "project.categor*" op (the set/add verbs restating that project's
//        set — entity_id == the project for .set, payload.project_id for the
//        per-project add);
//      dev_task_tags / dev_task_deps: preserve the link rows whose composite
//        key a queued "devtask.tag"/"devtask.dep" op addresses (decision 54's
//        "taskId:tagId" / "blockedId:blockerId" composites);
//      the todo/notes whole families (sadhana_*, quadrant names, the marker):
//        plain replace — their offline write verbs are S19+ families; the
//        generic seam switches on the moment those families exist.
type wholeSet struct {
        table string   // the mirror table
        cols  []string // the served column set (pinned)
        pk    []string // the conflict key columns
        scope string   // the scope whose first page carries the set
}

var wholeSets = []wholeSet{
        {table: "tags", cols: []string{"id", "user_id", "name", "color", "usage_count", "created_at"}, pk: []string{"id"}, scope: "kanban"},
        {table: "categories", cols: []string{"id", "user_id", "name", "color_fill", "color_text", "is_archived", "created_at"}, pk: []string{"id"}, scope: "kanban"},
        {table: "project_categories", cols: []string{"project_id", "category_id"}, pk: []string{"project_id", "category_id"}, scope: "kanban"},
        {table: "project_tags", cols: []string{"project_id", "tag_id"}, pk: []string{"project_id", "tag_id"}, scope: "kanban"},
        {table: "dev_task_tags", cols: []string{"task_id", "tag_id"}, pk: []string{"task_id", "tag_id"}, scope: "kanban"},
        {table: "dev_task_deps", cols: []string{"blocker_task_id", "blocked_task_id", "created_at"}, pk: []string{"blocker_task_id", "blocked_task_id"}, scope: "kanban"},
        {table: "project_archives", cols: []string{"id", "project_id", "title", "status", "priority", "category_id", "sprint_id", "done_at", "original_created_at", "archived_at", "tags", "sprint_name_snapshot"}, pk: []string{"id"}, scope: "kanban"},
        {table: "screenshots", cols: []string{"id", "project_id", "github_path", "mime_type", "caption", "created_at", "resolved", "task_id", "bytes", "filename", "updated_at"}, pk: []string{"id"}, scope: "kanban"}, // M22: the whole set's pinned cols gain the updated_at key (the dual-serve finding — the kanban whole refresh and the detail delta agree on the row's LWW key)
        {table: "sadhana_tags", cols: []string{"task_id", "tag"}, pk: []string{"task_id", "tag"}, scope: "todo"},
        {table: "sadhana_updates", cols: []string{"id", "task_id", "text", "created_at"}, pk: []string{"id"}, scope: "todo"},
        {table: "sadhana_recur_history", cols: []string{"id", "task_id", "completed_on", "created_at"}, pk: []string{"id"}, scope: "todo"},
        {table: "sadhana_quadrant_names", cols: []string{"user_id", "quadrant", "name", "subtitle", "icon_id", "accent_color"}, pk: []string{"user_id", "quadrant"}, scope: "todo"},
        {table: "sync_state_markers", cols: []string{"marker", "updated_at", "quadrant_order"}, pk: []string{"marker"}, scope: "todo"},
        {table: "spark_folders", cols: []string{"id", "user_id", "name", "sort_order", "created_at", "icon", "color_fill", "color_text", "banner_path"}, pk: []string{"id"}, scope: "ideas"},
}

// wholeSingletonFamily names the singleton whole tables whose rows an outbox
// family addresses by id (the preserve seam).
var wholeSingletonFamily = map[string]string{
        "tags": "tag", "categories": "category", "screenshots": "screenshot",
        "project_archives": "archive", "spark_folders": "spark_folder",
}

// The S16 verb classes for the whole-set seam (the S14 risk note: "the
// precise per-op cancelation when a write lands is the S16 write path's own
// job"). A whole-set replace used to PRESERVE only — but a queued op whose
// local truth is a row's ABSENCE must also cancel the served set's copy, or
// every pull between enqueue and drain resurrects what the user deleted.
var (
        // liveVerbs: the op leaves the row present locally — the local copy
        // stands until the op drains (the original preserve).
        liveVerbs = map[string]bool{"create": true, "patch": true, "add": true,
                "set": true, "start": true, "pause": true, "resume": true,
                "finish": true, "reopen": true, "revive": true, "restore-project": true}
        // goneVerbs: the op's local truth is the row's absence — the served row
        // must NOT land (the cancelation).
        goneVerbs = map[string]bool{"delete": true, "merge": true, "remove": true, "restore": true}
)

// ---------------------------------------------------------------------------
// The dirty map — the outbox read inside the apply transaction.
// ---------------------------------------------------------------------------

// dirtyEntry is one queued op that owns a mirrored row's local truth.
type dirtyEntry struct {
        family  string  // the entity family ("devtask", "devtask.tag", …)
        verb    string  // the op's verb ("create", "patch", "delete", …)
        id      string  // entity_id verbatim
        payload string  // the request body (patches overlay this)
        base    *string // base_updated_at (nil = unknown)
}

// dirtyMap reads every standing outbox row (pending / inflight / dead — all
// of it is un-landed work) keyed family → entity_id → entry. Reading inside
// the apply transaction is the §8.4 seam: the "row has an unsynced outbox
// entry" verdict cannot race the enqueue path (writeMu serializes both).
func dirtyMap(ctx context.Context, tx *sql.Tx) (map[string]map[string]dirtyEntry, error) {
        rows, err := tx.QueryContext(ctx,
                `SELECT entity, entity_id, payload, base_updated_at FROM outbox`)
        if err != nil {
                return nil, fmt.Errorf("store: delta apply: read outbox: %w", err)
        }
        defer rows.Close()
        out := map[string]map[string]dirtyEntry{}
        for rows.Next() {
                var entity, entityID, payload string
                var base sql.NullString
                if err := rows.Scan(&entity, &entityID, &payload, &base); err != nil {
                        return nil, fmt.Errorf("store: delta apply: scan outbox: %w", err)
                }
                family, verb, _ := splitEntity(entity)
                if family == "" || entityID == "" {
                        continue
                }
                if out[family] == nil {
                        out[family] = map[string]dirtyEntry{}
                }
                var basePtr *string
                if base.Valid {
                        basePtr = &base.String
                }
                // Last op for an address wins the map slot — FIFO order means the
                // newest op is the one whose local truth the row holds.
                out[family][entityID] = dirtyEntry{family: family, verb: verb, id: entityID, payload: payload, base: basePtr}
        }
        return out, rows.Err()
}

// bindVal normalizes a JSON-decoded value for binding: bools → 0/1 (SQLite
// has no boolean), integral floats → int64 (encoding/json decodes every
// JSON number as float64), everything else passes through.
func bindVal(v any) any {
        switch t := v.(type) {
        case bool:
                if t {
                        return int64(1)
                }
                return int64(0)
        case float64:
                if t == float64(int64(t)) {
                        return int64(t)
                }
                return t
        default:
                return v
        }
}

// upsertRowTx writes one row into table over cols with an ON CONFLICT(pk)
// DO UPDATE over the same cols (idempotent, spec §8.2.4). Missing keys bind
// NULL. col lists are compile-time slices — never caller strings.
func upsertRowTx(ctx context.Context, tx *sql.Tx, table string, cols []string, pk string, row map[string]any) error {
        placeholders := make([]string, len(cols))
        sets := make([]string, len(cols))
        args := make([]any, len(cols))
        for i, c := range cols {
                placeholders[i] = "?"
                sets[i] = c + " = excluded." + c
                args[i] = bindVal(row[c])
        }
        q := fmt.Sprintf(`INSERT INTO %s (%s) VALUES (%s) ON CONFLICT(%s) DO UPDATE SET %s`,
                table, strings.Join(cols, ", "), strings.Join(placeholders, ", "), pk, strings.Join(sets, ", "))
        if _, err := tx.ExecContext(ctx, q, args...); err != nil {
                return fmt.Errorf("store: delta apply: upsert %s: %w", table, err)
        }
        return nil
}

// insertSetRowTx inserts one whole-set row with ON CONFLICT DO NOTHING (a
// preserved local row is never clobbered by the served set).
func insertSetRowTx(ctx context.Context, tx *sql.Tx, table string, cols, pk []string, row map[string]any) error {
        placeholders := make([]string, len(cols))
        args := make([]any, len(cols))
        for i, c := range cols {
                placeholders[i] = "?"
                args[i] = bindVal(row[c])
        }
        q := fmt.Sprintf(`INSERT INTO %s (%s) VALUES (%s) ON CONFLICT(%s) DO NOTHING`,
                table, strings.Join(cols, ", "), strings.Join(placeholders, ", "), strings.Join(pk, ", "))
        if _, err := tx.ExecContext(ctx, q, args...); err != nil {
                return fmt.Errorf("store: delta apply: set row %s: %w", table, err)
        }
        return nil
}

// overlayPatchTx re-applies a queued patch payload onto the fresh row just
// upserted (the §8.4 rebase: "re-apply the local patch on top of the fresh
// row"). Only keys naming real columns of the table apply — the payload is
// the API body, which shares the mirror's column vocabulary; unknown keys
// were already stripped by the API's own validators.
func overlayPatchTx(ctx context.Context, tx *sql.Tx, table, pk string, cols []string, id, payload string) error {
        if payload == "" {
                return nil
        }
        var body map[string]any
        if err := jsonUnmarshalString(payload, &body); err != nil {
                return nil // a non-object payload overlays nothing (never data loss)
        }
        known := map[string]bool{}
        for _, c := range cols {
                known[c] = true
        }
        var sets []string
        var args []any
        for k, v := range body {
                if !known[k] || k == pk {
                        continue
                }
                sets = append(sets, k+" = ?")
                args = append(args, bindVal(v))
        }
        if len(sets) == 0 {
                return nil
        }
        args = append(args, id)
        q := fmt.Sprintf(`UPDATE %s SET %s WHERE %s = ?`, table, strings.Join(sets, ", "), pk)
        if _, err := tx.ExecContext(ctx, q, args...); err != nil {
                return fmt.Errorf("store: delta apply: rebase %s %s: %w", table, id, err)
        }
        return nil
}

// ---------------------------------------------------------------------------
// ApplyDeltaPage — one page, one transaction.
// ---------------------------------------------------------------------------

// ApplyDeltaPage lands one page of a pull (SYNC.md §3 step 2). final marks
// the last page (next_cursor null): only then does the scope's watermark
// advance — in the SAME transaction, so an applied page set and its cursor
// commit together or not at all. Any error aborts the whole page (pages are
// idempotent; the next pull re-fetches from the unchanged watermark).
func (s *Store) ApplyDeltaPage(ctx context.Context, scope, serverTime string, page DeltaPage, final bool) (*DeltaApplyResult, error) {
        s.writeMu.Lock()
        defer s.writeMu.Unlock()
        tx, err := s.db.BeginTx(ctx, nil)
        if err != nil {
                return nil, err
        }
        defer tx.Rollback() // no-op after a successful Commit

        // Same-page FK ordering belt: sprints reference strategies that can ride
        // the same page later in the walk. Deferred checks move every violation
        // to COMMIT, by which time the parent row exists. REAL violations (rows
        // whose parent is genuinely absent) still fail loudly.
        if _, err := tx.ExecContext(ctx, `PRAGMA defer_foreign_keys = ON`); err != nil {
                return nil, fmt.Errorf("store: delta apply: defer fk: %w", err)
        }

        dirty, err := dirtyMap(ctx, tx)
        if err != nil {
                return nil, err
        }
        rules := buildSetRules(dirty) // the S16 verb-aware seam rules (one walk)

        res := &DeltaApplyResult{}

        // --- the delta upserts, parent-first ---------------------------------
        rowFreshness := map[string]map[string]string{}
        for _, table := range deltaUpsertOrder {
                rows := page.Upserts[table]
                if len(rows) == 0 {
                        continue
                }
                if rowFreshness[table] == nil {
                        rowFreshness[table] = map[string]string{}
                }
                cols := deltaColumns[table]
                pk := deltaPK[table]
                family := deltaTableFamily[table]
                for _, row := range rows {
                        id, _ := row["id"].(string)
                        if id == "" {
                                continue
                        }
                        updated, _ := row["updated_at"].(string)
                        rowFreshness[table][id] = updated
                        if entry, ok := dirty[family][id]; ok {
                                // M17 (the canvas round's document-table conflict model —
                                // the LWW verdict arm): a queued canvas_element.sync op
                                // carries the LOCAL truth's own moment as its base (the
                                // element's client-supplied updated_at — the LWW
                                // contract's whole key, the same clock the server
                                // compares). When the served row has already moved PAST
                                // that moment, the server holds a newer truth: the queued
                                // full-state op can never matter (the server's own LWW
                                // would reject it) — the honest verdict is the one the
                                // web's own long-offline flush suffers: the local edit
                                // lost LWW. Apply the server row, drop the moot op, and
                                // name it ChangedOnServer (the informational class — the
                                // verdict is deterministic, nothing needs the user's
                                // attention). Otherwise the generic skip arm below keeps
                                // the LOCAL row: the drain ships it, the server's LWW
                                // accepts it, the next pull re-serves the winner.
                                if family == "canvas_element" && entry.base != nil && updated != "" && updated > *entry.base {
                                        if err := upsertRowTx(ctx, tx, table, cols, pk, row); err != nil {
                                                return nil, err
                                        }
                                        if _, derr := tx.ExecContext(ctx,
                                                `DELETE FROM outbox WHERE entity LIKE ? AND entity_id = ?`, family+".%", id); derr != nil {
                                                return nil, fmt.Errorf("store: delta apply: drop moot canvas op %s: %w", id, derr)
                                        }
                                        res.Upserted++
                                        res.ChangedOnServer = append(res.ChangedOnServer, entityLabel(table, id))
                                        continue
                                }
                                // §8.4: never overwrite a row with an unsynced outbox entry
                                // without the conflict rules. A patch whose base is known and
                                // whose server updated_at moved PAST the base rebases (apply
                                // fresh + overlay the patch + flag "changed on server");
                                // everything else (no base, an older server row, a create, a
                                // verb op) keeps the LOCAL row — the drain lands the op and
                                // the next pull reconciles.
                                rebase := false
                                if entry.verb == "patch" && entry.base != nil && updated != "" && updated > *entry.base {
                                        rebase = true
                                }
                                if !rebase {
                                        res.SkippedDirty++
                                        continue
                                }
                                if err := upsertRowTx(ctx, tx, table, cols, pk, row); err != nil {
                                        return nil, err
                                }
                                if err := overlayPatchTx(ctx, tx, table, pk, cols, id, entry.payload); err != nil {
                                        return nil, err
                                }
                                res.Upserted++
                                res.ChangedOnServer = append(res.ChangedOnServer, entityLabel(table, id))
                                continue
                        }
                        // The S16 reorder overlay (pre-capture): a project with a queued
                        // reorder restates that list's WHOLE order — the local sort_order
                        // is the newer truth, so the fresh row's other fields land but the
                        // local order stands (the rebase spirit, scoped to the one column
                        // the queued op owns; both the plain upsert and the rebase path
                        // below re-apply the held order).
                        var heldSort *int64
                        var heldPos *int64
                        if table == "dev_tasks" {
                                if proj, _ := row["project_id"].(string); proj != "" && rules.reorderProjs[proj] {
                                        var held int64
                                        if err := tx.QueryRowContext(ctx,
                                                `SELECT sort_order FROM dev_tasks WHERE id = ?`, id).Scan(&held); err == nil {
                                                heldSort = &held
                                        }
                                }
                        }
                        // The S20 sadhana twins of the two overlays above: a queued
                        // sadhana_archive.clear owns the cleared tasks' ABSENCE (a served
                        // cleared_at row is a purge the user already performed locally —
                        // it must not resurrect), and a queued sadhana_task.reorder owns
                        // the quadrant's positions (heldPos — the dev_tasks grammar).
                        if table == "sadhana_tasks" {
                                if rules.archiveClear {
                                        if cleared, _ := row["cleared_at"].(string); cleared != "" {
                                                res.SkippedDirty++
                                                continue
                                        }
                                }
                                if q, ok := row["quadrant"].(float64); ok && rules.reorderQuadrants[strconv.FormatInt(int64(q), 10)] {
                                        var held int64
                                        if err := tx.QueryRowContext(ctx,
                                                `SELECT position FROM sadhana_tasks WHERE id = ?`, id).Scan(&held); err == nil {
                                                heldPos = &held
                                        }
                                }
                        }
                        if err := upsertRowTx(ctx, tx, table, cols, pk, row); err != nil {
                                return nil, err
                        }
                        res.Upserted++
                        if heldSort != nil {
                                if _, err := tx.ExecContext(ctx,
                                        `UPDATE dev_tasks SET sort_order = ? WHERE id = ?`, *heldSort, id); err != nil {
                                        return nil, fmt.Errorf("store: delta apply: reorder overlay: %w", err)
                                }
                        }
                        if heldPos != nil {
                                if _, err := tx.ExecContext(ctx,
                                        `UPDATE sadhana_tasks SET position = ? WHERE id = ?`, *heldPos, id); err != nil {
                                        return nil, fmt.Errorf("store: delta apply: sadhana reorder overlay: %w", err)
                                }
                        }
                        if table == "dev_tasks" {
                                // The mirror-only effective-deadline triple is derived data
                                // the delta never serves; a task row that just moved has
                                // inputs that moved, so the stale computed values clear to
                                // NULL (the honest "not known locally" — a board pull
                                // re-populates them; the Lane B read side (S15) re-derives).
                                if _, err := tx.ExecContext(ctx,
                                        `UPDATE dev_tasks SET effective_due_at = NULL, effective_due_source = NULL, effective_due_origin_at = NULL
                                         WHERE id = ?`, id); err != nil {
                                        return nil, fmt.Errorf("store: delta apply: clear effective deadlines: %w", err)
                                }
                        }
                }
        }

        // --- the whole-set replaces -------------------------------------------
        for _, set := range wholeSets {
                if set.scope != scope {
                        continue
                }
                rows, ok := page.Upserts[set.table]
                if !ok {
                        continue // absent = the scope's page never carries it (a served [] still replaces)
                }
                if err := replaceWholeSetTx(ctx, tx, set, rows, dirty); err != nil {
                        return nil, err
                }
                res.SetsReplaced++
                res.SetRows += len(rows)
        }

        // --- the tombstones ----------------------------------------------------
        tombstones, deleted, conflicts, err := applyTombstonesTx(ctx, tx, page.Tombstones, rowFreshness, dirty)
        if err != nil {
                return nil, err
        }
        res.Tombstones = tombstones
        res.Deleted = deleted
        res.Conflicts = conflicts

        // --- local trash aging (the 7-day retention, SYNC.md §4's "age out") --
        aged, err := ageTrashTx(ctx, tx)
        if err != nil {
                return nil, err
        }
        res.TrashAgedOut = aged

        // --- the watermark: ONLY on the final page, in THIS transaction --------
        if final {
                if _, err := tx.ExecContext(ctx,
                        `INSERT INTO sync_state (scope, cursor, last_server_time, last_success_at)
                         VALUES (?, ?, ?, ?)
                         ON CONFLICT(scope) DO UPDATE SET cursor = excluded.cursor,
                           last_server_time = excluded.last_server_time,
                           last_success_at = excluded.last_success_at`,
                        scope, serverTime, serverTime, nowISO()); err != nil {
                        return nil, fmt.Errorf("store: delta apply: watermark %s: %w", scope, err)
                }
        }

        if err := tx.Commit(); err != nil {
                return nil, fmt.Errorf("store: delta apply: commit: %w", err)
        }
        return res, nil
}

// entityLabel renders "entity id" for the result lists (the sheet quotes them).
func entityLabel(table, id string) string {
        return table + " " + id
}

// SetSyncStateETag records the page-1 validator for a scope (the engine,
// after a completed pull, so the NEXT cadence poll revalidates cheaply —
// SYNC.md §3's ETag note). A targeted UPDATE: the cursor is the apply's to
// write, never this one's.
func (s *Store) SetSyncStateETag(ctx context.Context, scope, etag string) error {
        s.writeMu.Lock()
        defer s.writeMu.Unlock()
        if _, err := s.db.ExecContext(ctx,
                `UPDATE sync_state SET last_etag = ? WHERE scope = ?`, etag, scope); err != nil {
                return fmt.Errorf("store: set sync state etag %s: %w", scope, err)
        }
        return nil
}

// CountRows is the Sync sheet's per-area counter (SELECT COUNT(*), always
// cheap in SQLite).
func (s *Store) CountRows(ctx context.Context, table string) (int64, error) {
        var n int64
        if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM `+table).Scan(&n); err != nil {
                return 0, fmt.Errorf("store: count %s: %w", table, err)
        }
        return n, nil
}

// ---------------------------------------------------------------------------
// The whole-set replace with the preserve rules (the §8.4 seam for sets).
// ---------------------------------------------------------------------------

// setRules is the S16 verb-aware whole-set seam: per-table keep and exclude
// lists computed from the dirty map once per apply.
//
//      keepIDs / excludeIDs        singleton rows by id (live verbs keep the
//                                   local copy; gone verbs cancel the served one)
//      keepProjects                project-scoped keeps (project_categories'
//                                   set/add verbs; project_archives' queued
//                                   archive-done sweeps)
//      keepPairs / excludePairs    composite link keys ("taskId:tagId" —
//                                   removes cancel; the project.tag family keeps)
//      keepTasks                   task-scoped keeps (the tag/dep ADD verbs'
//                                   bare task ids; creates/patches whose payload
//                                   carries a tags array — the replace-set rides
//                                   the op, so the task's local link set stands)
//      keepTagIDs                  merge targets (the retargeted links stand)
type setRules struct {
        keepIDs      []string
        excludeIDs   []string
        keepProjects []string
        keepPairs    []string
        excludePairs []string
        keepTasks    []string
        keepTagIDs   []string
        tagGoneIDs   []string // the tags a queued delete/merge removes (the sweep's removal set)
        reorderProjs map[string]bool

        // The S20 To-do family's rules (the seam's own note at wholeSets: "their
        // offline write verbs are S19+ families; the generic seam switches on the
        // moment those families exist" — this is that moment).
        keepSdTasks             []string // tasks whose local sadhana_tags a queued create/quickadd owns (the payload's tags)
        keepSdHistoryTasks      []string // tasks whose local recur-history a queued complete owns
        excludeSdHistoryTasks   []string // tasks whose SERVED history a queued recur.clear must not resurrect
        keepQuadrants           []string // quadrant numbers whose local names row a queued quadrant.patch owns
        excludeQuadrants        []string // quadrant numbers whose served names row a queued reset must not land
        keepMarker              bool     // a queued quadrant reorder owns the marker row (the local order)
        reorderQuadrants        map[string]bool // quadrants whose local task positions a queued task reorder owns
        archiveClear            bool     // a queued archive purge owns the cleared tasks' absence
}

// buildSetRules walks the dirty map once, classifying every standing op by
// verb (the liveVerbs/goneVerbs tables) into the per-table rule lists.
func buildSetRules(dirty map[string]map[string]dirtyEntry) setRules {
        var r setRules
        r.reorderProjs = map[string]bool{}
        r.reorderQuadrants = map[string]bool{}
        for family, byID := range dirty {
                for id, e := range byID {
                        live := liveVerbs[e.verb]
                        gone := goneVerbs[e.verb]
                        switch family {
                        case "tag":
                                // The singleton keep/cancel — plus the tag family's two
                                // link-level side rules: a MERGE's target owns the
                                // retargeted links (keepTagIDs — the dirty map keys by
                                // FAMILY, and tag.merge splits to family "tag", verb
                                // "merge"), and every gone tag (a delete or a merge
                                // source) joins the sweep's removal set (its served links
                                // are removals, never placeholders).
                                if live {
                                        r.keepIDs = append(r.keepIDs, id)
                                }
                                if gone {
                                        r.excludeIDs = append(r.excludeIDs, id)
                                        r.tagGoneIDs = append(r.tagGoneIDs, id)
                                        if e.verb == "merge" {
                                                if into, ok := payloadKey(e.payload, "into"); ok {
                                                        r.keepTagIDs = append(r.keepTagIDs, into)
                                                }
                                        }
                                }
                        case "category", "screenshot", "spark_folder", "archive":
                                // The other singleton families: keep the local row a live
                                // op owns; cancel the served row a gone op deletes.
                                // Singleton families: keep the local row a live op owns;
                                // cancel the served row a gone op deletes/merges away.
                                if live {
                                        r.keepIDs = append(r.keepIDs, id)
                                        if i := strings.IndexByte(id, ':'); i > 0 {
                                                r.keepIDs = append(r.keepIDs, id[i+1:]) // the archive family's composite tail
                                        }
                                }
                                if gone {
                                        r.excludeIDs = append(r.excludeIDs, id)
                                        if i := strings.IndexByte(id, ':'); i > 0 {
                                                r.excludeIDs = append(r.excludeIDs, id[i+1:])
                                        }
                                }
                        case "project.categories", "project.category":
                                // A queued set/add for project P owns P's whole local set.
                                if live {
                                        r.keepProjects = append(r.keepProjects, id)
                                        if pid, ok := payloadKey(e.payload, "project_id"); ok {
                                                r.keepProjects = append(r.keepProjects, pid)
                                        }
                                }
                        case "project.tag":
                                if live && strings.Contains(id, ":") {
                                        r.keepPairs = append(r.keepPairs, id)
                                }
                        case "devtask.tag":
                                // The real vocabulary (the S13 route table): tag.ADD carries
                                // the BARE task id (the payload drains find-or-create by
                                // name); tag.REMOVE carries the "taskId:tagId" composite.
                                if live && !strings.Contains(id, ":") {
                                        r.keepTasks = append(r.keepTasks, id)
                                }
                                if gone && strings.Contains(id, ":") {
                                        r.excludePairs = append(r.excludePairs, id)
                                }
                        case "devtask.dep":
                                if live && !strings.Contains(id, ":") {
                                        r.keepTasks = append(r.keepTasks, id)
                                }
                                if gone && strings.Contains(id, ":") {
                                        r.excludePairs = append(r.excludePairs, id)
                                }
                        case "devtask":
                                switch e.verb {
                                case "create", "patch":
                                        // A create/patch whose payload carries a tags array
                                        // rides the replace-set server-side — the task's local
                                        // link set is the truth until the op drains.
                                        if _, ok := payloadKey(e.payload, "tags"); ok {
                                                r.keepTasks = append(r.keepTasks, id)
                                        }
                                case "archive-done":
                                        // The queued sweep owns the project's new archive rows
                                        // (the served set predates the move).
                                        r.keepProjects = append(r.keepProjects, id)
                                case "reorder":
                                        r.reorderProjs[id] = true
                                }

                        // ---- the S20 To-do families ----
                        case "sadhana_task":
                                switch e.verb {
                                case "create", "quickadd":
                                        // The create's payload carries the task's whole tag set
                                        // (create-only — patchTaskSchema has no tags) — the
                                        // local sadhana_tags rows of the task stand.
                                        if _, ok := payloadKey(e.payload, "tags"); ok {
                                                r.keepSdTasks = append(r.keepSdTasks, id)
                                        }
                                case "complete":
                                        // The queued complete wrote a local recur-history row —
                                        // the served set predates the completion.
                                        r.keepSdHistoryTasks = append(r.keepSdHistoryTasks, id)
                                case "reorder":
                                        // The queued reorder restates the quadrant's WHOLE order —
                                        // the local positions own the list (the heldPosition
                                        // overlay in the delta arm).
                                        r.reorderQuadrants[id] = true
                                }
                        case "sadhana_update":
                                // The journal family: create/log/patch keep the local note
                                // row; delete/remove cancel the served one.
                                if live {
                                        r.keepIDs = append(r.keepIDs, id)
                                }
                                if gone {
                                        r.excludeIDs = append(r.excludeIDs, id)
                                }
                        case "sadhana_quadrant":
                                switch e.verb {
                                case "patch":
                                        // A queued rename/style owns the quadrant's local names
                                        // row (the served set predates the write).
                                        r.keepQuadrants = append(r.keepQuadrants, id)
                                case "reset":
                                        // The restore-default owns the row's absence.
                                        r.excludeQuadrants = append(r.excludeQuadrants, id)
                                case "reorder":
                                        // The queued quadrant reorder owns the local order — the
                                        // served marker's quadrant_order must not clobber it.
                                        r.keepMarker = true
                                }
                        case "sadhana_recur":
                                // The completion-log clear: the task's served history rows
                                // must not resurrect (task-scoped exclusion).
                                if e.verb == "clear" {
                                        r.excludeSdHistoryTasks = append(r.excludeSdHistoryTasks, id)
                                }
                        case "sadhana_archive":
                                // The queued purge owns the cleared tasks' absence — the
                                // delta arm skips served cleared_at rows while it stands.
                                if e.verb == "clear" {
                                        r.archiveClear = true
                                }
                        }
                }
        }
        return r
}

// replaceWholeSetTx: DELETE the local set EXCEPT the rows an unsynced op
// owns (the keep rules below), drop the served rows an unsynced op's
// ABSENCE owns (the exclude rules), then INSERT the surviving served rows
// with ON CONFLICT DO NOTHING (kept rows stand; the op drains and the next
// pull reconciles).
func replaceWholeSetTx(ctx context.Context, tx *sql.Tx, set wholeSet, rows []map[string]any, dirty map[string]map[string]dirtyEntry) error {
        table := set.table
        rules := buildSetRules(dirty)

        // The DELETE: keep every row the queued ops own —
        //   singleton tables: the id a live op addresses;
        //   project_categories: the whole set of a project with a queued set/add;
        //   project_archives: the rows of a project with a queued archive-done;
        //   the link tables: the composite pairs (keepPairs), the TASKS whose
        //     whole local link set a queued tag/dep add or a tags-carrying
        //     create/patch owns (keepTasks), and the merge targets' pairs
        //     (keepTagIDs — the retargeted links).
        keepWhere, keepArgs := keepWhereFor(table, rules)
        var err error
        switch {
        case keepWhere != "":
                _, err = tx.ExecContext(ctx, `DELETE FROM `+table+` WHERE NOT (`+keepWhere+`)`, keepArgs...)
        default:
                _, err = tx.ExecContext(ctx, `DELETE FROM `+table)
        }
        if err != nil {
                return fmt.Errorf("store: delta apply: replace %s: delete: %w", table, err)
        }

        for _, row := range rows {
                // The gone-verb cancelation: a queued delete/merge/remove owns the
                // row's absence — the served copy must not land.
                if id, ok := row["id"].(string); ok && idExcluded(rules.excludeIDs, id) {
                        continue
                }
                switch table {
                case "dev_task_tags":
                        task, _ := row["task_id"].(string)
                        tag, _ := row["tag_id"].(string)
                        if pairExcluded(rules.excludePairs, task+":"+tag) {
                                continue
                        }
                case "project_tags":
                        pid, _ := row["project_id"].(string)
                        tag, _ := row["tag_id"].(string)
                        if pairExcluded(rules.excludePairs, pid+":"+tag) {
                                continue
                        }
                case "dev_task_deps":
                        blocker, _ := row["blocker_task_id"].(string)
                        blocked, _ := row["blocked_task_id"].(string)
                        if pairExcluded(rules.excludePairs, blocked+":"+blocker) {
                                continue
                        }
                        // The FK guard (S16): the mirror's dev_task_deps carries REAL
                        // foreign keys — a served edge whose end is absent locally (the
                        // task left in a queued delete/clear-done) would defer to COMMIT
                        // and fail the whole page apply. Filter at insert; the cascade
                        // self-heals once the op drains.
                        if err := insertDepGuardedTx(ctx, tx, row, blocker, blocked); err != nil {
                                return err
                        }
                        continue
                case "sadhana_recur_history":
                        // A queued completion-log clear owns the task's history absence —
                        // the served rows must not resurrect (task-scoped exclusion).
                        if tid, _ := row["task_id"].(string); tid != "" && idExcluded(rules.excludeSdHistoryTasks, tid) {
                                continue
                        }
                case "sadhana_quadrant_names":
                        // A queued restore-default owns the quadrant's names-row absence.
                        if q, ok := row["quadrant"].(float64); ok && idExcluded(rules.excludeQuadrants, strconv.FormatInt(int64(q), 10)) {
                                continue
                        }
                }
                if err := insertSetRowTx(ctx, tx, table, set.cols, set.pk, row); err != nil {
                        return err
                }
        }

        // The orphan sweep (S16): rows whose task or tag left the mirror
        // (queued deletes/clear-done swept the task; merged tags were excluded
        // from the tags set) are invisible to every joined read — sweep them so
        // the mirror never holds links to absent rows between drain and pull.
        // EXCEPTION: a link whose TASK has a queued tag.add is OWNED by that op
        // (the link drains find-or-create BY NAME — the local tag row is only
        // the client-minted placeholder for it); sweeping it would drop the
        // user's label until the drain + the next pull re-create it. The op
        // owns the link even when its placeholder tag row did not survive the
        // tags set replace (the server's own row lands after the op ships).
        if table == "dev_task_tags" {
                var marks []string
                var args []any
                for _, task := range rules.keepTasks {
                        marks = append(marks, "?")
                        args = append(args, task)
                }
                keepArm := "1 = 1"
                if len(marks) > 0 {
                        keepArm = "task_id NOT IN (" + strings.Join(marks, ", ") + ")"
                }
                // A gone tag's links are removals (a queued delete or merge owns
                // their absence) — they sweep even when the task's links have a
                // queued owner.
                goneArm := "1 = 0"
                var goneArgs []any
                if len(rules.tagGoneIDs) > 0 {
                        var goneMarks []string
                        for _, g := range rules.tagGoneIDs {
                                goneMarks = append(goneMarks, "?")
                                goneArgs = append(goneArgs, g)
                        }
                        goneArm = "tag_id IN (" + strings.Join(goneMarks, ", ") + ")"
                }
                if _, err := tx.ExecContext(ctx,
                        `DELETE FROM dev_task_tags WHERE task_id NOT IN (SELECT id FROM dev_tasks)
                           OR (tag_id NOT IN (SELECT id FROM tags) AND (`+keepArm+` OR `+goneArm+`))`,
                        append(args, goneArgs...)...); err != nil {
                        return fmt.Errorf("store: delta apply: sweep dev_task_tags: %w", err)
                }
        }
        if table == "project_tags" {
                if _, err := tx.ExecContext(ctx,
                        `DELETE FROM project_tags WHERE project_id NOT IN (SELECT id FROM projects)
                           OR tag_id NOT IN (SELECT id FROM tags)`); err != nil {
                        return fmt.Errorf("store: delta apply: sweep project_tags: %w", err)
                }
        }
        // The S20 sadhana orphan sweeps (the dev_task_tags grammar): a served set
        // can re-land rows of a task the mirror no longer holds (the queued
        // hard-delete/purge predates the drain) — sweep them so the mirror never
        // holds satellites of absent rows. A queued note create's kept row is
        // safe by construction (its owned-task guard means the task exists).
        if table == "sadhana_tags" {
                if _, err := tx.ExecContext(ctx,
                        `DELETE FROM sadhana_tags WHERE task_id NOT IN (SELECT id FROM sadhana_tasks)`); err != nil {
                        return fmt.Errorf("store: delta apply: sweep sadhana_tags: %w", err)
                }
        }
        if table == "sadhana_updates" {
                if _, err := tx.ExecContext(ctx,
                        `DELETE FROM sadhana_updates WHERE task_id NOT IN (SELECT id FROM sadhana_tasks)`); err != nil {
                        return fmt.Errorf("store: delta apply: sweep sadhana_updates: %w", err)
                }
        }
        if table == "sadhana_recur_history" {
                if _, err := tx.ExecContext(ctx,
                        `DELETE FROM sadhana_recur_history WHERE task_id NOT IN (SELECT id FROM sadhana_tasks)`); err != nil {
                        return fmt.Errorf("store: delta apply: sweep sadhana_recur_history: %w", err)
                }
        }
        return nil
}

// keepWhereFor builds the DELETE's keep predicate + args for one table from
// the rules ("" = the plain full replace). The keep is a disjunction: a row
// stands when ANY queued op owns it.
func keepWhereFor(table string, r setRules) (string, []any) {
        inList := func(vals []string) (string, []any) {
                holders := make([]string, len(vals))
                args := make([]any, len(vals))
                for i, v := range vals {
                        holders[i] = "?"
                        args[i] = v
                }
                return strings.Join(holders, ", "), args
        }
        // project_archives carries BOTH keep shapes: the singleton id keep (the
        // archive family's own verbs) and the project-scoped keep (a queued
        // archive-done sweep owns the project's new rows) — both arms must join
        // into one disjunction, so it is checked BEFORE the singleton branch.
        if table == "project_archives" {
                var arms []string
                var args []any
                if len(r.keepIDs) > 0 {
                        l, a := inList(r.keepIDs)
                        arms = append(arms, `id IN (`+l+`)`)
                        args = append(args, a...)
                }
                if len(r.keepProjects) > 0 {
                        l, a := inList(r.keepProjects)
                        arms = append(arms, `project_id IN (`+l+`)`)
                        args = append(args, a...)
                }
                if len(arms) > 0 {
                        return strings.Join(arms, " OR "), args
                }
                return "", nil
        }
        if _, ok := wholeSingletonFamily[table]; ok {
                if len(r.keepIDs) > 0 {
                        l, args := inList(r.keepIDs)
                        return `id IN (` + l + `)`, args
                }
                return "", nil
        }
        switch table {
        case "project_categories":
                if len(r.keepProjects) > 0 {
                        l, args := inList(r.keepProjects)
                        return `project_id IN (` + l + `)`, args
                }
        case "project_tags":
                var arms []string
                var args []any
                if len(r.keepPairs) > 0 {
                        l, a := inList(r.keepPairs)
                        arms = append(arms, `(project_id || ':' || tag_id) IN (`+l+`)`)
                        args = append(args, a...)
                }
                if len(r.keepTagIDs) > 0 {
                        l, a := inList(r.keepTagIDs)
                        arms = append(arms, `tag_id IN (`+l+`)`)
                        args = append(args, a...)
                }
                if len(arms) > 0 {
                        return strings.Join(arms, " OR "), args
                }
        case "dev_task_tags":
                var arms []string
                var args []any
                if len(r.keepPairs) > 0 {
                        l, a := inList(r.keepPairs)
                        arms = append(arms, `(task_id || ':' || tag_id) IN (`+l+`)`)
                        args = append(args, a...)
                }
                if len(r.keepTasks) > 0 {
                        l, a := inList(r.keepTasks)
                        arms = append(arms, `task_id IN (`+l+`)`)
                        args = append(args, a...)
                }
                if len(r.keepTagIDs) > 0 {
                        l, a := inList(r.keepTagIDs)
                        arms = append(arms, `tag_id IN (`+l+`)`)
                        args = append(args, a...)
                }
                if len(arms) > 0 {
                        return strings.Join(arms, " OR "), args
                }
        case "dev_task_deps":
                var arms []string
                var args []any
                if len(r.keepPairs) > 0 {
                        l, a := inList(r.keepPairs)
                        arms = append(arms, `(blocked_task_id || ':' || blocker_task_id) IN (`+l+`)`)
                        args = append(args, a...)
                }
                if len(r.keepTasks) > 0 {
                        l, a := inList(r.keepTasks)
                        arms = append(arms, `blocked_task_id IN (`+l+`) OR blocker_task_id IN (`+l+`)`)
                        args = append(args, a...)
                        args = append(args, a...)
                }
                if len(arms) > 0 {
                        return strings.Join(arms, " OR "), args
                }
        case "sadhana_tags":
                // A queued task create/quickadd owns the task's whole local tag set
                // (the payload's tags ride the create — sadhana tags are create-only).
                if len(r.keepSdTasks) > 0 {
                        l, args := inList(r.keepSdTasks)
                        return `task_id IN (` + l + `)`, args
                }
        case "sadhana_updates":
                // The journal family's live verbs (create/log/patch) keep the local
                // note row (the same singleton grammar as wholeSingletonFamily, which
                // the todo whole tables predate).
                if len(r.keepIDs) > 0 {
                        l, args := inList(r.keepIDs)
                        return `id IN (` + l + `)`, args
                }
        case "sadhana_recur_history":
                // A queued complete owns the task's local history rows (the served
                // set predates the completion).
                if len(r.keepSdHistoryTasks) > 0 {
                        l, args := inList(r.keepSdHistoryTasks)
                        return `task_id IN (` + l + `)`, args
                }
        case "sadhana_quadrant_names":
                // A queued rename/style owns the quadrant's local row. The served
                // row's quadrant is INTEGER, the entity_id TEXT — SQLite's affinity
                // conversion in the IN comparison matches them.
                if len(r.keepQuadrants) > 0 {
                        l, args := inList(r.keepQuadrants)
                        return `quadrant IN (` + l + `)`, args
                }
        case "sync_state_markers":
                // A queued quadrant reorder owns the local marker row (the local
                // quadrant_order is the newer truth until the op drains).
                if r.keepMarker {
                        return `marker = 'sadhana_quadrants'`, nil
                }
        }
        return "", nil
}

func idExcluded(ids []string, id string) bool {
        for _, x := range ids {
                if x == id {
                        return true
                }
        }
        return false
}

func pairExcluded(pairs []string, pair string) bool {
        for _, x := range pairs {
                if x == pair {
                        return true
                }
        }
        return false
}

// insertDepGuardedTx inserts a dev_task_deps row only when BOTH ends exist
// locally (the FK guard).
func insertDepGuardedTx(ctx context.Context, tx *sql.Tx, row map[string]any, blocker, blocked string) error {
        q := `INSERT INTO dev_task_deps (blocker_task_id, blocked_task_id, created_at)
              SELECT ?, ?, ? WHERE EXISTS (SELECT 1 FROM dev_tasks WHERE id = ?) AND EXISTS (SELECT 1 FROM dev_tasks WHERE id = ?)`
        if _, err := tx.ExecContext(ctx, q, bindVal(row["blocker_task_id"]), bindVal(row["blocked_task_id"]),
                bindVal(row["created_at"]), blocker, blocked); err != nil {
                return fmt.Errorf("store: delta apply: set row dev_task_deps: %w", err)
        }
        return nil
}

// deleteComposite removes every link row whose concatenated key is NOT in
// the keep list (the composite preserve).
func deleteComposite(ctx context.Context, tx *sql.Tx, table, concat string, keep []string) error {
        holders := make([]string, len(keep))
        for i := range keep {
                holders[i] = "?"
        }
        if _, err := tx.ExecContext(ctx,
                `DELETE FROM `+table+` WHERE (`+concat+`) NOT IN (`+strings.Join(holders, ", ")+`)`,
                anyArgs(keep)...); err != nil {
                return fmt.Errorf("store: delta apply: replace %s: delete composite: %w", table, err)
        }
        return nil
}

// payloadKey reads one string key off a JSON payload.
func payloadKey(payload, key string) (string, bool) {
        if payload == "" {
                return "", false
        }
        var body map[string]any
        if err := jsonUnmarshalString(payload, &body); err != nil {
                return "", false
        }
        if v, ok := body[key].(string); ok && v != "" {
                return v, true
        }
        return "", false
}

func anyArgs(ss []string) []any {
        out := make([]any, len(ss))
        for i, s := range ss {
                out[i] = s
        }
        return out
}

// CountSparks counts the ideas (projects carrying status='spark' — the
// Ideas area's row count for the Sync sheet).
func (s *Store) CountSparks(ctx context.Context) (int64, error) {
        var n int64
        if err := s.db.QueryRowContext(ctx,
                `SELECT COUNT(*) FROM projects WHERE status = 'spark'`).Scan(&n); err != nil {
                return 0, fmt.Errorf("store: count sparks: %w", err)
        }
        return n, nil
}

// CountLiveProjects counts the non-deleted mirror projects (the switcher's
// count for the Sync sheet).
func (s *Store) CountLiveProjects(ctx context.Context) (int64, error) {
        var n int64
        if err := s.db.QueryRowContext(ctx,
                `SELECT COUNT(*) FROM projects WHERE deleted_at IS NULL`).Scan(&n); err != nil {
                return 0, fmt.Errorf("store: count live projects: %w", err)
        }
        return n, nil
}

// RawQueryRow is the scenario harness's read-only one-row accessor: it scans
// one SELECT's first row into dest (sql.ErrNoRows flows back to the caller).
// The harness asserts mirror truth with ad-hoc probes; production reads go
// through the typed DAOs (never this).
func (s *Store) RawQueryRow(ctx context.Context, query string, args []any, dest ...any) error {
        return s.db.QueryRowContext(ctx, query, args...).Scan(dest...)
}
