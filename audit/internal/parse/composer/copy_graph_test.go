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
