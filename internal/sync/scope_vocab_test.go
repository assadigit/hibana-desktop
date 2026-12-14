package sync

import (
	"reflect"
	"testing"
)

// scope_vocab_test.go — the pull-scope extension's drift gate (M13's law,
// amended by M16, amended again by M17, amended again by M22): the desktop's
// scope vocabulary pins to the server's canonical order (hibana-source
// src/services/sync/delta.ts's SYNC_SCOPES). `detail` rides LAST (M22) after
// `canvas` (M17) after `reports` (M16) after `clients` (M13) — decision
// 149b's contract, one rung further: every pre-M22 desktop's explicit
// eight-scope pulls and cursors stay valid verbatim, and the csv the desktop
// sends is byte-compatible with the order the server appends its own ninth
// scope in. The live arm (the server's absent-scope answer naming all nine
// families) rides the M22 scenario battery against the real server at
// SYNC_REF.

// TestSyncScopesVocabularyPinsTheServersCanonicalOrder is the static half of
// the drift gate: the exact nine members, the exact order, `detail` last.
func TestSyncScopesVocabularyPinsTheServersCanonicalOrder(t *testing.T) {
	want := []string{"projects", "kanban", "todo", "notes", "ideas", "clients", "reports", "canvas", "detail"}
	if !reflect.DeepEqual(SyncScopes, want) {
		t.Fatalf("SyncScopes = %v\nwant exactly %v (the server's delta.ts SYNC_SCOPES — `detail` appended LAST per decision 149b, the M22 rung)", SyncScopes, want)
	}
	if SyncScopes[len(SyncScopes)-1] != "detail" {
		t.Fatalf("detail must ride LAST (pre-M22 pulls stay valid verbatim), got %v", SyncScopes)
	}
	// The first eight are the pre-M22 vocabulary verbatim — the order the
	// live wire validated on both workers in M17's own web half (the
	// eight-scope pull verbatim, append-last).
	pre := SyncScopes[:len(SyncScopes)-1]
	if !reflect.DeepEqual(pre, []string{"projects", "kanban", "todo", "notes", "ideas", "clients", "reports", "canvas"}) {
		t.Fatalf("the pre-M22 prefix moved: %v — decision 149b forbids reordering it", pre)
	}
}
