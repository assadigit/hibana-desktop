package sync

import (
	"reflect"
	"testing"
)

// scope_vocab_test.go — the pull-scope extension's drift gate (M13's law,
// amended by M16, amended again by M17): the desktop's scope vocabulary pins
// to the server's canonical order (hibana-source src/services/sync/delta.ts's
// SYNC_SCOPES). `canvas` rides LAST (M17) after `reports` (M16) after
// `clients` (M13) — decision 149b's contract, one rung further: every
// pre-M17 desktop's explicit seven-scope pulls and cursors stay valid
// verbatim, and the csv the desktop sends is byte-compatible with the order
// the server appends its own eighth scope in. The live arm (the server's
// absent-scope answer naming all eight families) rides the M17 scenario
// battery against the real server at SYNC_REF.

// TestSyncScopesVocabularyPinsTheServersCanonicalOrder is the static half of
// the drift gate: the exact eight members, the exact order, `canvas` last.
func TestSyncScopesVocabularyPinsTheServersCanonicalOrder(t *testing.T) {
	want := []string{"projects", "kanban", "todo", "notes", "ideas", "clients", "reports", "canvas"}
	if !reflect.DeepEqual(SyncScopes, want) {
		t.Fatalf("SyncScopes = %v\nwant exactly %v (the server's delta.ts SYNC_SCOPES — `canvas` appended LAST per decision 149b, the M17 rung)", SyncScopes, want)
	}
	if SyncScopes[len(SyncScopes)-1] != "canvas" {
		t.Fatalf("canvas must ride LAST (pre-M17 pulls stay valid verbatim), got %v", SyncScopes)
	}
	// The first seven are the pre-M17 vocabulary verbatim — the order the
	// live wire validated on both workers in M16's own web half (the
	// seven-scope pull verbatim, append-last).
	pre := SyncScopes[:len(SyncScopes)-1]
	if !reflect.DeepEqual(pre, []string{"projects", "kanban", "todo", "notes", "ideas", "clients", "reports"}) {
		t.Fatalf("the pre-M17 prefix moved: %v — decision 149b forbids reordering it", pre)
	}
}
