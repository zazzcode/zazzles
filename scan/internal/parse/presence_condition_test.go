package parse

import "testing"

// A read by key says nothing about the checked value unless the value is the
// key. With the value as the key the condition is a lookup of the value.
func TestPresenceOnlyConditionKeepsLookupOfTheValue(t *testing.T) {
	for _, c := range []struct {
		name      string
		condition string
		names     []string
		want      bool
	}{
		{"the value alone", `not line`, []string{"line"}, true},
		{"the value alone, other spelling", `(!line)`, []string{"line"}, true},
		{"read of the tracked request field", `not request.GET.get("line")`, []string{`request.GET.get("line")`}, true},
		{"read of another key beside the value", `not line or not request.GET.get("token")`, []string{"line"}, true},
		{"read with a literal key that spells the name", `not line or not flags.get("line")`, []string{"line"}, true},
		{"read from the value itself", `not data.get("cmd")`, []string{"data"}, true},
		{"lookup of the value", `not allowed.get(line)`, []string{"line"}, false},
		{"lookup of the value, other spelling", `(!allowed.get(line))`, []string{"line"}, false},
		{"lookup compared with nothing", `allowed.get(line) is None`, []string{"line"}, false},
		{"lookup compared with nothing, other spelling", `(allowed.get(line) === undefined)`, []string{"line"}, false},
		{"lookup with a default", `not allowed.get(line, False)`, []string{"line"}, false},
		{"lookup of a value made from it", `not allowed.get(line.strip())`, []string{"line"}, false},
		{"lookup with other names for all three", `(!byName.get(target))`, []string{"target"}, false},
		{"lookup of a pair with the value", `not allowed.get((user, line))`, []string{"line"}, false},
		{"the value as the default of another read", `not request.GET.get("cmd", line)`, []string{"line"}, true},
		{"the value as the default, other spelling", `(!settings.get('cmd', line))`, []string{"line"}, true},
		{"a comma in the text of the key", `not flags.get("a,b", line)`, []string{"line"}, true},
		{"a key that ends in a backslash", `not flags.get("a\\", line)`, []string{"line"}, true},
		{"a key with a quote in it", `not flags.get("a\",", line)`, []string{"line"}, true},
		{"lookup of another value", `not line or not allowed.get(other)`, []string{"line"}, true},
		{"membership", `line not in allowed`, []string{"line"}, false},
	} {
		if got := PresenceOnlyCondition(c.condition, c.names); got != c.want {
			t.Errorf("%s: PresenceOnlyCondition(%q, %q) = %v, want %v", c.name, c.condition, c.names, got, c.want)
		}
	}
}
