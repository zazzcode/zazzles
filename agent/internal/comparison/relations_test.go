package comparison

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// sharedDeclarationSnapshot writes a minimal bundle in which two workspace members declare
// the same package and each recommendation carries the given manifest edits.
func sharedDeclarationSnapshot(t *testing.T, edits []controller) (snapshot, objective) {
	t.Helper()
	const pkg, location = "zz-json", "zz-json@2.2.1"
	manifests := []string{"packages/api/package.json", "packages/web/package.json"}
	type path struct {
		Manifest  string   `json:"manifest"`
		Name      string   `json:"name"`
		Locations []string `json:"locations"`
	}
	var paths []path
	var recs []map[string]any
	for _, m := range manifests {
		paths = append(paths, path{m, pkg, []string{location}})
		recs = append(recs, map[string]any{
			"id":          "r-" + filepath.Base(filepath.Dir(m)),
			"controller":  controller{m, pkg, location},
			"status":      "candidate-found",
			"eligibility": "eligible",
			"actions": []map[string]any{{
				"action": "direct-upgrade", "package": pkg, "location": location,
				"current": "2.2.1", "target": "2.2.3", "manifest_edit": true, "manifest_edits": edits,
			}},
			"covered": []map[string]any{{"location": location, "copy": "c-json", "advisory_ids": []string{"GHSA-zz"}}},
		})
	}
	companion := map[string]any{
		"schema": "zazzles.audit.remediation/v1",
		"projects": []map[string]any{{"dir": ".", "ecosystem": "npm", "copies": []map[string]any{{
			"id": "c-json", "location": location, "name": pkg, "version": "2.2.1", "status": "affected", "paths": paths,
		}}}},
		"candidates": []map[string]any{{"dir": ".", "ecosystem": "npm", "recommendations": recs}},
	}
	findings := map[string]any{"projects": []map[string]any{{"dir": ".", "ecosystem": "npm", "libraries": []map[string]any{{
		"name": pkg, "version": "2.2.1", "advisories": []map[string]any{{"ids": []string{"GHSA-zz"}}},
	}}}}}
	dir := t.TempDir()
	s := snapshot{dir: dir, digests: map[string]string{}, findings: "findings.json"}
	for name, value := range map[string]any{"raw/remediation.json": companion, "findings.json": findings} {
		data, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		file := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, data, 0600); err != nil {
			t.Fatal(err)
		}
		s.digests[name] = sum(data)
	}
	s.manifest.Remediation = &fileRef{"raw/remediation.json", s.digests["raw/remediation.json"]}
	o := objective{Targets: []target{{".", "npm", "copy", "c-json", "GHSA-zz"}}}
	return s, o
}

func TestRelationsSharedDeclaration(t *testing.T) {
	const pkg, location = "zz-json", "zz-json@2.2.1"
	api, web := controller{"packages/api/package.json", pkg, location}, controller{"packages/web/package.json", pkg, location}
	// Each case lists the manifest edits both recommendations carry and the shared_manifests
	// each controller's parent should report.
	for name, tc := range map[string]struct {
		edits  []controller
		shared map[string][]string
	}{
		"both ranges exclude the target": {[]controller{api, web},
			map[string][]string{api.Manifest: {web.Manifest}, web.Manifest: {api.Manifest}}},
		// The api range admits the target, so Audit lists only the web declaration's edit; the
		// api recommendation still moves the package and edits web with it.
		"controller range admits the target": {[]controller{web},
			map[string][]string{api.Manifest: {web.Manifest}, web.Manifest: nil}},
		"duplicate edit": {[]controller{api, web, web},
			map[string][]string{api.Manifest: {web.Manifest}, web.Manifest: {api.Manifest}}},
	} {
		t.Run(name, func(t *testing.T) {
			s, o := sharedDeclarationSnapshot(t, tc.edits)
			r, err := loadRelations(s, o)
			if err != nil {
				t.Fatal(err)
			}
			key := o.Targets[0].key()
			if len(r.report.Parents) != 2 || len(r.report.UnmappedTargets) != 0 {
				t.Fatalf("parents %+v unmapped %v", r.report.Parents, r.report.UnmappedTargets)
			}
			for _, p := range r.report.Parents {
				if p.RecommendationID == "" || p.SuggestedRelease != "2.2.3" || !slices.Equal(p.ProjectedCopies, []string{"c-json"}) ||
					!slices.Equal(p.ProjectedTargets, []string{key}) || !slices.Equal(p.SharedManifests, tc.shared[p.Manifest]) {
					t.Fatalf("shared declaration parent %+v", p)
				}
			}
			if got := r.byTarget[key].candidate; len(got) != 2 {
				t.Fatalf("shared recommendation labels %v", got)
			}
		})
	}

	for name, edits := range map[string][]controller{
		"another package": {api, web, {api.Manifest, "zz-other", "zz-other@1.0.0"}},
		"another target":  {api, {web.Manifest, pkg, "zz-json@2.2.0"}},
		"unsafe path":     {api, web, {"../x/package.json", pkg, location}},
		"absolute path":   {api, {"/zz-root/package.json", pkg, location}},
		"aliased name":    {api, {web.Manifest, "zz-json-alias", location}},
	} {
		t.Run(name, func(t *testing.T) {
			s, o := sharedDeclarationSnapshot(t, edits)
			r, err := loadRelations(s, o)
			if err != nil {
				t.Fatal(err)
			}
			for _, p := range r.report.Parents {
				if p.RecommendationID != "" || len(p.ProjectedTargets) != 0 || len(p.SharedManifests) != 0 {
					t.Fatalf("accepted foreign edit: %+v", p)
				}
			}
			if len(r.byTarget[o.Targets[0].key()].candidate) != 0 {
				t.Fatal("foreign edit produced a shared recommendation label")
			}
		})
	}
}
