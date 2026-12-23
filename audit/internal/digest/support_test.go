package digest

import (
	"path"
	"reflect"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/schema"
)

// TestSupportKeepsReferences: a record that was cut to its size limit keeps every reference when
// it also has support dates of the longest form.
func TestSupportKeepsReferences(t *testing.T) {
	in := longCapFixture(t, 9).input()
	plain := built(t, in)
	longest := model.Support{Status: model.SupportSupported, Line: strings.Repeat("1", 40), Until: "2030-01-31",
		Source: "https://" + strings.Repeat("s", 300), Checked: "2026-12-23"}
	in.Support = func(int, string, string, string) model.Support { return longest }
	dated := built(t, in)
	over := false
	for i := range dated.Records {
		r := dated.Records[i]
		line, err := EncodeRecord(r)
		if err != nil || schema.DependencyRecordOverCap(line) {
			t.Fatalf("%s: %d bytes, %v", r.ID, len(line), err)
		}
		over = over || len(line) > RecordLimit
		if r.Kind == KindDependency && (r.Support == nil || *r.Support.Installed != longest) {
			t.Errorf("%s: support %+v", r.ID, r.Support)
		}
		r.Support = nil
		for n := range r.Alternatives {
			r.Alternatives[n].Support = nil
		}
		if !reflect.DeepEqual(r, plain.Records[i]) {
			t.Errorf("%s changed because of its support dates", r.ID)
		}
	}
	if !over {
		t.Error("no record is over the base limit with its dates, so the limit is not tested")
	}
	data, err := Encode(dated.Records)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Decode(data); err != nil {
		t.Error(err)
	}
}

func TestSupportRecordLimit(t *testing.T) {
	record := func(base, support int) []byte {
		return []byte(`{"id":"` + strings.Repeat("i", base) + `","support":{"installed":{"source":"` + strings.Repeat("s", support) + `"}}}`)
	}
	for name, tc := range map[string]struct {
		line []byte
		over bool
	}{
		"dates beyond the base limit": {record(4000, 1000), false},
		"base over its limit":         {record(4200, 10), true},
		"dates over their limit":      {record(4000, schema.SupportRecordLimit+200), true},
		"a text named support":        {[]byte(`{"support":"` + strings.Repeat("s", 5000) + `"}`), true},
		"alternatives":                {[]byte(`{"id":"` + strings.Repeat("i", 4000) + `","alternatives":[{"kind":"minimum","support":{"source":"` + strings.Repeat("s", 900) + `"}}]}`), false},
		"members at their limit":      {[]byte(`{"other_members":["` + strings.Repeat("m", schema.MemberRecordLimit-100) + `"],"support":{"source":"` + strings.Repeat("s", 900) + `"}}`), false},
		"members over their limit":    {[]byte(`{"other_members":["` + strings.Repeat("m", schema.MemberRecordLimit) + `"],"support":{"source":"` + strings.Repeat("s", 900) + `"}}`), true},
	} {
		if got := schema.DependencyRecordOverCap(tc.line); got != tc.over {
			t.Errorf("%s: over %v, want %v", name, got, tc.over)
		}
	}
}

// TestSupportOfRecord: the installed version, the target and each alternative have their own
// dates, looked up for the dependency's own location.
func TestSupportOfRecord(t *testing.T) {
	in := projectedFixture(t, false).input()
	in.Support = func(_ int, location, name, version string) model.Support {
		return model.Support{Status: model.SupportUnknown, Line: path.Base(location) + "|" + name + "|" + version}
	}
	r := byID(built(t, in).Records)["dep:package.json:zz-runner"]
	prefix := "zz-runner|zz-runner|"
	if r.Support == nil || r.Support.Installed.Line != prefix || r.Support.Target == nil || r.Support.Target.Line != prefix+"3.0.0" {
		t.Fatalf("support %+v", r.Support)
	}
	if len(r.Alternatives) != 3 {
		t.Fatalf("alternatives %+v", r.Alternatives)
	}
	for _, a := range r.Alternatives {
		if a.Support == nil || a.Support.Line != prefix+a.Target {
			t.Errorf("alternative %s: %+v", a.Target, a.Support)
		}
	}
}
