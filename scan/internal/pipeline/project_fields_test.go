package pipeline

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/sensitivefields"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestSensitiveDataFieldsAcrossLanguages(t *testing.T) {
	const preferred = "version: 1\ncredentials: [blueCode]\n"
	const compatibility = "version: 1\ncredentials: [greenCode]\n"
	for _, tc := range []struct {
		name, path, ignored, text, key string
	}{
		{"preferred", sensitivefields.ProjectFile, sensitivefields.File, preferred, "blueCode"},
		{"compatibility", sensitivefields.File, "", compatibility, "greenCode"},
		{"foundation", "", "", string(sensitivefields.FoundationFile()), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{
				"Demo.java": `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestParam;
@RestController class Demo {
    private final java.util.logging.Logger LOG = java.util.logging.Logger.getLogger("demo");
    @GetMapping("/blue") public void blue(@RequestParam("blueCode") String local) { LOG.info(local); }
    @GetMapping("/green") public void green(@RequestParam("greenCode") String other) { LOG.info(other); }
}`,
			}
			for lang, app := range logApps {
				text := app.head
				for _, key := range []string{"blueCode", "greenCode"} {
					call := strings.ReplaceAll(app.log, "NAME", key)
					text += strings.Replace(call, "'/"+key+"'", "'/"+lang+"-"+key+"'", 1)
				}
				files[app.file] = text
			}
			if tc.path != "" {
				files[sensitivefields.File] = compatibility
			}
			if tc.path == sensitivefields.ProjectFile {
				files[sensitivefields.ProjectFile] = preferred
			}
			r, err := Analyze(writeFixture(t, files), "")
			if err != nil {
				t.Fatal(err)
			}
			s := r.SensitiveFields
			if s == nil || s.Path != tc.path || s.IgnoredPath != tc.ignored || s.SHA256 != fmt.Sprintf("%x", sha256.Sum256([]byte(tc.text))) || s.Problem != "" {
				t.Fatalf("wrong policy provenance: %+v", s)
			}
			want := map[string]string{}
			if tc.key != "" {
				arg := "local"
				if tc.key == "greenCode" {
					arg = "other"
				}
				want["Demo.java"] = "LOG.info(" + arg + ")"
				for _, app := range logApps {
					want[app.file] = tc.key
				}
			}
			for _, use := range r.Uses {
				if use.Kind != "log_sink_candidate" {
					continue
				}
				file := use.Sink.Span.File
				if want[file] == "" || !strings.Contains(use.Sink.Text, want[file]) || !slices.Equal(use.SensitiveFieldEntries, []string{tc.key}) {
					t.Fatalf("unexpected sink %s: %s (%v)", file, use.Sink.Text, use.SensitiveFieldEntries)
				}
				delete(want, file)
			}
			if len(want) != 0 {
				t.Fatalf("missing logging candidates: %v", want)
			}
			if err := r.FilterEntries(analysis.EntrySelection{Route: "/blue"}); err != nil {
				t.Fatal(err)
			}
			if len(r.Entries) != 1 || r.SensitiveFields.Path != tc.path {
				t.Fatalf("filter changed policy or included another handler: %v", r.Entries)
			}
			if tc.key == "blueCode" {
				if len(r.Uses) != 1 || r.Uses[0].EntryID != r.Entries[0].ID || r.Uses[0].Sink.Text != "LOG.info(local)" {
					t.Fatal("filtered handler lost its logging candidate")
				}
			} else if len(r.Uses) != 0 {
				t.Fatal("filtered handler inherited another field's candidate")
			}
		})
	}
}
