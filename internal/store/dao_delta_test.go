package store

// The delta-apply battery (S14): SYNC.md §3's page semantics + §4's
// tombstone rules + spec §8.4's merge rules, each pinned against a real
// mirror through ApplyDeltaPage — the same transaction the pull engine
// drives. Pages are hand-built wire shapes (map[string]any rows, exactly
// what json.Unmarshal produces off GET /api/sync/changes).

import (
        "context"
        "path/filepath"
        "testing"
)

func openDeltaTestStore(t *testing.T) *Store {
        t.Helper()
        s, err := Open(filepath.Join(t.TempDir(), "mirror.db"))
        if err != nil {
                t.Fatalf("store.Open: %v", err)
        }
        t.Cleanup(func() { _ = s.Close() })
        return s
}

// upsertPage builds one page with a single collection's rows.
func upsertPage(table string, rows ...map[string]any) DeltaPage {
        return DeltaPage{Upserts: map[string][]map[string]any{table: rows}}
}

func taskRow(id, project, title, updatedAt string) map[string]any {
        return map[string]any{
                "id": id, "project_id": project, "title": title, "status": "idea",
                "priority": "medium", "category_id": nil, "sprint_id": nil, "sort_order": float64(0),
                "created_at": "2026-01-01T00:00:00.000Z", "done_at": nil, "start_at": nil,
                "end_at": nil, "search_tags": "", "updated_at": updatedAt, "due_at": nil, "due_origin_at": nil,
        }
}

func projectRow(id, updatedAt string) map[string]any {
        return map[string]any{
                "id": id, "user_id": "u1", "title": "P " + id, "description": "", "type": "personal",
                "status": "operational", "sort_order": float64(0), "latest_note": "",
                "progress_percent": nil, "archived_state": nil, "client_name": nil, "due_date": nil,
                "reminders_enabled": float64(0), "folder_id": nil, "logo_path": nil, "cover_shot_id": nil,
                "pinned_at": nil, "created_at": "2026-01-01T00:00:00.000Z", "updated_at": updatedAt, "deleted_at": nil,
        }
}

func TestApplyDeltaUpsertsAndWholeSets(t *testing.T) {
        ctx := context.Background()
        s := openDeltaTestStore(t)

        page := DeltaPage{
                Upserts: map[string][]map[string]any{
                        "projects":  {projectRow("p1", "2026-01-02T00:00:00.000Z")},
                        "dev_tasks": {taskRow("t1", "p1", "hello", "2026-01-03T00:00:00.000Z")},
                        "tags": {
                                {"id": "g1", "user_id": "u1", "name": "green", "color": "#0f0", "usage_count": float64(1), "created_at": "2026-01-01T00:00:00.000Z"},
                        },
                        "project_tags":      {{"project_id": "p1", "tag_id": "g1"}},
                        "dev_task_tags":     {{"task_id": "t1", "tag_id": "g1"}},
                        "dev_task_deps":     {},
                        "project_archives":  {},
                        "screenshots":       {},
                        "categories":        {},
                        "project_categories": {},
                },
        }
        res, err := s.ApplyDeltaPage(ctx, "kanban", "2026-01-04T00:00:00.000Z", page, true)
        if err != nil {
                t.Fatalf("apply: %v", err)
        }
        if res.Upserted != 2 || res.SetsReplaced != 8 || res.SetRows != 3 {
                t.Fatalf("apply result = %+v", res)
        }
        // The watermark landed (final page): the apply's own transaction.
        st, ok, err := s.GetSyncState(ctx, "kanban")
        if err != nil || !ok || st.Cursor == nil || *st.Cursor != "2026-01-04T00:00:00.000Z" {
                t.Fatalf("watermark after final page: %+v ok=%v err=%v", st, ok, err)
        }

        // Idempotency: the same page again lands without error and duplicates nothing.
        if _, err := s.ApplyDeltaPage(ctx, "kanban", "2026-01-04T00:00:00.000Z", page, true); err != nil {
                t.Fatalf("re-apply: %v", err)
        }
        if n, _ := s.CountRows(ctx, "projects"); n != 1 {
                t.Fatalf("projects = %d, want 1 (idempotent)", n)
        }
        if n, _ := s.CountRows(ctx, "project_tags"); n != 1 {
                t.Fatalf("project_tags = %d, want 1", n)
        }

        // An EMPTY whole set is still a served set: replace with nothing.
        empty := DeltaPage{Upserts: map[string][]map[string]any{"project_tags": {}}}
        if _, err := s.ApplyDeltaPage(ctx, "kanban", "2026-01-05T00:00:00.000Z", empty, true); err != nil {
                t.Fatalf("empty set apply: %v", err)
        }
        if n, _ := s.CountRows(ctx, "project_tags"); n != 0 {
                t.Fatalf("project_tags after empty set = %d, want 0", n)
        }
}

func TestApplyDeltaWatermarkOnlyOnFinalPage(t *testing.T) {
        ctx := context.Background()
        s := openDeltaTestStore(t)

        page := upsertPage("projects", projectRow("p1", "2026-01-02T00:00:00.000Z"))
        if _, err := s.ApplyDeltaPage(ctx, "kanban", "2026-01-04T00:00:00.000Z", page, false); err != nil {
                t.Fatalf("non-final apply: %v", err)
        }
        if _, ok, _ := s.GetSyncState(ctx, "kanban"); ok {
                t.Fatal("a non-final page must NOT advance the watermark (SYNC.md §3)")
        }
        // The rows DID land (pages are applied one transaction each); only the
        // cursor waits for the final page.
        if n, _ := s.CountRows(ctx, "projects"); n != 1 {
                t.Fatalf("projects = %d, want 1 (the page itself applied)", n)
        }
        if _, err := s.ApplyDeltaPage(ctx, "kanban", "2026-01-06T00:00:00.000Z", DeltaPage{}, true); err != nil {
                t.Fatalf("final apply: %v", err)
        }
        st, ok, _ := s.GetSyncState(ctx, "kanban")
        if !ok || st.Cursor == nil || *st.Cursor != "2026-01-06T00:00:00.000Z" {
                t.Fatalf("watermark after final page: %+v", st)
        }
}

