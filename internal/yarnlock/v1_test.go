package yarnlock

import (
	"reflect"
	"testing"
)

func TestReadV1(t *testing.T) {
	basic := read(t, "v1-basic", "yarn.lock")
	written := read(t, "v1-npm-written", "yarn.lock")
	if basic.Format != V1 || basic.Version != 1 || len(basic.Limits) != 0 {
		t.Fatalf("format %q version %d limits %q", basic.Format, basic.Version, basic.Limits)
	}
	if len(basic.Entries) != 16 {
		t.Fatalf("v1-basic has %d entries, want 16", len(basic.Entries))
	}
	// The npm-written form quotes and sorts every field and drops Yarn's #hash: the same data.
	if !reflect.DeepEqual(basic.Entries, written.Entries) {
		for i := range basic.Entries {
			if !reflect.DeepEqual(basic.Entries[i], written.Entries[i]) {
				t.Fatalf("entry %d differs:\n yarn %+v\n npm  %+v", i, basic.Entries[i], written.Entries[i])
			}
		}
		t.Fatal("entries differ")
	}

	for _, want := range []Entry{
		// Several specifiers are one entry.
		{Descriptors: []string{"wrappy@1", "wrappy@^1.0.2"}, Name: "wrappy", Version: "1.0.2", Kind: Registry, Source: Public},
		// Aliases give the real package name, plain and scoped.
		{Descriptors: []string{"my-ms@npm:ms@2.0.0"}, Name: "ms", Version: "2.0.0", Kind: Registry, Source: Public},
		{Descriptors: []string{"@my/ms-types@npm:@types/ms@0.7.31"}, Name: "@types/ms", Version: "0.7.31", Kind: Registry, Source: Public},
		{Descriptors: []string{"jsonfile@6.1.0"}, Name: "jsonfile", Version: "6.1.0", Kind: Registry, Source: Public,
			Dependencies: map[string]string{"universalify": "^2.0.0"}, Optional: map[string]string{"graceful-fs": "^4.1.6"}},
		{Descriptors: []string{"mkdirp@0.5.1"}, Name: "mkdirp", Version: "0.5.1", Kind: Registry, Source: Public,
			Dependencies: map[string]string{"minimist": "0.0.8"}},
		// Two versions of one package are two entries.
		{Descriptors: []string{"minimist@0.0.8"}, Name: "minimist", Version: "0.0.8", Kind: Registry, Source: Public},
		{Descriptors: []string{"minimist@1.2.5"}, Name: "minimist", Version: "1.2.5", Kind: Registry, Source: Public},
	} {
		if got := entry(t, basic, want.Descriptors[0]); !reflect.DeepEqual(got, want) {
			t.Errorf("entry %s:\n got  %+v\n want %+v", want.Descriptors[0], got, want)
		}
	}
	if i, ok := basic.Entry("wrappy@1"); !ok || basic.Entries[i].Descriptors[1] != "wrappy@^1.0.2" {
		t.Fatal("every descriptor of an entry finds it")
	}
}

func TestReadV1Forms(t *testing.T) {
	// Bare and quoted names, values and block pairs are the same data; other scalar fields are ignored.
	bare := "# yarn lockfile v1\n\n\nleft@^1.0.0, \"left@~1.0.0\":\n  version \"1.0.0\"\n  uid \"\"\n  resolved \"https://registry.npmjs.org/left/-/left-1.0.0.tgz\"\n  integrity sha512-x\n  dependencies:\n    right \"^2.0.0\"\n    \"@s/x\" 1.0.0\n"
	quoted := "# yarn lockfile v1\n\n\n\"left@^1.0.0\", \"left@~1.0.0\":\n  \"integrity\" \"sha512-x\"\n  \"resolved\" \"https://registry.npmjs.org/left/-/left-1.0.0.tgz\"\n  \"version\" \"1.0.0\"\n  dependencies:\n    \"@s/x\" \"1.0.0\"\n    \"right\" \"^2.0.0\"\n"
	a, err := Read([]byte(bare))
	if err != nil {
		t.Fatal(err)
	}
	b, err := Read([]byte(quoted))
	if err != nil {
		t.Fatal(err)
	}
	want := []Entry{{Descriptors: []string{"left@^1.0.0", "left@~1.0.0"}, Name: "left", Version: "1.0.0", Kind: Registry, Source: Public,
		Dependencies: map[string]string{"right": "^2.0.0", "@s/x": "1.0.0"}}}
	if !reflect.DeepEqual(a.Entries, want) || !reflect.DeepEqual(b.Entries, want) {
		t.Fatalf("bare %+v\nquoted %+v", a.Entries, b.Entries)
	}
	// CRLF line ends read as LF.
	if c, err := Read([]byte(replaceLF(bare))); err != nil || !reflect.DeepEqual(c.Entries, want) {
		t.Fatalf("crlf: %v %+v", err, c.Entries)
	}
}

func replaceLF(s string) string {
	out := []byte{}
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			out = append(out, '\r')
		}
		out = append(out, s[i])
	}
	return string(out)
}
