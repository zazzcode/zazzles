package pnpm

import (
	"reflect"
	"testing"
)

func TestLockDeclarations(t *testing.T) {
	for _, tc := range []struct {
		name, lock string
		want       Declarations
	}{
		{"v9 importers and overrides",
			"lockfileVersion: '9.0'\noverrides:\n  b>c: 1.0.0\n  a: ^2.0.0\nimporters:\n  .:\n    dependencies:\n      a:\n        specifier: ^2.0.0\n        version: 2.0.0\n" +
				"    devDependencies:\n      a:\n        specifier: '*'\n        version: 2.0.0\n  apps/x: ~\n",
			Declarations{Importers: map[string]map[string]string{".": {"a": "^2.0.0"}}, Overrides: []string{"a", "b>c"},
				OverrideValues: map[string]string{"a": "^2.0.0", "b>c": "1.0.0"}}},
		{"an override value that is not a scalar is kept empty",
			"lockfileVersion: '9.0'\noverrides:\n  a: [1]\n  b: '@zz-scope/b@1.0.0'\n  c:\nimporters:\n  .: {}\n",
			Declarations{Importers: map[string]map[string]string{".": {}}, Overrides: []string{"a", "b", "c"},
				OverrideValues: map[string]string{"a": "", "b": "@zz-scope/b@1.0.0", "c": ""}}},
		{"v5 standalone root reads its specifiers",
			"lockfileVersion: 5.4\nspecifiers:\n  a: ^1.0.0\n  b: ~2.0.0\ndependencies:\n  a: 1.0.0\ndevDependencies:\n  c: 3.0.0\n",
			Declarations{Importers: map[string]map[string]string{".": {"a": "^1.0.0", "b": "~2.0.0", "c": ""}}, OverrideValues: map[string]string{}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := LockDeclarations([]byte(tc.lock))
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
	if _, err := LockDeclarations([]byte("- not a mapping\n")); err == nil {
		t.Error("a lock that is not a mapping declares something")
	}
}