func TestApplyDeltaMergeRules(t *testing.T) {
        ctx := context.Background()
        s := openDeltaTestStore(t)

        // The local world: a task the user edited offline (a queued patch).
        seedPage := DeltaPage{Upserts: map[string][]map[string]any{
                "projects":  {projectRow("p1", "2026-01-01T00:00:00.000Z")},
                "dev_tasks": {taskRow("t1", "p1", "local edit", "2026-01-02T00:00:00.000Z")},
        }}
        if _, err := s.ApplyDeltaPage(ctx, "kanban", "2026-01-02T00:00:00.000Z", seedPage, true); err != nil {
                t.Fatalf("seed: %v", err)
        }
        if err := s.EnqueueOutbox(ctx, OutboxOp{
                Op: "PATCH", Entity: "devtask.patch", EntityID: "t1",
                Payload: `{"title":"local edit"}`, BaseUpdatedAt: "2026-01-02T00:00:00.000Z",
        }); err != nil {
                t.Fatalf("enqueue: %v", err)
        }

        // (1) The server row is OLDER or equal: the LOCAL row stands (LWW — the
        // local edit is newer than the server's truth).
        older := DeltaPage{Upserts: map[string][]map[string]any{
                "dev_tasks": {taskRow("t1", "p1", "stale server title", "2026-01-02T00:00:00.000Z")},
        }}
        res, err := s.ApplyDeltaPage(ctx, "kanban", "2026-01-03T00:00:00.000Z", older, false)
        if err != nil {
                t.Fatalf("older apply: %v", err)
        }
        if res.SkippedDirty != 1 || res.Upserted != 0 {
                t.Fatalf("the stale server row must be skipped: %+v", res)
        }
        var title string
        _ = s.db.QueryRowContext(ctx, `SELECT title FROM dev_tasks WHERE id = 't1'`).Scan(&title)
        if title != "local edit" {
                t.Fatalf("local row overwritten: %q", title)
        }

        // (2) The server row is NEWER (updated_at past base_updated_at): rebase —
        // the fresh row lands with the local patch re-applied on top, and the
        // item is flagged "changed on server" (spec §8.4/S5).
        newer := DeltaPage{Upserts: map[string][]map[string]any{
                "dev_tasks": {taskRow("t1", "p1", "server title", "2026-01-05T00:00:00.000Z")},
        }}
        res, err = s.ApplyDeltaPage(ctx, "kanban", "2026-01-06T00:00:00.000Z", newer, false)
        if err != nil {
                t.Fatalf("newer apply: %v", err)
        }
        if res.Upserted != 1 || len(res.ChangedOnServer) != 1 || res.ChangedOnServer[0] != "dev_tasks t1" {
                t.Fatalf("the rebase must flag changed-on-server: %+v", res)
        }
        _ = s.db.QueryRowContext(ctx, `SELECT title, status FROM dev_tasks WHERE id = 't1'`).Scan(&title, new(string))
        if title != "local edit" {
                t.Fatalf("the local patch must win the rebased row's field: %q", title)
        }

        // The queued op still stands (it is unsynced work; the drain owns it).
        rows, _ := s.ListOutbox(ctx, OutboxStatePending)
        if len(rows) != 1 {
                t.Fatalf("the queued patch must survive the pull: %+v", rows)
        }
}

