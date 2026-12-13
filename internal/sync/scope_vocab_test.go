package sync

import (
	"reflect"
	"testing"
)

// scope_vocab_test.go — the pull-scope extension's drift gate (M13's law,
// amended by M16): the desktop's scope vocabulary pins to the server's
// canonical order (hibana-source src/services/sync/delta.ts's SYNC_SCOPES).
// `reports` rides LAST (M16) after `clients` (M13) — decision 149b's
// contract, one rung further: every pre-M16 desktop's explicit six-scope
// pulls and cursors stay valid verbatim, and the csv the desktop sends is
// byte-compatible with the order the server appends its own seventh scope
// in. The live arm (the server's absent-scope answer naming all seven)
// rides the M16 scenario battery against the real server at SYNC_REF.

// TestSyncScopesVocabularyPinsTheServersCanonicalOrder is the static half of
// the drift gate: the exact seven members, the exact order, `reports` last.
func TestSyncScopesVocabularyPinsTheServersCanonicalOrder(t *testing.T) {
	want := []string{"projects", "kanban", "todo", "notes", "ideas", "clients", "reports"}
	if !reflect.DeepEqual(SyncScopes, want) {
		t.Fatalf("SyncScopes = %v\nwant exactly %v (the server's delta.ts SYNC_SCOPES — `reports` appended LAST per decision 149b, the M16 rung)", SyncScopes, want)
	}
	if SyncScopes[len(SyncScopes)-1] != "reports" {
		t.Fatalf("reports must ride LAST (pre-M16 pulls stay valid verbatim), got %v", SyncScopes)
	}
	// The first six are the pre-M16 vocabulary verbatim — the order the
	// live wire validated on both workers in M16's own web half (the
	// six-scope pull verbatim, append-last).
	pre := SyncScopes[:len(SyncScopes)-1]
	if !reflect.DeepEqual(pre, []string{"projects", "kanban", "todo", "notes", "ideas", "clients"}) {
		t.Fatalf("the pre-M16 prefix moved: %v — decision 149b forbids reordering it", pre)
	}
}
