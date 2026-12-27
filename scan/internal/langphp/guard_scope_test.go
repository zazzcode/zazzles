package langphp

import (
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// A check counts for a value only when it stands where that value has the name
// the check tests. The checks that did see the value stay.
func TestPHPCheckOfAnotherValueIsNoGuard(t *testing.T) {
	const reject = `if (!preg_match('/^a:/', $data)) { exit; } `
	for _, row := range []struct {
		name, source, want string
	}{
		{"another value passes a parameter of that name", `function tidy($data) { return trim($data); } $data = $_GET['first']; ` + reject + `unserialize(tidy($_GET['second']));`, "raw"},
		{"another value passes a local of that name", `function tidy($value) { $data = $value; return trim($data); } $data = $_GET['first']; ` + reject + `unserialize(tidy($_GET['second']));`, "raw"},
		{"another value passes a method parameter of that name", `class Box { static function tidy($data) { return trim($data); } } $data = $_GET['first']; ` + reject + `unserialize(Box::tidy($_GET['second']));`, "raw"},
		{"another value is derived under that name in another function", `function trimmed($value) { $data = trim($value); return $data; } $data = trim($_GET['first']); ` + reject + `unserialize(trimmed($_GET['second']));`, "raw"},
		{"a field of the object, checked in the method of the operation", `class Box { private $data; function __construct($data) { $this->data = $data; } function open() { if (!preg_match('/^a:/', $this->data)) { return null; } return unserialize($this->data); } } $box = new Box($_GET['first']); $box->open();`, "guarded"},
		{"a field written with spaces before the member", `class Box { public $data; function __construct($data) { $this -> data = $data; } function open() { if (!preg_match('/^a:/', $this -> data)) { return null; } return unserialize($this -> data); } } $box = new Box($_GET['first']); $box->open();`, "guarded"},
		{"the same value", `$data = $_GET['first']; ` + reject + `unserialize($data);`, "guarded"},
		{"the same value passes a helper after the check", `function tidy($value) { return trim($value); } $data = $_GET['first']; ` + reject + `unserialize(tidy($data));`, "guarded"},
		{"the check stands in the function of the operation", `function load($data) { ` + reject + `return unserialize($data); } load($_GET['first']);`, "guarded"},
	} {
		t.Run(row.name, func(t *testing.T) {
			r := phpAnalyze(t, phpFixture(t, map[string]string{"index.php": "<?php " + row.source}), "")
			uses := phpUsesOfKind(r, analysis.DeserializationKind)
			if len(uses) == 0 {
				t.Fatal("missing candidate")
			}
			for _, u := range uses {
				for _, p := range u.Deserialization.Paths {
					if p.Protection != row.want {
						t.Errorf("%s: protection %s, want %s", u.Dependencies[p.Dependency].Source.Text, p.Protection, row.want)
					}
				}
				// The record lists a control only when the check counts for a path.
				if controls := len(u.Deserialization.Controls); (controls == 1) != (row.want == "guarded") {
					t.Errorf("%d controls with protection %s: %+v", controls, row.want, u.Deserialization.Controls)
				}
			}
		})
	}
}
