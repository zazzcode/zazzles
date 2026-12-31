package langjava

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/lang"
)

// TestJavaEntryCoverage checks the complete key set for each role.
// RequestMapping must be tested independently on methods and classes.
func TestJavaEntryCoverage(t *testing.T) {
	want := map[string][]string{
		"entry/JavaHandlerAnnotation": {"Delete", "DeleteMapping", "Get", "GetMapping", "Patch", "PatchMapping", "Post", "PostMapping", "Put", "PutMapping", "RequestMapping"},
		"entry/JavaClassAnnotation":   {"Controller", "RequestMapping", "RestController", "WebServlet"},
		"entry/JavaServletHandler":    {"doGet", "doPost"},
		"input/JavaInputAnnotation":   {"Header", "QueryValue", "RequestHeader", "RequestParam"},
	}
	for _, table := range analysispacks.DeclaredTables() {
		if table.Language != lang.Java {
			continue
		}
		role := string(table.Tag) + "/" + table.Row
		if keys, ok := want[role]; ok {
			if !slices.Equal(keys, table.Names) {
				t.Errorf("%s has %q, want %q", role, table.Names, keys)
			}
			delete(want, role)
		}
	}
	for role := range want {
		t.Errorf("missing %s", role)
	}
}
