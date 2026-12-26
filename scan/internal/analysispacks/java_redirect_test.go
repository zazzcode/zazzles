package analysispacks

import (
	"maps"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestJavaRedirectSelection(t *testing.T) {
	const id = "java-servlet-redirect-v1"
	candidate := func(f *Family, kind, contract, file string) analysis.CandidateUse {
		return analysis.CandidateUse{Kind: kind, EntryKind: "http", Sink: analysis.Evidence{Span: analysis.Span{File: file}}, APIModel: familyContract(f, contract), Completeness: &analysis.Completeness{ClaimKind: f.Name, Evidence: map[string][]analysis.Evidence{"sink_binding": {{Kind: "sink_binding"}}}}}
	}
	redirect := FamilyForName("redirect")
	u := candidate(redirect, redirect.Kinds[0], id, "Pages.java")
	t.Run("verified", func(t *testing.T) {
		s, err := Select(u)
		if err != nil {
			t.Fatal(err)
		}
		seen := map[string]bool{}
		for _, c := range s.Components {
			if strings.HasPrefix(c.ID, "source.") || strings.HasPrefix(c.ID, "language.") && c.ID != "language.redirect.java" || strings.HasPrefix(c.ID, "api.") && c.ID != "api."+id {
				t.Errorf("unexpected component %q", c.ID)
			}
			seen[c.ID] = true
		}
		for _, name := range []string{"entry.http", "language.redirect.java", "pack.redirect", "claim.redirect", "flow.redirect", "evidence.redirect", "api." + id} {
			if !seen[name] {
				t.Errorf("missing %s", name)
			}
		}
		for _, role := range []string{"input_source", "sink_binding", "invoked_callable", "control_flow", "redirect_operand"} {
			if !contains(s.Required, role) {
				t.Errorf("missing %s", role)
			}
		}
		if !contains(contractIDs(redirect), id) || !strings.Contains(u.APIModel.Semantics, "sendRedirect") {
			t.Fatal("missing verified servlet contract")
		}
	})
	for _, entry := range []string{"", analysis.FunctionEntryKind, "browser", "graphql", "grpc"} {
		wrong := u
		wrong.EntryKind = entry
		if _, err := Select(wrong); err == nil {
			t.Errorf("accepted Java entry %q", entry)
		}
	}
	for _, file := range []string{"app.js", "app.ts", "app.py", "app.php"} {
		if _, err := Select(candidate(redirect, u.Kind, id, file)); err == nil {
			t.Errorf("accepted Java contract on %s", file)
		}
	}
	wrong := u
	wrong.Completeness = nil
	if _, err := Select(wrong); err == nil {
		t.Error("accepted a missing receiver binding")
	}

	prior := *embedded
	prior.components = maps.Clone(embedded.components)
	prior.refs = maps.Clone(embedded.refs)
	for _, name := range []string{"language.redirect.java", "api." + id} {
		delete(prior.components, name)
		delete(prior.refs, name)
	}
	for _, name := range []string{"redirect", "code", "upload", "deserialization"} {
		f := FamilyForName(name)
		for _, contract := range contractIDs(f) {
			// Compare each earlier contract on the languages it supported.
			// Java-only operations have their own selection and rejection tests.
			if contract == id || javaCodeContract(contract) || contract == JavaDeserializationContract {
				continue
			}
			kind := f.Kinds[0]
			if strings.Contains(contract, "template-source") {
				kind = TemplateKind
			}
			if _, err := Select(candidate(f, kind, contract, "Pages.java")); err == nil {
				t.Errorf("accepted %s on Java", contract)
			}
			files := []string{"app.js", "app.ts"}
			switch {
			case strings.HasPrefix(contract, "python-"):
				files = []string{"app.py"}
			case strings.HasPrefix(contract, "php-") || strings.HasPrefix(contract, "symfony-"):
				files = []string{"app.php"}
			case contract == NamedRedirectContract:
				files = append(files, "app.py", "app.php")
			}
			for _, file := range files {
				use := candidate(f, kind, contract, file)
				if contract == "browser-navigation-v1" {
					use.EntryKind = "browser"
				}
				before, err := prior.selectUse(use)
				if err != nil {
					t.Errorf("%s %s previous selection: %v", file, contract, err)
					continue
				}
				after, err := Select(use)
				if err != nil || before.Digest != after.Digest {
					t.Errorf("%s %s selection changed: %v", file, contract, err)
				}
			}
		}
	}
}
