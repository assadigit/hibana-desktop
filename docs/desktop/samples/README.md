# docs/desktop/samples — Lane B endpoint samples (S03)

Request/response samples for every **Lane B** endpoint family (spec §9.2 plus the
island read sites in RECON.md §1.2), captured from a real hibana-source server
booted by `scripts/localnode/` — the same harness the differential contract
tests (S15+) and UI probes ride.

## The files

| File | Area | Samples | Families covered |
|---|---|---|---|
| `kanban.json` | Kanban island | 55 | board read (+`?lean=1`), switcher list, project CRUD/patch/archive/unarchive/halt/revive/note/restore, dev task CRUD/reorder/labels/deps/archive-done/clear-done/delete, labels (create/rename/recolor/merge/delete), sprints (doc/PATCH/start/pause/resume/finish/reopen/create/delete), strategies, categories (global + per-project attach), archives (list/restore/hard delete), screenshots (list/upload/file/delete/mass delete) |
| `todo.json` | To-do (sadhana) | 28 | board read (JSON + htmx fragment), task create/patch/complete/uncomplete/move/reorder/edit-form, quadrant quick-add/rename/reorder/rename-form, focus, journal notes + updates (list/add/edit/delete ×2 paths), archive (list/purge), soft/hard delete + restore, recur-history delete |
| `notes.json` | Notes | 32 | quick notes (widget JSON + htmx, create/patch, checklist items add/toggle/delete, reorder, move-to-idea, soft delete + restore, archive read, attach + attach-picker), vault (bootstrap, folders create/rename/delete, notes list/all+trash/get/patch/duplicate/reorder/export.md/soft-delete/restore/purge, import sparks + quicknotes) |
| `ideas.json` | Ideas (sparks) | 15 | project list, spark create-into-folder/patch/promote/soft delete, duplicate-check hit+miss, spark folders create/rename/banner-set/banner-file/banner-delete/delete, spark screenshots list |
| `chrome.json` | Chrome | 5 | `/api/nav`, `/api/auth/me`, `/api/notifications`, login + logout (the bridge round-trips) |

135 samples total, every response 2xx at capture time, against
`assadigit/hibana-source` @ `e3117752` (the `source.ref` field in each file
records the ref at capture; re-capture after server changes).

## How they were captured

```
node scripts/localnode/capture-samples.mjs --src <hibana-source checkout>
```

The script boots `localnode` (fresh temp SQLite DB, free port, the fixture user
below, the four-area fixtures seeded **through the real API**), walks the
manifest inside it, and writes the five JSON files. Re-run it whenever
hibana-source's Lane B surface moves (S04–S06) and re-curate `PARITY.md` from the
diff. The manifests are pure data in the script; the per-sample `note` fields
carry the response-shape quirks the first capture run surfaced (sprint
draft-gate, revive preconditions, reorder shapes, purge-on-trash-only, …).

## Sample contract

- `variant`: `json` = the canonical sample (the differential normalizer
  consumes JSON, spec §14.2); `htmx` = the fragment flow where the bundled
  pages drive fragments (`HX-Request: true`). One endpoint
  (`GET /api/sadhana/tasks/:id/updates`) answers HTML **unconditionally** —
  captured as-is, noted in its `note`.
- Fixture ids and timestamps in the samples are the actual capture-run values
  (meaningless outside that throwaway DB); the differential harness
  normalizes ids/timestamps/unordered sets per documented rules (spec §14.2).
- Binary bodies (media files) are recorded as `{__binary, contentType, bytes,
  sha256}` — never as content. Text bodies over 16 KB are truncated to
  `{__truncated, bytes, text}`.
- `response.headers` carries the normalized subset (content-type, cache-control,
  etag, location, x-etabuster) plus `set-cookie`, whose VALUE is always
  redacted.

## Secrets policy

The only credentials in these files are the **fixture** pair —
`bench@local.test` / `localnode-fixture-password` — seeded by `localnode` into
a throwaway SQLite DB that dies with the capture run. No real tokens, no real
account material, and no session-cookie values (redacted everywhere) ever
appear here. Never capture samples against a real account.
