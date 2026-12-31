package langphp

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/lang"
)

// TestDoctrineReceiverCoverage compares each registered role with
// independently expected spellings. ObjectManager issues a handle
// even though storage is not available on it.
func TestDoctrineReceiverCoverage(t *testing.T) {
	want := map[string][]string{
		"PHPDoctrineReceiver":        {strings.ToLower(receiverConnection), strings.ToLower(receiverConcrete), strings.ToLower(receiverManager), strings.ToLower(receiverRegistry), strings.ToLower(receiverObject)},
		"PHPDoctrineRepositoryBase":  {`doctrine\bundle\doctrinebundle\repository\serviceentityrepository`, `doctrine\orm\entityrepository`},
		"PHPDoctrineManagerProperty": {"_em"},
		"PHPDoctrineStorageMethod":   {"flush", "persist", "remove"},
	}
	for _, row := range analysispacks.DeclaredTables() {
		names, ok := want[row.Row]
		if !ok || row.Language != lang.PHP {
			continue
		}
		if row.Tag != "sql" || !slices.Equal(names, row.Names) {
			t.Fatalf("unexpected declaration %+v", row)
		}
		delete(want, row.Row)
	}
	if len(want) > 0 {
		t.Fatalf("missing registrations %v", want)
	}
	for name, handle := range map[string]string{
		receiverManager: "doctrine_manager", receiverConcrete: "doctrine_manager",
		receiverObject: "doctrine_manager", receiverConnection: "doctrine_connection",
		receiverRegistry: "doctrine_registry", "Other": "", "": "",
	} {
		eligible := name == receiverManager || name == receiverConcrete
		key := strings.ToLower(name)
		if row := doctrineClass(name); row.EntityManager != eligible || row.Handle != handle {
			t.Fatalf("class %q", name)
		}
		if n := testing.AllocsPerRun(100, func() {
			if doctrineClass(key).EntityManager != eligible {
				t.Fatal("wrong eligibility")
			}
		}); n != 0 {
			t.Fatalf("folded class lookup allocated %g", n)
		}
	}
}
