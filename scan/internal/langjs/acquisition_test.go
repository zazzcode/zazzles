package langjs

import (
	"crypto/sha256"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
	"github.com/zazzcode/zazzles/scan/internal/walk"
)

func TestObservedJavaScriptAuxiliaryInputs(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"package.json":  `{"dependencies":{"next":"1.2.3"}}`,
		"tsconfig.json": `{"extends":"./base.json"}`,
		"base.json":     `{"exclude":["generated"]}`,
		"view.html":     "<p>fixture</p>",
		"unread.html":   "<p>not consumed</p>",
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	inputs := analysis.NewInputRecorder(root)
	s := &moduleSet{root: root, inputs: inputs}
	if !s.rootDeclaresNext() {
		t.Fatal("fixture did not declare Next")
	}
	cfg := s.readTSConfig("tsconfig.json", 0)
	if cfg == nil || !slices.Equal(cfg.exclude, []string{"generated"}) {
		t.Fatal("fixture lost inherited exclusion")
	}
	if _, ok := s.readText("view.html"); !ok {
		t.Fatal("fixture text was unavailable")
	}
	if _, ok := s.readText("view.html"); !ok {
		t.Fatal("cached fixture text was unavailable")
	}
	snapshot := inputs.Snapshot()
	if len(snapshot.Inputs) != 4 {
		t.Fatalf("read observations = %d, want 4", len(snapshot.Inputs))
	}
	for _, observed := range snapshot.Inputs {
		body, exists := files[observed.Path]
		if !exists || observed.State != "read" || observed.SHA256 == nil ||
			*observed.SHA256 != fmt.Sprintf("%x", sha256.Sum256([]byte(body))) {
			t.Fatalf("incorrect consumed digest for %q", observed.Path)
		}
	}
}

func TestObservedDiscoveryReadAfterRefresh(t *testing.T) {
	root := t.TempDir()
	const file = "server.js"
	const first = "const marker = 1;\n"
	const last = "const marker = 2;\n"
	path := filepath.Join(root, file)
	if err := os.WriteFile(path, []byte(first), 0600); err != nil {
		t.Fatal(err)
	}
	evidence := analysis.Evidence{
		Kind: "registration", Text: first, SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(first))),
		Span: analysis.Span{File: file, StartLine: 1, EndLine: 2, StartByte: 0, EndByte: len(first)},
	}
	proposal := analysis.DiscoveryProposal{ID: "proposal", Registration: evidence, Handler: evidence}
	report := &analysis.AnalysisReport{Files: []analysis.Evidence{evidence}, Discovery: []analysis.DiscoveryProposal{proposal}}
	inputs := analysis.NewInputRecorder(root)
	v, err := NewObservedDiscoveryVerifier(root, report, inputs)
	if err != nil {
		t.Fatal(err)
	}
	if got := v.Verify(proposal); got.State != "provisional" {
		t.Fatalf("initial proposal state = %q", got.State)
	}
	if err := os.WriteFile(path, []byte(last), 0600); err != nil {
		t.Fatal(err)
	}
	v.Refresh()
	if got := v.Verify(proposal); got.State != "rejected" {
		t.Fatalf("changed proposal state = %q", got.State)
	}
	snapshot := inputs.Snapshot()
	if len(snapshot.Inputs) != 2 || !slices.Contains(snapshot.Limits, "input_changed") {
		t.Fatal("late read did not preserve both observations and input drift")
	}
	got := map[string]bool{}
	for _, observed := range snapshot.Inputs {
		if observed.Path != file || observed.SHA256 == nil || !slices.Contains(observed.Roles, "discovery_verification") {
			t.Fatal("discovery observation lost its caller, digest, or role")
		}
		got[*observed.SHA256] = true
	}
	for _, data := range []string{first, last} {
		if !got[fmt.Sprintf("%x", sha256.Sum256([]byte(data)))] {
			t.Fatal("missing discovery snapshot digest")
		}
	}
}

func TestObservedDirectoryAliasKeepsEvidenceWithALimit(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "real", "sub"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("real", filepath.Join(root, "alias")); err != nil {
		t.Fatal(err)
	}
	const code = `fixture("alias/sub");`
	if err := os.WriteFile(filepath.Join(root, "server.js"), []byte(code), 0600); err != nil {
		t.Fatal(err)
	}
	inputs := analysis.NewInputRecorder(root)
	s := &moduleSet{root: root, inputs: inputs, modules: map[string]*sourceModule{}, allowed: map[string]bool{"server.js": true}}
	defer s.close()
	module, err := s.load("server.js")
	if err != nil {
		t.Fatal(err)
	}
	call := module.tree.RootNode().NamedChild(0).NamedChild(0)
	arg := call.ChildByFieldName("arguments").NamedChild(0)
	if _, ok := s.directoryContents(module, arg); !ok {
		t.Fatal("existing directory evidence was lost")
	}
	snapshot := inputs.Snapshot()
	if !slices.Contains(snapshot.Limits, "input_path_alias_unverified") {
		t.Fatal("directory acquisition through an interior symlink was not limited")
	}
	for _, observation := range snapshot.Inputs {
		if observation.Path == "alias/sub" && observation.Children != nil {
			return
		}
	}
	t.Fatal("listed directory identity should retain its logical path")
}

