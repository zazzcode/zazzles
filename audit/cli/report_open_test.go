package cli

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// A page in the folder that was drawn from other findings is not linked, whatever the record beside it says.
func TestPageOfAnotherRunIsNotLinked(t *testing.T) {
	serial(t)
	dir := t.TempDir()
	target, env := recommendationFixture(t, dir)
	env = numbered(env)
	source := filepath.Join(dir, "source")
	recommendationRun(t, env, target, source)
	f := findings(t, source)
	f.AuditRun = &model.AuditRunView{DataSHA256: savedPlan(t, source).Identity.AuditRun.DataSHA256}
	if planPageBeside(f, "", source) == nil {
		t.Fatal("the page of the run itself is not linked, so the test shows nothing")
	}
	out := copyBundle(t, source)
	page := strings.ReplaceAll(string(get(t, filepath.Join(out, planPageName))), f.AuditRun.DataSHA256, strings.Repeat("0", 64))
	put(t, filepath.Join(out, planPageName), []byte(page))
	if planPageBeside(f, "", out) != nil {
		t.Error("a page of other findings is linked")
	}
}