func TestApplyDeltaTombstoneSequencing(t *testing.T) {
        ctx := context.Background()
        s := openDeltaTestStore(t)

        seed := DeltaPage{Upserts: map[string][]map[string]any{
                "projects": {projectRow("p1", "2026-01-01T00:00:00.000Z")},
                "dev_tasks": {
                        taskRow("t1", "p1", "one", "2026-01-02T00:00:00.000Z"),
                        taskRow("t2", "p1", "two", "2026-01-02T00:00:00.000Z"),
                },
                "tags": {
                        {"id": "g1", "user_id": "u1", "name": "green", "color": "#0f0", "usage_count": float64(1), "created_at": "2026-01-01T00:00:00.000Z"},
                },
                "dev_task_tags": {{"task_id": "t1", "tag_id": "g1"}},
        }}
        if _, err := s.ApplyDeltaPage(ctx, "kanban", "2026-01-02T00:00:00.000Z", seed, true); err != nil {
                t.Fatalf("seed: %v", err)
        }

        // (1) A hard-delete tombstone removes the row AND its children.
        tomb := DeltaPage{Tombstones: []DeltaTombstone{
                {Entity: "dev_task", EntityID: "t1", DeletedAt: "2026-01-05T00:00:00.000Z"},
        }}
        res, err := s.ApplyDeltaPage(ctx, "kanban", "2026-01-06T00:00:00.000Z", tomb, true)
        if err != nil {
                t.Fatalf("tombstone apply: %v", err)
        }
        if res.Deleted != 1 {
                t.Fatalf("the task must be deleted: %+v", res)
        }
        if n, _ := s.CountRows(ctx, "dev_task_tags"); n != 0 {
                t.Fatalf("the deleted task's tag links must sweep: %d", n)
        }
        if n, _ := s.CountRows(ctx, "dev_tasks"); n != 1 {
                t.Fatalf("dev_tasks = %d, want 1", n)
        }

        // (2) Newer-upsert-wins: an upsert of t2 riding the SAME page as its
        // tombstone (updated_at >= deleted_at — a restore) keeps the row.
        restore := DeltaPage{
                Upserts: map[string][]map[string]any{
                        "dev_tasks": {taskRow("t2", "p1", "two", "2026-01-07T00:00:00.000Z")},
                },
                Tombstones: []DeltaTombstone{
                        {Entity: "dev_task", EntityID: "t2", DeletedAt: "2026-01-06T30:00:00.000Z"},
                },
        }
        res, err = s.ApplyDeltaPage(ctx, "kanban", "2026-01-08T00:00:00.000Z", restore, true)
        if err != nil {
                t.Fatalf("restore apply: %v", err)
        }
        if res.Deleted != 0 || res.Upserted != 1 {
                t.Fatalf("the newer upsert must win: %+v", res)
        }
        if n, _ := s.CountRows(ctx, "dev_tasks"); n != 1 {
                t.Fatalf("dev_tasks = %d, want 1 (the restore survived)", n)
        }

        // (3) The soft-delete echo: a row whose own deleted_at equals the
        // tombstone's stamp STAYS (the trash view owns it — SYNC.md §4).
        soft := upsertPage("projects", map[string]any{
                "id": "p2", "user_id": "u1", "title": "P p2", "description": "", "type": "personal",
                "status": "operational", "sort_order": float64(0), "latest_note": "",
                "progress_percent": nil, "archived_state": nil, "client_name": nil, "due_date": nil,
                "reminders_enabled": float64(0), "folder_id": nil, "logo_path": nil, "cover_shot_id": nil,
                "pinned_at": nil, "created_at": "2026-01-01T00:00:00.000Z", "updated_at": "2026-01-06T00:00:00.000Z",
                "deleted_at": "2026-01-06T00:00:00.000Z",
        })
        if _, err := s.ApplyDeltaPage(ctx, "kanban", "2026-01-06T00:00:00.000Z", soft, false); err != nil {
                t.Fatalf("soft-delete seed: %v", err)
        }
        echo := DeltaPage{Tombstones: []DeltaTombstone{
                {Entity: "project", EntityID: "p2", DeletedAt: "2026-01-06T00:00:00.000Z"},
        }}
        res, err = s.ApplyDeltaPage(ctx, "kanban", "2026-01-07T00:00:00.000Z", echo, true)
        if err != nil {
                t.Fatalf("echo apply: %v", err)
        }
        if res.Deleted != 0 {
                t.Fatalf("the soft-delete's own echo must keep the row (trash view): %+v", res)
        }
        var deletedAt *string
        _ = s.db.QueryRowContext(ctx, `SELECT deleted_at FROM projects WHERE id = 'p2'`).Scan(&deletedAt)
        if deletedAt == nil {
                t.Fatal("the soft-deleted project row must stay with its deleted_at")
        }

        // (4) Unmirrored entities are ignored (not scope-filtered — SYNC.md §4).
        noise := DeltaPage{Tombstones: []DeltaTombstone{
                {Entity: "backlog_doc", EntityID: "x1", DeletedAt: "2026-01-07T00:00:00.000Z"},
                {Entity: "mcp_session", EntityID: "x2", DeletedAt: "2026-01-07T00:00:00.000Z"},
        }}
        if _, err := s.ApplyDeltaPage(ctx, "kanban", "2026-01-07T00:00:00.000Z", noise, true); err != nil {
                t.Fatalf("noise apply: %v", err)
        }

        // (5) A project tombstone sweeps the project's whole family.
        fam := DeltaPage{Tombstones: []DeltaTombstone{
                {Entity: "project", EntityID: "p1", DeletedAt: "2026-01-09T00:00:00.000Z"},
        }}
        if _, err := s.ApplyDeltaPage(ctx, "kanban", "2026-01-09T00:00:00.000Z", fam, true); err != nil {
                t.Fatalf("project sweep: %v", err)
        }
        // p1's rows are gone; p2 (the soft-deleted echo case) legitimately stays.
        for _, q := range []struct{ want, sql string }{
                {"p1 gone", `SELECT COUNT(*) FROM projects WHERE id = 'p1'`},
                {"p1's tasks gone", `SELECT COUNT(*) FROM dev_tasks WHERE project_id = 'p1'`},
                {"p1's tag links gone", `SELECT COUNT(*) FROM dev_task_tags WHERE task_id IN (SELECT id FROM dev_tasks WHERE project_id = 'p1')`},
        } {
                var n int
                if err := s.db.QueryRowContext(ctx, q.sql).Scan(&n); err != nil || n != 0 {
                        t.Fatalf("%s: %d (err %v)", q.want, n, err)
                }
        }
}

func TestApplyDeltaDeleteVsEditConflict(t *testing.T) {
        ctx := context.Background()
        s := openDeltaTestStore(t)

        seed := DeltaPage{Upserts: map[string][]map[string]any{
                "projects":  {projectRow("p1", "2026-01-01T00:00:00.000Z")},
                "dev_tasks": {taskRow("t1", "p1", "edit me", "2026-01-02T00:00:00.000Z")},
        }}
        if _, err := s.ApplyDeltaPage(ctx, "kanban", "2026-01-02T00:00:00.000Z", seed, true); err != nil {
                t.Fatalf("seed: %v", err)
        }
        if err := s.EnqueueOutbox(ctx, OutboxOp{
                Op: "PATCH", Entity: "devtask.patch", EntityID: "t1",
                Payload: `{"title":"my local edit"}`, BaseUpdatedAt: "2026-01-02T00:00:00.000Z",
        }); err != nil {
                t.Fatalf("enqueue: %v", err)
        }

        // The server hard-deletes the task while the local edit is queued.
        tomb := DeltaPage{Tombstones: []DeltaTombstone{
                {Entity: "dev_task", EntityID: "t1", DeletedAt: "2026-01-05T00:00:00.000Z"},
        }}
        res, err := s.ApplyDeltaPage(ctx, "kanban", "2026-01-06T00:00:00.000Z", tomb, true)
        if err != nil {
                t.Fatalf("conflict apply: %v", err)
        }
        if res.Deleted != 0 || len(res.Conflicts) != 1 || res.Conflicts[0] != "dev_task t1" {
                t.Fatalf("the delete-vs-edit must record a conflict, not a delete: %+v", res)
        }
        // The local copy stays (Restore-as-new re-creates from it) and carries a
        // serializable payload; the moot patch op is gone.
        var title string
        if err := s.db.QueryRowContext(ctx, `SELECT title FROM dev_tasks WHERE id = 't1'`).Scan(&title); err != nil || title != "edit me" {
                t.Fatalf("the local row must survive the conflict: %q (%v)", title, err)
        }
        conflicts, _ := s.ListConflicts(ctx)
        if len(conflicts) != 1 || conflicts[0].Entity != "dev_task" || conflicts[0].EntityID != "t1" ||
                conflicts[0].Reason != "deleted_on_server" || conflicts[0].LocalPayload == "" {
                t.Fatalf("the conflicts row: %+v", conflicts)
        }
        if rows, _ := s.ListOutbox(ctx, OutboxStatePending); len(rows) != 0 {
                t.Fatalf("the moot patch op must be dropped: %+v", rows)
        }

        // The dedupe: the same tombstone again (the overlap window re-serving it)
        // must not stack a second row.
        if _, err := s.ApplyDeltaPage(ctx, "kanban", "2026-01-06T00:00:00.000Z", tomb, true); err != nil {
                t.Fatalf("re-apply: %v", err)
        }
        if conflicts, _ = s.ListConflicts(ctx); len(conflicts) != 1 {
                t.Fatalf("conflicts = %d, want 1 (deduped)", len(conflicts))
        }
}