func TestObservedRelativeRootMatchingDirectoryName(t *testing.T) {
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(parent)
	if err := os.MkdirAll(filepath.Join("app", "app"), 0700); err != nil {
		t.Fatal(err)
	}
	const logical = "app/tsconfig.json"
	inputs := analysis.NewInputRecorder("app")
	s := &moduleSet{root: "app", inputs: inputs}
	if got := s.readTSConfig(logical, 0); got != nil {
		t.Fatal("missing optional configuration produced a result")
	}
	before := inputs.Snapshot()
	if len(before.Inputs) != 1 || before.Inputs[0].Path != logical || before.Inputs[0].State != "missing" ||
		before.Inputs[0].Bytes != nil || before.Inputs[0].SHA256 != nil || len(before.Limits) != 0 {
		t.Fatal("optional absence lost its exact logical path or raised a qualification limit")
	}

	data := []byte("{}\n")
	if err := os.WriteFile(filepath.Join("app", filepath.FromSlash(logical)), data, 0600); err != nil {
		t.Fatal(err)
	}
	if got := s.readTSConfig(logical, 0); got == nil {
		t.Fatal("new configuration should still be parsed")
	}
	after := inputs.Snapshot()
	if len(after.Inputs) != 2 || !slices.Contains(after.Limits, "input_changed") {
		t.Fatal("missing-then-read configuration lost a recorded state or drift limit")
	}
	for _, event := range after.Inputs {
		if event.Path != logical {
			t.Fatalf("wrong logical path %q", event.Path)
		}
	}
}

func TestObservedOperatorRootAliasRetainsLogicalInput(t *testing.T) {
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(parent, "real")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(parent, "alias")
	if err := os.Symlink("real", alias); err != nil {
		t.Fatal(err)
	}
	const name = "base.json"
	data := []byte("{}\n")
	if err := os.WriteFile(filepath.Join(alias, name), data, 0600); err != nil {
		t.Fatal(err)
	}
	inputs := analysis.NewInputRecorder(alias)
	s := &moduleSet{root: alias, inputs: inputs}
	if got := s.readTSConfig(name, 0); got == nil {
		t.Fatal("existing operator alias no longer reads its configuration")
	}
	snapshot := inputs.Snapshot()
	if len(snapshot.Inputs) != 1 || !slices.Contains(snapshot.Limits, "input_path_alias_unverified") {
		t.Fatal("operator alias lost the consumed file or its qualification limit")
	}
	observation := snapshot.Inputs[0]
	if observation.Path != name || observation.SHA256 == nil ||
		*observation.SHA256 != fmt.Sprintf("%x", sha256.Sum256(data)) {
		t.Fatal("operator alias changed the logical path or consumed digest")
	}
}

func TestObservedJavaScriptRegistrationCut(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"first.js", "second.js"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte("const marker = 1;"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	inputs := analysis.NewInputRecorder(root)
	result, err := walk.Walk(root, walk.Options{Inputs: inputs})
	if err != nil {
		t.Fatal(err)
	}
	inv := parse.WalkInventory(result)
	inv.Inputs = inputs
	if _, err := Run(inv, "first.js", nil, parse.Options{}); err != nil {
		t.Fatal(err)
	}
	snapshot := inputs.Snapshot()
	if !slices.ContainsFunc(snapshot.Exclusions, func(c analysis.InputExclusion) bool {
		return c.Stage == "registration" && c.Path != nil && *c.Path == "second.js" && c.Reason == "entry_not_selected"
	}) {
		t.Error("known nonselected same-language registration file lacks a cut")
	}
	if !slices.ContainsFunc(snapshot.Inputs, func(o analysis.InputObservation) bool {
		return o.Path == "second.js" && o.State == "read" && o.SHA256 != nil
	}) {
		t.Fatal("earlier package-probe reads were lost after excluding registration")
	}
}

func TestObservedStorePackageProbeComplete(t *testing.T) {
	for _, tc := range []struct {
		name     string
		contents map[string]string
		active   bool
	}{
		{"early match", map[string]string{"a.js": "const n=0;", "b.js": `import "mongodb";`, "c.js": "const n=1;", "d.js": "const n=2;"}, true},
		{"no match", map[string]string{"a.js": "const n=0;", "b.js": "const n=1;"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			allowed := map[string]bool{}
			for name, data := range tc.contents {
				if err := os.WriteFile(filepath.Join(root, name), []byte(data), 0600); err != nil {
					t.Fatal(err)
				}
				allowed[name] = true
			}
			files := slices.Sorted(maps.Keys(allowed))
			ordinary := &moduleSet{root: root, allowed: allowed}
			ordinary.findStorePackages()
			check := func() bool {
				inputs := analysis.NewInputRecorder(root)
				s := &moduleSet{root: root, inputs: inputs, allowed: allowed}
				s.findStorePackages()
				snapshot := inputs.Snapshot()
				var reads []string
				for _, o := range snapshot.Inputs {
					if o.State == "read" && slices.Equal(o.Roles, []string{"source_store_probe"}) {
						reads = append(reads, o.Path)
					}
				}
				return s.storeActive == tc.active && ordinary.storeActive == tc.active &&
					slices.Equal(reads, files) && len(snapshot.Exclusions) == 0 && len(snapshot.Limits) == 0
			}
			for i := 0; i < 16; i++ {
				if !check() {
					t.Fatal("receipt probe did not observe every file without cuts, or changed the answer")
				}
			}
			var workers sync.WaitGroup
			parallel := make(chan bool, 16)
			for i := 0; i < cap(parallel); i++ {
				workers.Go(func() { parallel <- check() })
			}
			workers.Wait()
			close(parallel)
			for ok := range parallel {
				if !ok {
					t.Fatal("parallel receipt probe did not observe every file without cuts")
				}
			}
		})
	}
}
