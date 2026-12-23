package langphp

import (
	"slices"
	"strings"
	"testing"
)

// TestRowRuns is the table "Which function runs" of contract 07 section 4 for PHP. Each case
// is a program whose rows of the function f name, in runs, the function that starts at the
// line with the comment RUN, or none when no line has it.
func TestRowRuns(t *testing.T) {
	const plain, called = "\n$bus->before(f(...));\n", "\n$bus->before(f('a'));\n"
	for _, tc := range []struct{ name, code string }{
		{"no function returned", "function f($req) { return 1; } // RUN" + plain},
		{"a callback in a returned call", "function f($req) { // RUN\n    return later(fn() => $req);\n}" + plain},
		{"returned closure", "function f($a) {\n    return function ($req) { return 1; };\n}" + plain},
		{"returned under a second name", "function f($a) {\n    $g = fn($req) => 1;\n    return $g;\n}" + plain},
		{"returned in an array", "function f($a) {\n    return [fn($req) => 1];\n}" + plain},
		{"the result of a call", "function f($a) {\n    return function ($req) { return 1; }; // RUN\n}" + called},
		{"the result, by an arrow", "function f($a) {\n    return fn($req) => 1; // RUN\n}" + called},
		{"the result, one of two", "function f($a) {\n    return $a ? fn($req) => 1 : fn($req) => 2;\n}" + called},
		{"the result, one operand", "function f($a) {\n    return $a ?? fn($req) => 2;\n}" + called},
		{"the result, one arm", "function f($a) {\n    return match ($a) { 1 => fn($req) => 1, default => null };\n}" + called},
		{"the result, a second return", "function f($a) {\n    if ($a) { return null; }\n    return fn($req) => 2;\n}" + called},
		{"the result returns a function too", "function f($a) {\n    return fn($b) => fn($req) => 2;\n}" + called},
		{"the result of a generator", "function f($a) {\n    yield 1;\n    return fn($req) => 2;\n}" + called},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code := "<?php\n$bus = new Quill\\Bus();\n" + tc.code
			inv, err := testInventory(phpFixture(t, map[string]string{"app.php": code}))
			if err != nil {
				t.Fatal(err)
			}
			_, g, err := RunWithRegistrations(inv, "", nil)
			if err != nil {
				t.Fatal(err)
			}
			lines := strings.Split(code, "\n")
			want := slices.IndexFunc(lines, func(l string) bool { return strings.Contains(l, "// RUN") }) + 1
			rows := 0
			for _, row := range g.Rows {
				if !strings.HasPrefix(lines[row.Definition.StartLine-1], "function f(") {
					continue
				}
				rows++
				got := 0
				if row.Runs != nil {
					got = row.Runs.StartLine
				}
				if got != want {
					t.Errorf("line %d: runs names the function at line %d, want %d\n%s", row.Line.StartLine, got, want, code)
				}
			}
			if rows == 0 {
				t.Fatalf("no row of f\n%s", code)
			}
		})
	}
}
