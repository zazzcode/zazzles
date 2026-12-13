package npm

import (
	"reflect"
	"testing"
)

func TestLockDeclarations(t *testing.T) {
	lock := `{"lockfileVersion":3,"packages":{"":{"dependencies":{"a":"^1.0.0"},"devDependencies":{"a":"*","b":"~2.0.0"},` +
		`"optionalDependencies":{"c":"^3.0.0"},"peerDependencies":{"c":"*","d":{"bad":true}}},` +
		`"node_modules/w":{"link":true},"node_modules/gone":null}}`
	got, err := LockDeclarations([]byte(lock))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]Declaration{
		"":               {Specs: map[string]string{"a": "^1.0.0", "b": "~2.0.0", "c": "^3.0.0", "d": ""}},
		"node_modules/w": {Link: true, Specs: map[string]string{}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if _, err := LockDeclarations([]byte(`{"packages":[]}`)); err == nil {
		t.Error("a packages array declares something")
	}
}
