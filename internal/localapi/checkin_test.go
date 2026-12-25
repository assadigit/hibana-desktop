package localapi

// checkin_test.go — the P&T D1 check-in write arm's own battery (the
// S16 write-endpoint shape): the response JSON is the server's own bytes
// ({"ok":true,"lastCheckedAt":"…"}), the stamp lands on the mirror's row
// ONLY (updated_at untouched), the outbox op queues for the drain, and the
// foreign id answers the server's not_found shape.

import (
        "context"
        "encoding/json"
        "net/http"
        "strings"
        "testing"

        "hibana/desktop/internal/store"
)

func TestProjectCheckInEndpoint(t *testing.T) {
        s := seedMirror(t)
        reg := New(s)
        ctx := context.Background()

        // (1) the foreign/missing id: the server's errJson shape, not a bare 404
        // page (the registry's notFound keeps the family's own grammar).
        rec := writeReq(t, reg, http.MethodPost, "/api/projects/p-missing/check-in", "")
        if rec.Code != http.StatusNotFound {
                t.Fatalf("missing project: status = %d (want 404)", rec.Code)
        }
        if got := strings.TrimSpace(rec.Body.String()); !strings.Contains(got, `"not_found"`) {
                t.Fatalf("missing project: body = %q (want the not_found error shape)", got)
        }

        // (2) the owned id: the server's JSON byte-shape + the stamp + the op.
        before := readProjectRow(t, s, "p1", "updated_at")
        rec = writeReq(t, reg, http.MethodPost, "/api/projects/p1/check-in", "")
        if rec.Code != http.StatusOK {
                t.Fatalf("check-in: status = %d body %s", rec.Code, rec.Body.String())
        }
        var body struct {
                OK            bool   `json:"ok"`
                LastCheckedAt string `json:"lastCheckedAt"`
        }
        if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
                t.Fatalf("the response must be the server's own JSON: %v (%s)", err, rec.Body.String())
        }
        if !body.OK || !strings.HasPrefix(body.LastCheckedAt, "20") || !strings.Contains(body.LastCheckedAt, "T") {
                t.Fatalf("the response shape = %+v (want ok + an ISO lastCheckedAt)", body)
        }
        var stamp string
        if err := s.DB().QueryRowContext(ctx,
                `SELECT last_checked_at FROM projects WHERE id = 'p1'`).Scan(&stamp); err != nil || stamp == "" {
                t.Fatalf("the mirror's stamp must land (got %q err %v)", stamp, err)
        }
        if stamp != body.LastCheckedAt {
                t.Fatalf("the stamped value must equal the response's (%q vs %q)", stamp, body.LastCheckedAt)
        }
        after := readProjectRow(t, s, "p1", "updated_at")
        if after != before {
                t.Fatalf("updated_at must stay untouched (before %q after %q)", before, after)
        }
        var ops int
        if err := s.DB().QueryRowContext(ctx,
                `SELECT COUNT(*) FROM outbox WHERE entity = 'project.checkin' AND entity_id = 'p1'`).Scan(&ops); err != nil || ops != 1 {
                t.Fatalf("exactly one queued check-in op (got %d err %v)", ops, err)
        }

        // (3) the cold mirror keeps the passthrough (the G8 law — every write
        // family's gate): a cold registry declines, Lane C answers the live one.
        cold, err := store.Open(t.TempDir() + "/mirror.db")
        if err != nil {
                t.Fatalf("cold store: %v", err)
        }
        t.Cleanup(func() { cold.Close() })
        coldReg := New(cold)
        if rec := writeReq(t, coldReg, http.MethodPost, "/api/projects/p1/check-in", ""); rec.Code != -1 {
                t.Fatalf("a cold mirror must pass through (got %d)", rec.Code)
        }
}

// readProjectRow reads one column of the projects row (the test's own
// single-purpose helper — never a SELECT *).
func readProjectRow(t *testing.T, s *store.Store, id, col string) string {
        t.Helper()
        var v *string
        if err := s.DB().QueryRowContext(context.Background(),
                `SELECT `+col+` FROM projects WHERE id = ?`, id).Scan(&v); err != nil {
                t.Fatalf("read %s: %v", col, err)
        }
        if v == nil {
                return ""
        }
        return *v
}
