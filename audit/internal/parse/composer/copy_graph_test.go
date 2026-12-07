package composer

import "testing"

func TestCopyGraphBindsDeclaredRuntimeFloor(t *testing.T) {
	manifest := []byte(`{"require":{"php":">=8.1","ext-ctype":"*","acme/lib":"^1.0"}}`)
	lock := []byte(`{"packages":[{"name":"acme/lib","version":"1.0.0","require":{"php":">=7.4","ext-mbstring":"*"}}],"packages-dev":[],"plugin-api-version":"2.6.0"}`)
	graph, err := CopyGraph(manifest, lock)
	if err != nil {
		t.Fatal(err)
	}
	env := graph.Nodes["acme/lib"].Environment
	for key, want := range map[string]string{"php": "8.1.0", "ext-ctype": "8.1.0", "ext-mbstring": "8.1.0", "ext-intl": "", "composer-plugin-api": "2.6.0"} {
		if env[key] != want {
			t.Errorf("%s bound to %q, want %q (declared floor, declared or already-required extension)", key, env[key], want)
		}
	}

	pinned := []byte(`{"require":{"php":">=8.1"},"config":{"platform":{"php":"8.3.4"}}}`)
	graph, err = CopyGraph(pinned, lock)
	if err != nil {
		t.Fatal(err)
	}
	if env := graph.Nodes["acme/lib"].Environment; env["php"] != "8.3.4" || env["ext-mbstring"] != "8.3.4" {
		t.Errorf("exact platform pin must win over the declared floor: %v", env)
	}

	for constraint, want := range map[string]string{"^8.2": "8.2.0", ">=7.4 <8.0": "7.4.0", "~8.1.10": "8.1.10", "": "", "not-a-constraint": ""} {
		if got := declaredPHPFloor(constraint); got != want {
			t.Errorf("declaredPHPFloor(%q) = %q, want %q", constraint, got, want)
		}
	}
}

// Rule: a locked package's own `conflict` entries are kept under canonical names for the evaluator.
func TestCopyGraphKeepsLockedConflicts(t *testing.T) {
	manifest := []byte(`{"require":{"doctrine/doctrine-bundle":"^2.0"}}`)
	lock := []byte(`{"packages":[{"name":"doctrine/doctrine-bundle","version":"2.10.0","conflict":{"Doctrine/ORM":">=3.0"}},{"name":"doctrine/orm","version":"2.15.0"}],"packages-dev":[]}`)
	graph, err := CopyGraph(manifest, lock)
	if err != nil {
		t.Fatal(err)
	}
	if got := graph.Nodes["doctrine/doctrine-bundle"].Conflicts; len(got) != 1 || got["doctrine/orm"] != ">=3.0" {
		t.Fatalf("conflicts not parsed: %v", got)
	}
	if graph.Nodes["doctrine/orm"].Conflicts != nil {
		t.Fatalf("conflicts invented: %v", graph.Nodes["doctrine/orm"].Conflicts)
	}
}

// Rule: a locked symfony/flex makes `extra.symfony.require` bind symfony/* copies.
func TestCopyGraphRecordsFlexRequire(t *testing.T) {
	manifest := []byte(`{"require":{"symfony/cache":"^6.4"},"extra":{"symfony":{"require":"6.4.*"}}}`)
	withFlex := []byte(`{"packages":[{"name":"symfony/cache","version":"v6.4.21"},{"name":"symfony/flex","version":"v2.4.0"},{"name":"psr/log","version":"3.0.0"}],"packages-dev":[]}`)
	graph, err := CopyGraph(manifest, withFlex)
	if err != nil {
		t.Fatal(err)
	}
	if graph.Nodes["symfony/cache"].FlexRequire != "6.4.*" || graph.Nodes["psr/log"].FlexRequire != "" {
		t.Fatalf("flex require not bound to symfony/* copies: %+v", graph.Nodes)
	}
	withoutFlex := []byte(`{"packages":[{"name":"symfony/cache","version":"v6.4.21"}],"packages-dev":[]}`)
	if graph, err = CopyGraph(manifest, withoutFlex); err != nil || graph.Nodes["symfony/cache"].FlexRequire != "" {
		t.Fatalf("flex require bound without symfony/flex: %+v %v", graph.Nodes, err)
	}
}
