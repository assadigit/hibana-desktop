package sync

import (
	"reflect"
	"testing"
)

// scope_vocab_test.go — the pull-scope extension's drift gate (M13's law,
// amended by M16, amended again by M17, amended again by M22, amended again
// by THE TWIN PORT): the desktop's scope vocabulary pins to the server's
// canonical order (hibana-source src/services/sync/delta.ts's SYNC_SCOPES at
// the pin 00729f56). `linkdump` rides LAST after `scratch` (the twin port's
// rungs) after `detail` (M22) after `canvas` (M17) after `reports` (M16)
// after `clients` (M13) — decision 149b's contract, two more rungs: every
// pre-port desktop's explicit nine-scope pulls and cursors stay valid
// verbatim, and the csv the desktop sends is byte-compatible with the order
// the server appends its own tenth + eleventh scopes in. The live arm (the
// server's absent-scope answer naming all eleven families) rides the twin
// port's scenario battery against the real server at SYNC_REF.

// TestSyncScopesVocabularyPinsTheServersCanonicalOrder is the static half of
// the drift gate: the exact eleven members, the exact order, `linkdump`
// last, `scratch` tenth.
func TestSyncScopesVocabularyPinsTheServersCanonicalOrder(t *testing.T) {
	want := []string{"projects", "kanban", "todo", "notes", "ideas", "clients", "reports", "canvas", "detail", "scratch", "linkdump"}
	if !reflect.DeepEqual(SyncScopes, want) {
		t.Fatalf("SyncScopes = %v\nwant exactly %v (the server's delta.ts SYNC_SCOPES at 00729f56 — `scratch` tenth + `linkdump` appended LAST per decision 149b, the twin-port rungs)", SyncScopes, want)
	}
	if SyncScopes[len(SyncScopes)-1] != "linkdump" {
		t.Fatalf("linkdump must ride LAST (pre-port pulls stay valid verbatim), got %v", SyncScopes)
	}
	if SyncScopes[len(SyncScopes)-2] != "scratch" {
		t.Fatalf("scratch must ride TENTH (the server's own canonical order), got %v", SyncScopes)
	}
	// The first nine are the pre-port vocabulary verbatim — the order the
	// live wire validated on both workers in M22's own web half (the
	// nine-scope pull verbatim, append-last).
	pre := SyncScopes[:len(SyncScopes)-2]
	if !reflect.DeepEqual(pre, []string{"projects", "kanban", "todo", "notes", "ideas", "clients", "reports", "canvas", "detail"}) {
		t.Fatalf("the pre-port prefix moved: %v — decision 149b forbids reordering it", pre)
	}
}
