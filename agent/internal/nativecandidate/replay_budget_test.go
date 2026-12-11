package nativecandidate

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func checkReplayDeadline(t *testing.T, client AuditClient, pair AuditPair, req Request, saved Result, original string) {
	t.Helper()
	dir := t.TempDir()
	rowFile := filepath.Join(dir, "valid-row.json")
	row, err := client.output(t.Context(), pair, documentLimit, "--row", req.Targets[0].Row)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rowFile, row, 0600); err != nil {
		t.Fatal(err)
	}

	marker := filepath.Join(dir, "row-started")
	wrapper := filepath.Join(dir, "audit")
	quote := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'" }
	// Without the retained deadline, this process succeeds with a real Audit
	// row. exec lets cancellation terminate the process holding stdout.
	script := "#!/bin/sh\ncase \"$*\" in *' --row '*) : > " + quote(marker) +
		" && /bin/cat " + quote(rowFile) + " && exec /bin/sleep 4; exit 1 ;; esac\nexec " +
		quote(client.Binary) + " \"$@\"\n"
	if err := os.WriteFile(wrapper, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	delayed := AuditClient{Binary: wrapper}
	hash, err := delayed.binaryDigest()
	if err != nil {
		t.Fatal(err)
	}
	// Reuse successfully published capture evidence so fixture creation never
	// competes with the shorter standalone replay budget.
	req.Budget.TotalSeconds = 2
	replay, err := expectedHeldResult(req, saved.Comparison, hash)
	if err != nil {
		t.Fatal(err)
	}
	result := filepath.Join(dir, "result")
	_, err = publishHeldResult(result, req, replay, func(tmp string) error {
		return os.CopyFS(filepath.Join(tmp, "evidence"), os.DirFS(filepath.Join(original, "evidence")))
	})
	if err != nil {
		t.Fatal(err)
	}
	var packet bytes.Buffer
	code := Run(t.Context(), delayed, []string{"inspect", "--result", result}, &packet)
	if _, err := os.Stat(marker); err != nil {
		t.Fatalf("inspection did not reach the delayed row command: exit %d: %s", code, packet.String())
	}
	if code != 3 {
		t.Fatalf("inspection accepted row completed after the retained deadline: exit %d: %s", code, packet.String())
	}
}