func TestWholeSetPreservesRowsWithQueuedOps(t *testing.T) {
        ctx := context.Background()
        s := openDeltaTestStore(t)

        seed := DeltaPage{Upserts: map[string][]map[string]any{
                "tags": {
                        {"id": "g1", "user_id": "u1", "name": "green", "color": "#0f0", "usage_count": float64(1), "created_at": "2026-01-01T00:00:00.000Z"},
                        {"id": "g2", "user_id": "u1", "name": "blue", "color": "#00f", "usage_count": float64(0), "created_at": "2026-01-01T00:00:00.000Z"},
                },
        }}
        if _, err := s.ApplyDeltaPage(ctx, "kanban", "2026-01-02T00:00:00.000Z", seed, true); err != nil {
                t.Fatalf("seed: %v", err)
        }
        // A queued rename of g2 (the family "tag" addresses tags rows).
        if err := s.EnqueueOutbox(ctx, OutboxOp{
                Op: "PATCH", Entity: "tag.patch", EntityID: "g2",
                Payload: `{"name":"renamed locally"}`, BaseUpdatedAt: "2026-01-02T00:00:00.000Z",
        }); err != nil {
                t.Fatalf("enqueue: %v", err)
        }

        // The whole set arrives WITHOUT g2 (deleted server-side): g2 is kept (an
        // unsynced op owns it — §8.4's "never overwrite"), g1 is replaced.
        next := DeltaPage{Upserts: map[string][]map[string]any{
                "tags": {
                        {"id": "g1", "user_id": "u1", "name": "GREEN!", "color": "#0f0", "usage_count": float64(3), "created_at": "2026-01-01T00:00:00.000Z"},
                },
        }}
        res, err := s.ApplyDeltaPage(ctx, "kanban", "2026-01-03T00:00:00.000Z", next, true)
        if err != nil {
                t.Fatalf("apply: %v", err)
        }
        _ = res
        var name string
        if err := s.db.QueryRowContext(ctx, `SELECT name FROM tags WHERE id = 'g2'`).Scan(&name); err != nil || name != "blue" {
                t.Fatalf("the dirty tag must be preserved: %q (%v)", name, err)
        }
        if err := s.db.QueryRowContext(ctx, `SELECT name FROM tags WHERE id = 'g1'`).Scan(&name); err != nil || name != "GREEN!" {
                t.Fatalf("the clean tag must be replaced: %q (%v)", name, err)
        }
}

