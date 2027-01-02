package intake

import (
	"encoding/json"
	"fmt"
	"testing"
)

// TestRuntimeLayerOfAMeasuredRelease: Audit takes a measured release as the version of today. Then the Agent has no upgrade that
// Audit's plan does not have, and raises what the project still declares. The name of the runtime changes nothing.
func TestRuntimeLayerOfAMeasuredRelease(t *testing.T) {
	const upgrade = `[{"action":"runtime-upgrade"}]`
	type row struct{ environment, status, governing string }
	eolFloor, supported := row{"project", "eol", "floor"}, row{"observed:production", "supported", "exact"}
	for _, tc := range []struct {
		name, basis, place, current, evaluated string
		observed                               []string
		actions                                string
		rows                                   []row
		want                                   string
	}{
		{"a release with support, and an old floor", "exact", "measured", "24.11.1", "24.11.1", []string{"supported"}, "[]", []row{eolFloor, supported}, runtimeFloorOnly},
		{"two of one line", "line", "measured", "24", "24", []string{"supported", "supported"}, "[]", []row{eolFloor, supported}, runtimeFloorOnly},
		{"its support ends, and not soon enough for an upgrade", "exact", "measured", "24.11.1", "24.11.1", []string{"ending"}, "[]", []row{eolFloor}, runtimeFloorOnly},
		{"a floor with support", "exact", "measured", "24.11.1", "24.11.1", []string{"supported"}, "[]", []row{{"project", "supported", "floor"}, supported}, runtimeNone},
		{"an old floor of CI", "exact", "measured", "24.11.1", "24.11.1", []string{"supported"}, "[]", []row{{"ci", "eol", "floor"}, supported}, runtimeNone},
		{"an old version file", "exact", "measured", "24.11.1", "24.11.1", []string{"supported"}, "[]", []row{{"local", "eol", "exact"}, supported}, runtimeRequired},
		{"Audit plans an upgrade", "exact", "measured", "24.11.1", "26.x", []string{"ending"}, upgrade, []row{eolFloor}, runtimeRequired},
		{"a step needs a newer line", "exact", "measured", "24.11.1", "26.x", []string{"supported"}, upgrade, []row{eolFloor}, runtimeRequired},
		{"its support has ended, and Audit found no order", "exact", "measured", "18.1.0", "18.1.0", []string{"eol"}, "[]", []row{{"observed:production", "eol", "exact"}}, runtimeRequired},
		{"a version file is ahead of what runs", "exact", "pin", "24.11.1", "24.11.1", []string{"eol"}, "[]", []row{{"local", "supported", "exact"}, {"observed:production", "eol", "exact"}}, runtimeNone},
		{"an image is ahead of what runs, and CI is not", "line", "image", "24", "24", []string{"eol"}, "[]", []row{{"ci", "eol", "exact"}, {"observed:production", "eol", "exact"}}, runtimeRequired},
		{"a file is ahead of what runs, and its support ends too", "exact", "pin", "22.11.0", "26.x", []string{"eol"}, upgrade, []row{{"observed:production", "eol", "exact"}}, runtimeRequired},
		{"the lowest allowed version is ahead of what runs", "floor", "floor", "26.0.0", "26.0.0", []string{"eol"}, "[]", []row{{"project", "supported", "floor"}, {"observed:production", "eol", "exact"}}, runtimeNone},
		{"nothing states the version, and what runs has ended", "unbound", "", "", "", []string{"eol"}, "[]", []row{{"observed:production", "eol", "exact"}}, runtimeRequired},
		{"a file states the version, and nobody measured", "exact", "image", "24.11.1", "24.11.1", nil, "[]", []row{eolFloor}, runtimeNone},
		{"two of different lines beside a floor", "floor", "floor", "18.0.0", "26.x", []string{"supported", "supported"}, upgrade, []row{eolFloor}, runtimeFloorOnly},
	} {
		for _, runtime := range []string{"node", "php", "python"} {
			t.Run(tc.name+", "+runtime, func(t *testing.T) {
				observed := []map[string]string{}
				for _, status := range tc.observed {
					observed = append(observed, map[string]string{"status": status})
				}
				data, _ := json.Marshal(map[string]any{"runtime": runtime, "current": tc.current, "evaluated": tc.evaluated, "current_basis": tc.basis,
					"stated_by": map[string]string{"place": tc.place}, "observed": observed})
				var plan recommendedPlan
				if err := json.Unmarshal(fmt.Appendf(nil, `{"actions":%s}`, tc.actions), &plan); err != nil {
					t.Fatal(err)
				}
				var rows []json.RawMessage
				for _, r := range tc.rows {
					raw, _ := json.Marshal(lifecycleRow{Project: ".", Environment: r.environment, Status: r.status, Governing: r.governing})
					rows = append(rows, raw)
				}
				if got := readRuntimeLayer(&plan, readBaseline(data), rows); got.State != tc.want || got.Basis != tc.basis {
					t.Errorf("%s on %s, want %s on %s", got.State, got.Basis, tc.want, tc.basis)
				}
			})
		}
	}
}
