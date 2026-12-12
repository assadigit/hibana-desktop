package sync

import (
	"reflect"
	"testing"
)

// scope_vocab_test.go — the M13 pull-scope extension's drift gate: the
// desktop's scope vocabulary pins to the server's canonical order (hibana-
// source src/services/sync/delta.ts's SYNC_SCOPES). `clients` rides LAST —
// decision 149b's contract: every pre-M13 desktop's explicit five-scope
// pulls and cursors stay valid verbatim, and the csv the desktop sends is
// byte-compatible with the order the server appends its own sixth scope in.
// The live arm (the server's absent-scope answer naming all six) rides the
// M13 scenario battery against the real server at SYNC_REF.

// TestSyncScopesVocabularyPinsTheServersCanonicalOrder is the static half of
// the drift gate: the exact six members, the exact order, `clients` last.
func TestSyncScopesVocabularyPinsTheServersCanonicalOrder(t *testing.T) {
	want := []string{"projects", "kanban", "todo", "notes", "ideas", "clients"}
	if !reflect.DeepEqual(SyncScopes, want) {
		t.Fatalf("SyncScopes = %v\nwant exactly %v (the server's delta.ts SYNC_SCOPES — `clients` appended LAST per decision 149b)", SyncScopes, want)
	}
	if SyncScopes[len(SyncScopes)-1] != "clients" {
		t.Fatalf("clients must ride LAST (pre-M13 pulls stay valid verbatim), got %v", SyncScopes)
	}
	// The first five are the pre-M13 vocabulary verbatim — the order the
	// live wire already validated 19/19 on both workers in M12.
	pre := SyncScopes[:len(SyncScopes)-1]
	if !reflect.DeepEqual(pre, []string{"projects", "kanban", "todo", "notes", "ideas"}) {
		t.Fatalf("the pre-M13 prefix moved: %v — decision 149b forbids reordering it", pre)
	}
}
