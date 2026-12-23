package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

var updateFileList = flag.Bool("update-file-list", false, "rewrite testdata/installed-files.txt from a fresh install")

const installedFilesGolden = "testdata/installed-files.txt"

// installedFiles lists the regular files of a target, without Git, the
// rollback archive and the application's own manifest.
func installedFiles(t *testing.T, target, manifest string) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(target, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(target, name)
		rel = filepath.ToSlash(rel)
		if d.IsDir() && (rel == ".git" || rel == stateDir) {
			return filepath.SkipDir
		}
		if !d.IsDir() && rel != manifest {
			files = append(files, rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(files)
	return files
}

// referenceFiles lists the installed reference guides of one copy, the
// strategy cards and notes included, as target-relative paths.
func referenceFiles(t *testing.T, target, dir string) []string {
	t.Helper()
	var paths []string
	root := filepath.Join(target, filepath.FromSlash(dir))
	err := filepath.WalkDir(filepath.Join(root, "references"), func(name string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			rel, _ := filepath.Rel(root, name)
			paths = append(paths, dir+"/"+filepath.ToSlash(rel))
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return paths
}

// olderManagerCard held the text of the package manager cards before they had a
// folder of their own.
const olderManagerCard = "references/ecosystems.md"

// strategyGuideFiles are the guide files below references/strategies/ and
// references/ecosystems/ in the source, and the shared-code guide they link.
func strategyGuideFiles(t *testing.T, source string) []string {
	t.Helper()
	files := []string{"references/shared-code.md"}
	for _, dir := range cardDirs {
		entries, err := os.ReadDir(filepath.Join(source, "agent/assets/remediate", dir))
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			files = append(files, dir+"/"+e.Name())
		}
	}
	return files
}

// guideLinksResolve checks that every relative link of every installed guide
// names an installed file, and an existing heading when it has an anchor.
// Links to other sites are not links between guides.
func guideLinksResolve(t *testing.T, target string) {
	t.Helper()
	for _, dir := range []string{skillDir, guidesDir} {
		err := filepath.WalkDir(filepath.Join(target, dir), func(name string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(name, ".md") {
				return err
			}
			rel, _ := filepath.Rel(target, name)
			rel = filepath.ToSlash(rel)
			for _, link := range markdownLink.FindAllStringSubmatch(readFixture(t, target, rel), -1) {
				ref := link[1]
				if strings.Contains(ref, "://") {
					continue
				}
				file, anchor, _ := strings.Cut(ref, "#")
				dest := rel
				if file != "" {
					dest = path.Join(path.Dir(rel), file)
				}
				if !strings.HasPrefix(dest, dir+"/") {
					t.Errorf("%s links outside its guides: %s", rel, ref)
					continue
				}
				if _, err := os.Stat(filepath.Join(target, dest)); err != nil {
					t.Errorf("%s link %s does not resolve", rel, ref)
					continue
				}
				if anchor != "" && !hasAnchor(readFixture(t, target, dest), anchor) {
					t.Errorf("%s link %s names a missing heading", rel, ref)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

// TestInstallFileList is AC-7: a fresh install into an empty JavaScript,
// Python and PHP application adds the same files, equal to a golden list that
// names every managed file and starter and holds every card, note and index
// in both copies, and every installed link between guides resolves.
func TestInstallFileList(t *testing.T) {
	source := filepath.Join("..", "..")
	var first []string
	for _, app := range emptyApplications {
		t.Run(app.kind, func(t *testing.T) {
			target := emptyApplication(t, app.manifest, app.body)
			invoke(t, source, target, "install", "--detected")
			files := installedFiles(t, target, app.manifest)
			if first == nil {
				first = files
			} else if !slices.Equal(files, first) {
				t.Fatalf("%s installs other files than %s:\n%v\n%v", app.kind, emptyApplications[0].kind, files, first)
			}
			for _, guide := range strategyGuideFiles(t, source) {
				for _, dir := range []string{skillDir, guidesDir} {
					if !slices.Contains(files, path.Join(dir, guide)) {
						t.Errorf("missing %s/%s", dir, guide)
					}
				}
			}
			guideLinksResolve(t, target)
		})
	}
	want := []byte(strings.Join(first, "\n") + "\n")
	if *updateFileList {
		if err := os.WriteFile(installedFilesGolden, want, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	got, err := os.ReadFile(installedFilesGolden)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("installed files differ from %s; run go test ./agent/install -run TestInstallFileList -update-file-list and review the diff", installedFilesGolden)
	}
}

const olderSkill = "# Remediation guide of the build before the strategy cards\n"

// olderSource is this checkout's guides without the cards, the notes, their
// index and the shared-code guide, and with one guide for all package managers,
// as an earlier build installed them, with a distinct entry guide so that a rollback can be seen.
func olderSource(t *testing.T) string {
	t.Helper()
	source := t.TempDir()
	assets := filepath.Join("..", "assets")
	err := filepath.WalkDir(assets, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(assets, name)
		rel = filepath.ToSlash(rel)
		if rel == "remediate/references/strategies" || rel == "remediate/references/ecosystems" || rel == "remediate/references/shared-code.md" {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		body, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		if rel == "remediate/SKILL.md" {
			body = []byte(olderSkill)
		}
		writeFixture(t, source, "agent/assets/"+rel, string(body), 0o644)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	writeFixture(t, source, "agent/assets/remediate/"+olderManagerCard, "# Older managers\n", 0o644)
	return source
}

// projectEdits are the files a team owns after an older installation.
var projectEdits = map[string]string{
	queryStandard:                    "# Query binding\n\nThis team binds through its own repository layer.\n",
	standardsIndex:                   "standards:\n  - file: query-binding.md\n    applies_to:\n      paths: [src/db/]\n      activities: [Changing queries]\n    purpose: Team rule.\n",
	runsDir + "/run-1/events.jsonl":  "{\"event\":\"start\"}\n",
	specsDir + "/shared-filter.md":   "# Shared filter\n\nReviewed design.\n",
	specsDir + "/specs-index.md":     "# Specifications\n\n- shared-filter.md\n",
	".zazzles/standards/new-rule.md": "# A team rule\n",
}

func olderInstallation(t *testing.T) (target string) {
	t.Helper()
	target = emptyApplication(t, emptyApplications[0].manifest, emptyApplications[0].body)
	invoke(t, olderSource(t), target, "install", "--detected")
	assertContents(t, target, skillDir+"/"+olderManagerCard, "# Older managers\n")
	for _, guide := range strategyGuideFiles(t, filepath.Join("..", "..")) {
		assertAbsent(t, target, skillDir+"/"+guide)
	}
	for name, body := range projectEdits {
		writeFixture(t, target, name, body, 0o644)
	}
	return target
}

func assertStrategyGuides(t *testing.T, target string, present bool) {
	t.Helper()
	source := filepath.Join("..", "..")
	if present {
		assertAbsent(t, target, skillDir+"/"+olderManagerCard)
		assertAbsent(t, target, guidesDir+"/"+olderManagerCard)
	}
	for _, guide := range strategyGuideFiles(t, source) {
		for _, dir := range []string{skillDir, guidesDir} {
			if !present {
				assertAbsent(t, target, dir+"/"+guide)
				continue
			}
			assertContents(t, target, dir+"/"+guide, readFixture(t, source, "agent/assets/remediate/"+guide))
		}
	}
}

func assertProjectEdits(t *testing.T, target string) {
	t.Helper()
	for name, body := range projectEdits {
		assertContents(t, target, name, body)
	}
}

// TestStrategyCardsRefresh is AC-9: an installation from the build before the
// series gains the cards, notes and index in both copies, and keeps an edited
// standard, an edited standards index, runs/ and specifications byte for byte.
func TestStrategyCardsRefresh(t *testing.T) {
	target := olderInstallation(t)
	out := invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	if !strings.Contains(out, "add "+skillDir+"/references/strategies/index.md") {
		t.Errorf("refresh did not name the added index:\n%s", out)
	}
	assertStrategyGuides(t, target, true)
	assertProjectEdits(t, target)
	invoke(t, filepath.Join("..", ".."), target, "verify", "--detected")
}

// TestStrategyCardsLifecycle is AC-10: verify passes after install and refresh
// and fails when a card changes in either copy; rollback removes the cards and
// restores the older guides, and a second rollback restores the cards; remove
// deletes unchanged cards, keeps an edited one and names it.
func TestStrategyCardsLifecycle(t *testing.T) {
	source := filepath.Join("..", "..")
	target := olderInstallation(t)
	invoke(t, source, target, "verify", "--detected")
	invoke(t, source, target, "install", "--detected")
	invoke(t, source, target, "verify", "--detected")
	const card = "/references/strategies/bind-values.md"
	for _, dir := range []string{skillDir, guidesDir} {
		original := readFixture(t, target, dir+card)
		writeFixture(t, target, dir+card, original+"\nA local edit.\n", 0o644)
		invokeFailure(t, source, target, dir+card, "verify", "--detected")
		writeFixture(t, target, dir+card, original, 0o644)
	}
	invoke(t, source, target, "verify", "--detected")

	invoke(t, source, target, "rollback", "--detected")
	invoke(t, source, target, "verify", "--detected")
	assertStrategyGuides(t, target, false)
	assertContents(t, target, skillDir+"/SKILL.md", olderSkill)
	assertContents(t, target, guidesDir+"/SKILL.md", olderSkill)
	invoke(t, source, target, "rollback", "--detected")
	invoke(t, source, target, "verify", "--detected")
	assertStrategyGuides(t, target, true)
	assertProjectEdits(t, target)

	edited := readFixture(t, target, skillDir+card) + "\nA local edit.\n"
	writeFixture(t, target, skillDir+card, edited, 0o644)
	out := invoke(t, source, target, "remove", "--detected")
	if !strings.Contains(out, "preserve "+skillDir+card) {
		t.Errorf("remove does not name the edited card:\n%s", out)
	}
	assertContents(t, target, skillDir+card, edited)
	assertAbsent(t, target, guidesDir+card)
	for _, guide := range strategyGuideFiles(t, source) {
		if "/"+guide != card {
			assertAbsent(t, target, skillDir+"/"+guide)
			assertAbsent(t, target, guidesDir+"/"+guide)
		}
	}
	assertProjectEdits(t, target)
}

// chooseLinesBefore is the length of "Choose the repair" in sources.md before
// the cards took its topic bullets. Other sections may grow on their own.
const chooseLinesBefore = 101

// TestInstallSourceRulesStay is AC-6: the repair section is shorter, routes to the
// cards, keeps the four rules that apply to every item, and says that an item
// with an open reach question is never repaired.
func TestInstallSourceRulesStay(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, dir := range []string{skillDir, guidesDir} {
		body := readFixture(t, target, dir+"/references/sources.md")
		choose, _ := cardSection(body, "Choose the repair")
		if lines := strings.Count(choose, "\n"); lines >= chooseLinesBefore {
			t.Errorf("%s/references/sources.md: Choose the repair has %d lines, want fewer than %d", dir, lines, chooseLinesBefore)
		}
		for section, want := range map[string][]string{
			"## Choose the repair": {
				"`finding.strategy.cards`", "](strategies/index.md)", "](shared-code.md)",
				"load the indexed project standard", "hold work requiring a new dependency until authorized",
				"keep sensitive values out of evidence", "a test for one route cannot establish the behavior of a sibling",
			},
			"### Prove the result": {"reread your notes", "reach question", "never `repaired`", "`needs_owner`"},
		} {
			_, text, ok := strings.Cut(body, "\n"+section+"\n")
			if !ok {
				t.Fatalf("%s: missing %s", dir, section)
			}
			text, _, _ = strings.Cut(text, "\n## ")
			flat := strings.ToLower(strings.Join(strings.Fields(text), " "))
			for _, w := range want {
				if !strings.Contains(flat, strings.ToLower(w)) {
					t.Errorf("%s %s omits %q", dir, section, w)
				}
			}
		}
		for _, moved := range []string{"**Logging**", "**Validation**", "**Query parameters**", "**Text output**"} {
			if strings.Contains(body, moved) {
				t.Errorf("%s/references/sources.md still holds the topic bullet %s", dir, moved)
			}
		}
	}
}

// TestInstalledPacketCards is AC-8: with a real build, the installed remediate
// runs --help and scan-packet on a saved pair from each of the three
// languages, and every card path in the packets exists in both installed
// copies.
func TestInstalledPacketCards(t *testing.T) {
	target := emptyApplication(t, emptyApplications[0].manifest, emptyApplications[0].body)
	if err := run([]string{"install", "--detected"}, filepath.Join("..", ".."), target, build, io.Discard); err != nil {
		t.Fatal(err)
	}
	if out := installedTool(t, target, "--help"); !strings.Contains(out, "scan-packet") {
		t.Fatalf("installed --help does not name scan-packet:\n%s", out)
	}
	captures := filepath.Join("..", "..", "scan", "cli", "testdata", "strategy-capture")
	for language, file := range map[string]string{
		"javascript": filepath.Join(captures, "findings.json"),
		"python":     filepath.Join(captures, "python", "findings.json"),
		"php":        filepath.Join(captures, "php", "findings.json"),
	} {
		t.Run(language, func(t *testing.T) {
			bundle := t.TempDir()
			writeFixture(t, bundle, "findings.json", readFixture(t, ".", file), 0o600)
			capture := map[string]any{"schema": "zazzles.agent.scan-intake/v1", "mode": "inspect", "bundle_dir": bundle}
			var intake struct {
				Items []struct {
					WorkID string `json:"work_id"`
				} `json:"items"`
			}
			decodeTool(t, installedTool(t, target, "scan-inspect", requestFile(t, capture)), &intake)
			var ids []string
			for _, item := range intake.Items {
				ids = append(ids, item.WorkID)
			}
			slices.Sort(ids)
			var result struct {
				Packets []struct {
					Finding struct {
						Strategy *struct {
							Cards []struct {
								ID   string  `json:"id"`
								Path *string `json:"path"`
							} `json:"cards"`
						} `json:"strategy"`
					} `json:"finding"`
				} `json:"packets"`
			}
			request := map[string]any{"schema": "zazzles.agent.scan-packet/v1", "capture": capture, "work_ids": ids}
			decodeTool(t, installedTool(t, target, "scan-packet", requestFile(t, request)), &result)
			cards := map[string]bool{}
			for _, p := range result.Packets {
				if p.Finding.Strategy == nil {
					continue
				}
				for _, card := range p.Finding.Strategy.Cards {
					if card.Path == nil {
						t.Errorf("card %s has no path in this build", card.ID)
						continue
					}
					cards[*card.Path] = true
					for _, dir := range []string{skillDir, guidesDir} {
						if _, err := os.Stat(filepath.Join(target, dir, filepath.FromSlash(*card.Path))); err != nil {
							t.Errorf("%s/%s: %v", dir, *card.Path, err)
						}
					}
				}
			}
			for _, want := range []string{"references/strategies/constrain-the-process-call.md", "references/strategies/bind-values.md"} {
				if !cards[want] {
					t.Errorf("no packet names %s; cards %v", want, cards)
				}
			}
		})
	}
}

func installedTool(t *testing.T, target string, args ...string) string {
	t.Helper()
	cmd := exec.Command(filepath.Join(target, binDir, "remediate"), args...)
	cmd.Dir = target
	cmd.Env = []string{"PATH=/usr/bin:/bin"}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("remediate %v: %v\n%s", args, err, stderr.String())
	}
	return stdout.String()
}

func requestFile(t *testing.T, request any) string {
	t.Helper()
	body, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	name := filepath.Join(t.TempDir(), "request.json")
	if err := os.WriteFile(name, body, 0o600); err != nil {
		t.Fatal(err)
	}
	return name
}

func decodeTool(t *testing.T, out string, value any) {
	t.Helper()
	if err := json.Unmarshal([]byte(out), value); err != nil {
		t.Fatalf("decode tool output: %v\n%s", err, out)
	}
}
