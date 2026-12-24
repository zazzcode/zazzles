package analysis

import (
	"bytes"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"
	"unicode/utf8"
)

// TestSavedTextMatchesByteChecks: the stream check of the text gives what
// utf8.Valid and validSavedSurrogates give for the same bytes, wherever a
// write cuts them.
func TestSavedTextMatchesByteChecks(t *testing.T) {
	for _, data := range []string{
		``,
		`{"a":"plain"}`,
		`{"a":"é ü € 𝄞 日本"}`,
		`{"a":"\n\t\"\\\/"}`,
		`{"a":"\\ud800"}`,
		`{"a":"\\\ud800\udc00"}`,
		`{"a":"\ud800\udc00"}`,
		`{"a":"\uD800\uDFFF"}`,
		`{"a":"\ud800"}`,
		`{"a":"\udc00"}`,
		`{"a":"\ud800\ud800"}`,
		`{"a":"\ud800\n"}`,
		`{"a":"\ud800x\udc00"}`,
		`{"a":"\ud800\u0041"}`,
		`{"a":"\udbff\udfff","b":"\u0041\u00e9"}`,
		`{"a":"\u12g4"}`,
		`{"a":"x\\"}`,
		"{\"a\":\"\xff\"}",
		"{\"a\":\"\xc3\"}",
		"{\"a\":\"\xc3\x28\"}",
		"{\"a\":\"\xe2\x82\"}",
		"{\"a\":\"\xc0\x80\"}",
		"{\"a\":\"\xed\xa0\x80\"}",
		"{\"a\":\"\xf0\x9d\x84\x9e\"}",
		"{\"a\":\"\xf0\x9d\x84\"}",
		"{\"a\":\"\x80\x80\x80\x80\"}",
		"\xf4\x90\x80\x80",
		"\xe2\x82\xac\xe2\x82",
	} {
		want := utf8.Valid([]byte(data)) && validSavedSurrogates([]byte(data))
		for cut := 0; cut <= len(data); cut++ {
			var text savedText
			text.Write([]byte(data[:cut]))
			text.Write([]byte(data[cut:]))
			if got := text.end(); got != want {
				t.Errorf("%q cut at %d: got %v, want %v", data, cut, got, want)
			}
		}
		var text savedText
		for i := range len(data) {
			text.Write([]byte{data[i]})
		}
		if got := text.end(); got != want {
			t.Errorf("%q one byte at a time: got %v, want %v", data, got, want)
		}
	}
}

// TestRunFindingsStreamMatchesBytes: the stream checks of a run's findings
// accept exactly what CheckSavedVersion and CheckRunJSON(data, true) accept,
// and the stream decode gives the report DecodeRunFindings gives.
func TestRunFindingsStreamMatchesBytes(t *testing.T) {
	sample, err := os.ReadFile("../../testdata/saved-reports/python-insecure-app/findings.json")
	if err != nil {
		t.Fatal(err)
	}
	const prefix = `{"schema_version":4,"presentation_version":7,"uses":[]`
	cases := []string{
		string(sample),
		prefix + `}`,
		" \n" + prefix + "}\n",
		prefix + `,"ext":"\ud800\udc00"}`,
		prefix + `,"ext":"\ud800"}`,
		prefix + `,"ext":"` + string([]byte{0xff}) + `"}`,
		prefix + `,"ext":{"k":0,"\u006b":1}}`,
		prefix + `,"schema_vers\u0069on":3}`,
		prefix + `,"ſchema_version":3}`,
		prefix + `,"USES":[]}`,
		prefix + `,"findings":null}`,
		prefix + `,"meta":` + strings.Repeat("[", 80) + "0" + strings.Repeat("]", 80) + "}",
		prefix + `}x`,
		prefix + `} {}`,
		prefix,
		`{"schema_version":3,"presentation_version":7,"uses":[]}`,
		`{"schema_version":4,"presentation_version":7,"uses":[],"shared_code":{"version":2,"places":[]}}`,
		`{"schema_version":4,"presentation_version":7,"uses":{}}`,
		`[]`,
	}
	for _, change := range [][2]string{
		{`"schema_version": 4`, `"schema_version": 3`},
		{`"uses": [`, `"Uses": [`},
		{`"status": "`, `"status": 1, "x": "`},
	} {
		if !bytes.Contains(sample, []byte(change[0])) {
			t.Fatalf("sample lacks %q", change[0])
		}
		cases = append(cases, strings.Replace(string(sample), change[0], change[1], 1))
	}
	accepted := 0
	for _, data := range cases {
		code, _ := CheckRunJSON([]byte(data), true)
		want := CheckSavedVersion([]byte(data)) == nil && code == ""
		for name, open := range map[string]func() io.Reader{
			"whole":    func() io.Reader { return strings.NewReader(data) },
			"one byte": func() io.Reader { return iotest.OneByteReader(strings.NewReader(data)) },
		} {
			if got := RunFindingsHeadFrom(open()) && RunFindingsWireFrom(open()); got != want {
				t.Errorf("%s %.80q: got %v, want %v", name, data, got, want)
			}
		}
		if !want {
			continue
		}
		accepted++
		wantReport, wantErr := DecodeRunFindings([]byte(data))
		gotReport, gotErr := DecodeRunFindingsFrom(iotest.HalfReader(strings.NewReader(data)))
		if (gotErr == nil) != (wantErr == nil) || !reflect.DeepEqual(gotReport, wantReport) {
			t.Errorf("%.80q: the stream decode differs: %v, %v", data, gotErr, wantErr)
		}
	}
	if accepted < 4 {
		t.Fatalf("only %d cases are accepted; the test needs valid reports", accepted)
	}
}