func TestTrashAgingSweepsOldSoftDeletes(t *testing.T) {
        ctx := context.Background()
        s := openDeltaTestStore(t)

        old := "2026-01-01T00:00:00.000Z" // ancient in test time (aging cutoff = now − 7d)
        stale := map[string]any{
                "id": "k1", "user_id": "u1", "quadrant": float64(1), "title": "gone", "emoji": "📌",
                "done": float64(0), "pinned": float64(0), "position": float64(0), "progress": "untouched",
                "note": "", "recurring": float64(0), "recur_config": "",
                "deleted_at": old, "created_at": old, "updated_at": old,
        }
        fresh := map[string]any{
                "id": "k2", "user_id": "u1", "quadrant": float64(1), "title": "fresh trash", "emoji": "📌",
                "done": float64(0), "pinned": float64(0), "position": float64(0), "progress": "untouched",
                "note": "", "recurring": float64(0), "recur_config": "",
                "deleted_at": "2099-01-01T00:00:00.000Z", "created_at": "2099-01-01T00:00:00.000Z", "updated_at": "2099-01-01T00:00:00.000Z",
        }
        page := DeltaPage{Upserts: map[string][]map[string]any{"sadhana_tasks": {stale, fresh}}}
        res, err := s.ApplyDeltaPage(ctx, "todo", "2026-01-02T00:00:00.000Z", page, true)
        if err != nil {
                t.Fatalf("apply: %v", err)
        }
        if res.TrashAgedOut != 1 {
                t.Fatalf("the 7-day-old trash row must be swept: %+v", res)
        }
        var n int
        _ = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sadhana_tasks`).Scan(&n)
        if n != 1 {
                t.Fatalf("sadhana_tasks = %d, want 1 (the fresh trash stays)", n)
        }
}

func TestSyncStateETagRoundTrip(t *testing.T) {
        ctx := context.Background()
        s := openDeltaTestStore(t)

        if _, err := s.ApplyDeltaPage(ctx, "kanban", "2026-01-02T00:00:00.000Z", DeltaPage{}, true); err != nil {
                t.Fatalf("seed watermark: %v", err)
        }
        if err := s.SetSyncStateETag(ctx, "kanban", `W/"abc"`); err != nil {
                t.Fatalf("SetSyncStateETag: %v", err)
        }
        st, ok, err := s.GetSyncState(ctx, "kanban")
        if err != nil || !ok {
                t.Fatalf("GetSyncState: ok=%v err=%v", ok, err)
        }
        if st.LastETag == nil || *st.LastETag != `W/"abc"` {
                t.Fatalf("last_etag = %+v", st)
        }
        // The etag write never moves the cursor (the apply's watermark stands).
        if st.Cursor == nil || *st.Cursor != "2026-01-02T00:00:00.000Z" {
                t.Fatalf("cursor moved: %+v", st)
        }
}

// TestApplyDeltaClientsTombstones is the M13 tombstone-vocabulary flip's own
// test (the brief's watch-out (b)): the M12 server kinds `task` + `payment`
// now APPLY instead of falling to the ignored default arm. The tombstones are
// NOT scope-filtered (SYNC.md §4) — the arms below ride a CLIENTS-scope page
// AND a five-scope-era KANBAN page, because even a pre-M13 desktop's pull
// already RECEIVED these tombstones; only the apply vocabulary changed.
func TestApplyDeltaClientsTombstones(t *testing.T) {
        ctx := context.Background()
        s := openDeltaTestStore(t)

        // The fixture: one client project, two client tasks, two payments —
        // served rows shaped exactly as the wire decodes them.
        seed := DeltaPage{Upserts: map[string][]map[string]any{
                "projects": {projectRow("pc1", "2026-12-01T00:00:00.000Z")},
                "tasks": {
                        clientTaskRow("ct1", "pc1", "wire the payments", "2026-12-02T00:00:00.000Z"),
                        clientTaskRow("ct2", "pc1", "chase the invoice", "2026-12-02T00:00:00.000Z"),
                },
                "payments": {
                        clientPaymentRow("cp1", "pc1", "Deposit", "2026-12-02T00:00:00.000Z"),
                        clientPaymentRow("cp2", "pc1", "Final payment", "2026-12-02T00:00:00.000Z"),
                },
        }}
        if _, err := s.ApplyDeltaPage(ctx, "clients", "2026-12-02T00:00:00.000Z", seed, true); err != nil {
                t.Fatalf("clients seed: %v", err)
        }
        if n, _ := s.CountRows(ctx, "tasks"); n != 2 {
                t.Fatalf("tasks seeded = %d, want 2", n)
        }
        if n, _ := s.CountRows(ctx, "payments"); n != 2 {
                t.Fatalf("payments seeded = %d, want 2", n)
        }

        // (1) THE FLIP: a `task` tombstone APPLIES — the mirrored row goes
        // (pre-M13 the kind fell to the ignored default arm). Not
        // scope-filtered: this page claims the KANBAN scope, the tombstone
        // rides it anyway (SYNC.md §4's law — exactly what the live wire does).
        kanbanPage := DeltaPage{Tombstones: []DeltaTombstone{
                {Entity: "task", EntityID: "ct1", DeletedAt: "2026-12-05T00:00:00.000Z"},
        }}
        res, err := s.ApplyDeltaPage(ctx, "kanban", "2026-12-06T00:00:00.000Z", kanbanPage, true)
        if err != nil {
                t.Fatalf("task tombstone apply: %v", err)
        }
        if res.Deleted != 1 {
                t.Fatalf("the task tombstone must APPLY (the M13 flip): %+v", res)
        }
        if n, _ := s.CountRows(ctx, "tasks"); n != 1 {
                t.Fatalf("tasks after the task tombstone = %d, want 1", n)
        }

        // (2) The `payment` twin.
        clientsPage := DeltaPage{Tombstones: []DeltaTombstone{
                {Entity: "payment", EntityID: "cp1", DeletedAt: "2026-12-05T00:00:00.000Z"},
        }}
        res, err = s.ApplyDeltaPage(ctx, "clients", "2026-12-06T00:00:00.000Z", clientsPage, true)
        if err != nil {
                t.Fatalf("payment tombstone apply: %v", err)
        }
        if res.Deleted != 1 {
                t.Fatalf("the payment tombstone must APPLY: %+v", res)
        }
        if n, _ := s.CountRows(ctx, "payments"); n != 1 {
                t.Fatalf("payments after the payment tombstone = %d, want 1", n)
        }

        // (3) Newer-upsert-wins rides the family too: ct2 re-served on the SAME
        // page at/after its tombstone's moment (a race the 5s overlap makes
        // real) keeps the row — the upsert wins, the delete is a no-op.
        race := DeltaPage{
                Upserts: map[string][]map[string]any{
                        "tasks": {clientTaskRow("ct2", "pc1", "chase the invoice (renamed)", "2026-12-07T00:00:00.000Z")},
                },
                Tombstones: []DeltaTombstone{
                        {Entity: "task", EntityID: "ct2", DeletedAt: "2026-12-06T00:00:00.000Z"},
                },
        }
        res, err = s.ApplyDeltaPage(ctx, "clients", "2026-12-08T00:00:00.000Z", race, true)
        if err != nil {
                t.Fatalf("race apply: %v", err)
        }
        if res.Deleted != 0 || res.Upserted != 1 {
                t.Fatalf("the newer upsert must win over the family's tombstone: %+v", res)
        }
        var title string
        if err := s.db.QueryRowContext(ctx, `SELECT title FROM tasks WHERE id = 'ct2'`).Scan(&title); err != nil || title != "chase the invoice (renamed)" {
                t.Fatalf("the raced row must survive renamed: %q (err %v)", title, err)
        }

        // (4) The 0007 null window (the honest-era semantics, the 0061 class):
        // a task row whose updated_at is still NULL (created between the
        // migration and the code deploy — never re-stamped) holds no own
        // moment, so ANY tombstone for it wins.
        nulls := DeltaPage{Upserts: map[string][]map[string]any{
                "tasks": {{
                        "id": "ct3", "project_id": "pc1", "title": "pre-stamp era row", "done": float64(0),
                        "due_date": nil, "created_at": "2026-12-01T00:00:00.000Z", "completed_at": nil, "updated_at": nil,
                }},
        }}
        if _, err := s.ApplyDeltaPage(ctx, "clients", "2026-12-09T00:00:00.000Z", nulls, true); err != nil {
                t.Fatalf("null-stamp seed: %v", err)
        }
        win := DeltaPage{Tombstones: []DeltaTombstone{
                {Entity: "task", EntityID: "ct3", DeletedAt: "2026-12-09T00:00:00.000Z"},
        }}
        res, err = s.ApplyDeltaPage(ctx, "clients", "2026-12-10T00:00:00.000Z", win, true)
        if err != nil {
                t.Fatalf("null-stamp tombstone apply: %v", err)
        }
        if res.Deleted != 1 {
                t.Fatalf("a NULL-stamped row must lose to its tombstone: %+v", res)
        }

        // (5) The project cascade sweeps the family (the S04 cascade law): a
        // project tombstone removes its tasks + payments with the project row —
        // the server writes no per-child tombstones in the cascade.
        sweep := DeltaPage{Tombstones: []DeltaTombstone{
                {Entity: "project", EntityID: "pc1", DeletedAt: "2026-12-11T00:00:00.000Z"},
        }}
        if _, err := s.ApplyDeltaPage(ctx, "clients", "2026-12-11T00:00:00.000Z", sweep, true); err != nil {
                t.Fatalf("project sweep: %v", err)
        }
        for _, q := range []struct{ want, sql string }{
                {"the project gone", `SELECT COUNT(*) FROM projects WHERE id = 'pc1'`},
                {"the project's client tasks gone", `SELECT COUNT(*) FROM tasks WHERE project_id = 'pc1'`},
                {"the project's payments gone", `SELECT COUNT(*) FROM payments WHERE project_id = 'pc1'`},
        } {
                var n int
                if err := s.db.QueryRowContext(ctx, q.sql).Scan(&n); err != nil || n != 0 {
                        t.Fatalf("%s: %d (err %v)", q.want, n, err)
                }
        }

        // (6) The truly-unmirrored stay ignored (the M16 amendment, the
        // decision-148 class: the pre-M16 assert pinned backlog_doc inside
        // the ignored set — the v10 mirror flipped the kind to APPLY, and the
        // assert moves WITH its reason line, never weakened; the backlog_doc
        // flip's own proof is TestApplyDeltaReportsTombstones below):
        // everything outside tombstoneTable still falls to the ignored
        // default arm.
        noise := DeltaPage{Tombstones: []DeltaTombstone{
                {Entity: "mcp_action", EntityID: "x2", DeletedAt: "2026-12-11T00:00:00.000Z"},
                {Entity: "user", EntityID: "x3", DeletedAt: "2026-12-11T00:00:00.000Z"},
        }}
        if res, err := s.ApplyDeltaPage(ctx, "clients", "2026-12-11T00:00:00.000Z", noise, true); err != nil {
                t.Fatalf("noise apply: %v", err)
        } else if res.Deleted != 0 {
                t.Fatalf("unmirrored kinds must stay ignored: %+v", res)
        }
}

func TestApplyDeltaReportsTombstones(t *testing.T) {
        ctx := context.Background()
        s := openDeltaTestStore(t)

        // The fixture: one reports project, two hurdles, two backlog docs —
        // served rows shaped exactly as the wire decodes them.
        seed := DeltaPage{Upserts: map[string][]map[string]any{
                "projects": {projectRow("pr1", "2026-12-01T00:00:00.000Z")},
                "hurdles": {
                        hurdleRow("rh1", "pr1", "unblock the API key", "2026-12-02T00:00:00.000Z"),
                        hurdleRow("rh2", "pr1", "review the contract", "2026-12-02T00:00:00.000Z"),
                },
                "backlog_docs": {
                        backlogDocRow("rb1", "pr1", "The next quarter plan", "2026-12-02T00:00:00.000Z"),
                        backlogDocRow("rb2", "pr1", "The hiring checklist", "2026-12-02T00:00:00.000Z"),
                },
        }}
        if _, err := s.ApplyDeltaPage(ctx, "reports", "2026-12-02T00:00:00.000Z", seed, true); err != nil {
                t.Fatalf("reports seed: %v", err)
        }
        if n, _ := s.CountRows(ctx, "hurdles"); n != 2 {
                t.Fatalf("hurdles seeded = %d, want 2", n)
        }
        if n, _ := s.CountRows(ctx, "backlog_docs"); n != 2 {
                t.Fatalf("backlog_docs seeded = %d, want 2", n)
        }

        // (1) THE FLIP: a `hurdle` tombstone APPLIES — the mirrored blocker
        // row goes (pre-M16 the kind fell to the ignored default arm; the
        // M16 source round wrote the same-tx seam). Not scope-filtered: this
        // page claims the KANBAN scope, the tombstone rides it anyway
        // (SYNC.md §4's law — exactly what the live wire proved in the web
        // half: the six-scope pull served the hurdle tombstone too).
        kanbanPage := DeltaPage{Tombstones: []DeltaTombstone{
                {Entity: "hurdle", EntityID: "rh1", DeletedAt: "2026-12-05T00:00:00.000Z"},
        }}
        res, err := s.ApplyDeltaPage(ctx, "kanban", "2026-12-06T00:00:00.000Z", kanbanPage, true)
        if err != nil {
                t.Fatalf("hurdle tombstone apply: %v", err)
        }
        if res.Deleted != 1 {
                t.Fatalf("the hurdle tombstone must APPLY (the M16 flip): %+v", res)
        }
        if n, _ := s.CountRows(ctx, "hurdles"); n != 1 {
                t.Fatalf("hurdles after the hurdle tombstone = %d, want 1", n)
        }

        // (2) The `backlog_doc` twin — the S04-era kind's APPLY arm (the
        // family's table existed only since v10).
        reportsPage := DeltaPage{Tombstones: []DeltaTombstone{
                {Entity: "backlog_doc", EntityID: "rb1", DeletedAt: "2026-12-05T00:00:00.000Z"},
        }}
        res, err = s.ApplyDeltaPage(ctx, "reports", "2026-12-06T00:00:00.000Z", reportsPage, true)
        if err != nil {
                t.Fatalf("backlog_doc tombstone apply: %v", err)
        }
        if res.Deleted != 1 {
                t.Fatalf("the backlog_doc tombstone must APPLY: %+v", res)
        }
        if n, _ := s.CountRows(ctx, "backlog_docs"); n != 1 {
                t.Fatalf("backlog_docs after the backlog_doc tombstone = %d, want 1", n)
        }

        // (3) The 0077 null window (the honest-era semantics, the 0061/0007
        // class): a hurdle row whose updated_at is still NULL (created
        // between the migration and the code deploy — never re-stamped) holds
        // no own moment, so ANY tombstone for it wins.
        nulls := DeltaPage{Upserts: map[string][]map[string]any{
                "hurdles": {{
                        "id": "rh3", "project_id": "pr1", "text": "pre-stamp era row", "status": "open",
                        "sort_order": float64(0), "created_at": "2026-12-01T00:00:00.000Z",
                        "solved_at": nil, "updated_at": nil,
                }},
        }}
        if _, err := s.ApplyDeltaPage(ctx, "reports", "2026-12-09T00:00:00.000Z", nulls, true); err != nil {
                t.Fatalf("null-stamp seed: %v", err)
        }
        win := DeltaPage{Tombstones: []DeltaTombstone{
                {Entity: "hurdle", EntityID: "rh3", DeletedAt: "2026-12-09T00:00:00.000Z"},
        }}
        res, err = s.ApplyDeltaPage(ctx, "reports", "2026-12-10T00:00:00.000Z", win, true)
        if err != nil {
                t.Fatalf("null-stamp tombstone apply: %v", err)
        }
        if res.Deleted != 1 {
                t.Fatalf("a NULL-stamped hurdle must lose to its tombstone: %+v", res)
        }

        // (4) The project cascade sweeps the family (the S04 cascade law): a
        // project tombstone removes its hurdles + backlog_docs with the
        // project row — the server writes no per-child tombstones in the
        // cascade.
        sweep := DeltaPage{Tombstones: []DeltaTombstone{
                {Entity: "project", EntityID: "pr1", DeletedAt: "2026-12-11T00:00:00.000Z"},
        }}
        if _, err := s.ApplyDeltaPage(ctx, "reports", "2026-12-11T00:00:00.000Z", sweep, true); err != nil {
                t.Fatalf("project sweep: %v", err)
        }
        for _, q := range []struct{ want, sql string }{
                {"the project gone", `SELECT COUNT(*) FROM projects WHERE id = 'pr1'`},
                {"the project's hurdles gone", `SELECT COUNT(*) FROM hurdles WHERE project_id = 'pr1'`},
                {"the project's backlog docs gone", `SELECT COUNT(*) FROM backlog_docs WHERE project_id = 'pr1'`},
        } {
                var n int
                if err := s.db.QueryRowContext(ctx, q.sql).Scan(&n); err != nil || n != 0 {
                        t.Fatalf("%s: %d (err %v)", q.want, n, err)
                }
        }
}

// TestApplyDeltaCanvasTombstones — the M17 flip (the canvas round's desktop
// half): the 7-day sweep's canvas_element tombstone APPLIES against the v11
// mirror. Four arms:
//
//	(1) THE FLIP: a sweep tombstone deletes a STALE LIVE row (the
//	    missed-window desktop converges — the round's whole point);
//	(2) the newer-local-wins: a local row newer than the tombstone's moment
//	    survives (the resurrect semantic — the web's own long-offline flush);
//	(3) the delete echo: a deleted=1 row at the tombstone's own moment stays
//	    (the accepted invisible residue class, SYNC.md §4);
//	(4) the dirty interplay: a queued canvas_element.sync op on a
//	    newer-than-tombstone row survives with its op intact (the drain
//	    ships it; the server resurrects).
func TestApplyDeltaCanvasTombstones(t *testing.T) {
	ctx := context.Background()
	s := openDeltaTestStore(t)

	// The fixture: three canvas elements, both boards — the stale live row,
	// the newer local row, and the soft-deleted echo row.
	seed := DeltaPage{Upserts: map[string][]map[string]any{
		"projects": {projectRow("pc1", "2026-12-01T00:00:00.000Z")},
		"canvas_elements": {
			canvasElementRow("ce1", "", "stale live element", "2026-12-01T00:00:00.000Z"),
			canvasElementRow("ce2", "", "newer local element", "2026-12-05T00:00:00.000Z"),
			func() map[string]any {
				row := canvasElementRow("ce3", "", "soft-deleted echo", "2026-12-01T00:00:00.000Z")
				row["deleted"] = float64(1)
				return row
			}(),
		},
	}}
	if _, err := s.ApplyDeltaPage(ctx, "canvas", "2026-12-05T00:00:00.000Z", seed, true); err != nil {
		t.Fatalf("canvas seed: %v", err)
	}
	if n, _ := s.CountRows(ctx, "canvas_elements"); n != 3 {
		t.Fatalf("canvas_elements seeded = %d, want 3", n)
	}

	// (1) THE FLIP: the sweep's tombstone (the soft-delete moment — the
	// row's own updated_at) deletes the STALE LIVE row (ce1 holds
	// 2026-12-01 < the tombstone's moment). Not scope-filtered: this page
	// claims the kanban scope, the tombstone rides it anyway (SYNC.md §4).
	kanbanPage := DeltaPage{Tombstones: []DeltaTombstone{
		{Entity: "canvas_element", EntityID: "ce1", DeletedAt: "2026-12-03T00:00:00.000Z"},
	}}
	res, err := s.ApplyDeltaPage(ctx, "kanban", "2026-12-06T00:00:00.000Z", kanbanPage, true)
	if err != nil {
		t.Fatalf("canvas tombstone apply: %v", err)
	}
	if res.Deleted != 1 {
		t.Fatalf("the canvas_element tombstone must APPLY (the M17 flip): %+v", res)
	}

	// (2) The newer-local-wins: the same sweep moment cannot delete a row
	// the local user edited PAST it (2026-12-05 > 2026-12-03) — the queued
	// flush would resurrect it server-side (the web's own semantic).
	newerPage := DeltaPage{Tombstones: []DeltaTombstone{
		{Entity: "canvas_element", EntityID: "ce2", DeletedAt: "2026-12-03T00:00:00.000Z"},
	}}
	if _, err := s.ApplyDeltaPage(ctx, "canvas", "2026-12-06T00:00:00.000Z", newerPage, true); err != nil {
		t.Fatalf("newer-local apply: %v", err)
	}
	if n, _ := s.CountRows(ctx, "canvas_elements"); n != 2 {
		t.Fatalf("the newer local element must survive its older tombstone: %d rows left", n)
	}

	// (3) The delete echo: ce3's soft-delete moment (2026-12-01, its
	// updated_at) equals the tombstone's own moment — the row stays as the
	// accepted invisible residue (it carries its own moment; the trash is
	// visible state, never the void).
	echoPage := DeltaPage{Tombstones: []DeltaTombstone{
		{Entity: "canvas_element", EntityID: "ce3", DeletedAt: "2026-12-01T00:00:00.000Z"},
	}}
	res, err = s.ApplyDeltaPage(ctx, "canvas", "2026-12-07T00:00:00.000Z", echoPage, true)
	if err != nil {
		t.Fatalf("echo apply: %v", err)
	}
	if res.Deleted != 0 {
		t.Fatalf("the delete echo must keep its own row (the residue class): %+v", res)
	}

	// (4) The dirty interplay: a queued canvas_element.sync op (the Lane B
	// arm's shape — the payload the batch wraps) on a row newer than the
	// tombstone survives WITH its op (the drain owns the resurrect).
	if err := s.EnqueueCoalesced(ctx, OutboxOp{
		Op: "POST", Entity: "canvas_element.sync", EntityID: "ce2",
		Payload: `{"elements":[{"id":"ce2","type":"sticky","x":42,"y":20,"color":"#a5f3fc","content":"newer local element","z_index":0,"deleted":0,"locked":0,"board":"canvas","created_at":"2026-12-05T00:00:00.000Z","updated_at":"2026-12-05T00:00:00.000Z"}]}`,
		BaseUpdatedAt: "2026-12-05T00:00:00.000Z",
	}); err != nil {
		t.Fatalf("enqueue the canvas sync op: %v", err)
	}
	dirtyPage := DeltaPage{Tombstones: []DeltaTombstone{
		{Entity: "canvas_element", EntityID: "ce2", DeletedAt: "2026-12-03T00:00:00.000Z"},
	}}
	if _, err := s.ApplyDeltaPage(ctx, "canvas", "2026-12-08T00:00:00.000Z", dirtyPage, true); err != nil {
		t.Fatalf("dirty interplay apply: %v", err)
	}
	if n, _ := s.CountRows(ctx, "canvas_elements"); n != 2 {
		t.Fatalf("the dirty newer element must still survive: %d rows left", n)
	}
	ops, err := s.ListOutbox(ctx)
	if err != nil || len(ops) != 1 {
		t.Fatalf("the queued sync op must survive the older tombstone: %d ops (err %v)", len(ops), err)
	}
}

// TestApplyDeltaCanvasConflictModel — the document-table conflict model's two
// apply arms (RECON §49's recorded design, the LWW contract):
//
//	(1) the keep-local arm: a queued canvas_element.sync op whose base is
//	    the served row's equal-or-newer moment keeps the LOCAL row (the
//	    skip — the drain ships the local truth; the server's LWW accepts
//	    it);
//	(2) the LWW-verdict arm: a queued op whose base the served row moved
//	    PAST converges to the server row (the local edit lost LWW — the
//	    same verdict the web's own long-offline flush suffers), the moot
//	    op DROPS in the same apply, and the row is named ChangedOnServer.
func TestApplyDeltaCanvasConflictModel(t *testing.T) {
	ctx := context.Background()
	s := openDeltaTestStore(t)

	seed := DeltaPage{Upserts: map[string][]map[string]any{
		"projects": {projectRow("pc2", "2026-12-01T00:00:00.000Z")},
		"canvas_elements": {
			canvasElementRow("ck1", "", "kept local truth", "2026-12-05T00:00:00.000Z"),
			canvasElementRow("ck2", "", "lost local truth", "2026-12-05T00:00:00.000Z"),
		},
	}}
	if _, err := s.ApplyDeltaPage(ctx, "canvas", "2026-12-05T00:00:00.000Z", seed, true); err != nil {
		t.Fatalf("conflict seed: %v", err)
	}

	// Two queued ops, both base 2026-12-05 (the local truths' own moments).
	mustEnqueue := func(id string) {
		t.Helper()
		if err := s.EnqueueCoalesced(ctx, OutboxOp{
			Op: "POST", Entity: "canvas_element.sync", EntityID: id,
			Payload: `{"elements":[{"id":"` + id + `","type":"sticky","x":99,"y":20,"color":"#a5f3fc","content":"local edit","z_index":0,"deleted":0,"locked":0,"board":"canvas","created_at":"2026-12-05T00:00:00.000Z","updated_at":"2026-12-05T00:00:00.000Z"}]}`,
			BaseUpdatedAt: "2026-12-05T00:00:00.000Z",
		}); err != nil {
			t.Fatalf("enqueue %s: %v", id, err)
		}
	}
	mustEnqueue("ck1")
	mustEnqueue("ck2")

	// ck1's server row moved to 12-04 (OLDER than the local 12-05 truth):
	// the keep-local arm — SkippedDirty, the op stays queued.
	older := DeltaPage{Upserts: map[string][]map[string]any{
		"canvas_elements": {
			canvasElementRow("ck1", "", "server older edit", "2026-12-04T00:00:00.000Z"),
		},
	}}
	res, err := s.ApplyDeltaPage(ctx, "canvas", "2026-12-06T00:00:00.000Z", older, true)
	if err != nil {
		t.Fatalf("older apply: %v", err)
	}
	if res.SkippedDirty != 1 || res.Upserted != 0 {
		t.Fatalf("an older served row must keep the local truth: %+v", res)
	}

	// ck2's server row moved to 12-07 (NEWER than the local base): the
	// LWW-verdict arm — the server row applies, the moot op drops, the row
	// is named ChangedOnServer.
	newer := DeltaPage{Upserts: map[string][]map[string]any{
		"canvas_elements": {
			canvasElementRow("ck2", "", "server newer edit", "2026-12-07T00:00:00.000Z"),
		},
	}}
	res, err = s.ApplyDeltaPage(ctx, "canvas", "2026-12-07T00:00:00.000Z", newer, true)
	if err != nil {
		t.Fatalf("newer apply: %v", err)
	}
	if res.Upserted != 1 || res.SkippedDirty != 0 || len(res.ChangedOnServer) != 1 {
		t.Fatalf("a newer served row must converge the mirror + drop the moot op: %+v", res)
	}
	var content string
	if err := s.db.QueryRowContext(ctx, `SELECT content FROM canvas_elements WHERE id = 'ck2'`).Scan(&content); err != nil || content != "server newer edit" {
		t.Fatalf("the LWW loser must hold the server's newer truth: %q (err %v)", content, err)
	}
	ops, err := s.ListOutbox(ctx)
	if err != nil || len(ops) != 1 || ops[0].EntityID != "ck1" {
		t.Fatalf("the moot op must drop with its verdict: %d ops (err %v)", len(ops), err)
	}
}
