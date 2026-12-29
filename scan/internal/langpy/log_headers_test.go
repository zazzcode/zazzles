package langpy

import (
	"slices"
	"strings"
	"testing"
)

const headerLogHead = "import logging\nfrom courier_kit import Hook\nlog = logging.getLogger(__name__)\n"

// headerLogs reads the body in a method that the project does not call and in a route known
// by its form, and returns the claims of the log records of each.
func headerLogs(t *testing.T, body string) map[string][]string {
	t.Helper()
	// Without a list of field names, the name of a part makes the reader look at the function.
	body = strings.ReplaceAll("form = other\n"+body, "\n", "\n        ")
	out := map[string][]string{}
	for place, source := range map[string]string{
		"function that nobody calls": "class Trace(Hook):\n    def enter(self, parcel, other):\n        " + body + "\n        return True\n",
		"route known by its form":    "app = Hook()\n@app.get('/parcels')\ndef show(parcel, other):\n        " + body + "\n        return 'ok'\n",
	} {
		r := pythonReport(t, map[string]string{"trace.py": headerLogHead + source})
		for _, u := range r.Uses {
			if u.Kind != "log_sink_candidate" {
				continue
			}
			for _, g := range u.Gaps {
				if strings.HasPrefix(g.Kind, "log_") && g.Kind != "log_destination_unresolved" {
					out[place] = append(out[place], g.Kind)
				}
			}
		}
	}
	return out
}

// A header that HTTP gives a credential is one by the place it is read from, also when the
// reader does not know the object.
func TestPythonCredentialHeaderOfAnUnknownObject(t *testing.T) {
	bodies := map[string]string{
		"nested object":          "log.info(parcel.origin.request.headers.get('Authorization'))",
		"nested object, by key":  "log.info(parcel.origin.request.headers['Cookie'])",
		"headers in a name":      "found = parcel.headers\nlog.info(found.get('Authorization'))",
		"empty when missing":     "log.info((parcel.headers or {}).get('Authorization'))",
		"in a text":              "log.info(f\"from {parcel.headers['Authorization']}\")",
		"without spaces":         "log.info(parcel.headers['Authorization'].strip())",
		"another header is set":  "parcel.headers['X-Trace'] = 'a'\nlog.info(parcel.headers['Authorization'])",
		"set on another object":  "other['Authorization'] = parcel.headers['Authorization']\nlog.info(parcel.headers['Authorization'])",
		"removed after the log":  "log.info(parcel.headers['Authorization'])\nparcel.headers['Authorization'] = '***'",
		"beside a body, by name": "note = parcel.data\nlog.info(parcel.headers['Authorization'])",

		// A part of the value is content of it too, however the code takes the part.
		"first word, by index":     "log.info(parcel.headers['Authorization'].split(' ')[0])",
		"first word, unpacked":     "kind, _ = parcel.headers['Authorization'].split(' ')\nlog.info(kind)",
		"second word, by index":    "log.info(parcel.headers['Authorization'].split(' ')[1])",
		"second word, unpacked":    "_, rest = parcel.headers['Authorization'].split(' ')\nlog.info(rest)",
		"each word":                "for word in parcel.headers['Authorization'].split(' '):\n    log.info(word)",
		"first letters, by slice":  "log.info(parcel.headers['Authorization'][:4])",
		"first letters, by format": "log.info(f\"{parcel.headers['Authorization']:.4}\")",
		"first letters, by log":    "log.info('%.4s', parcel.headers['Authorization'])",
		"rest, by slice":           "log.info(parcel.headers['Authorization'][7:])",

		// What the code did to the object before is not read, in whatever form it stands.
		"set before, by key":         "parcel.headers['Authorization'] = '***'\nlog.info(parcel.headers['Authorization'])",
		"set before, by update":      "parcel.headers.update({'Authorization': '***'})\nlog.info(parcel.headers['Authorization'])",
		"set before, by operator":    "parcel.headers |= {'Authorization': '***'}\nlog.info(parcel.headers['Authorization'])",
		"set before, by a named key": "KEY = 'Authorization'\nparcel.headers[KEY] = '***'\nlog.info(parcel.headers['Authorization'])",
		"set before, through a name": "found = parcel.headers\nfound['authorization'] = '***'\nlog.info(found.get('Authorization'))",
		"set before, the reverse":    "found = parcel.headers\nparcel.headers['Authorization'] = '***'\nlog.info(found['Authorization'])",
		"set before, as a whole":     "parcel.headers = {'Authorization': 'none'}\nlog.info(parcel.headers['Authorization'])",
		"set before, in a loop":      "for name in ('Authorization', 'Cookie'):\n    parcel.headers[name] = '***'\nlog.info(parcel.headers['Authorization'])",
		"removed before":             "del parcel.headers['Authorization']\nlog.info(parcel.headers.get('Authorization'))",
		"object handed on before":    "scrub(parcel)\nlog.info(parcel.headers['Authorization'])",
	}
	for _, name := range []string{"Authorization", "Proxy-Authorization", "Cookie", "authorization"} {
		bodies[name+", get"] = "seen = parcel.headers.get('" + name + "', '')\nlog.info('from %s', seen)"
		bodies[name+", by key"] = "log.warning(parcel.headers['" + name + "'])"
	}
	for name, body := range bodies {
		t.Run(name, func(t *testing.T) {
			got := headerLogs(t, body)
			for _, place := range []string{"function that nobody calls", "route known by its form"} {
				if !slices.Equal(got[place], []string{"log_protocol_credential"}) {
					t.Errorf("%s: %v", place, got[place])
				}
			}
		})
	}
}

// The object of a class from a package offers the headers as self.request.headers or, as the
// server of the language does, as self.headers. The headers can also go to a function.
func TestPythonCredentialHeaderOfTheOwnObject(t *testing.T) {
	const method = "class Trace(Hook):\n    def enter(self, parcel):\n        "
	for name, tt := range map[string]struct {
		source string
		want   bool
	}{
		"request of the object":    {method + "log.info(self.request.headers.get('Authorization'))\n", true},
		"headers of the object":    {method + "log.info(self.headers['Authorization'])\n", true},
		"handed to a function":     {"def note(kept):\n    log.info(kept.headers['Authorization'])\n" + method + "note(parcel)\n", true},
		"control: called body":     {method + "log.info(self.json().headers['Authorization'])\n", false},
		"control: name of a type":  {"import kit\nclass Trace(Hook):\n    def enter(self, parcel: kit.headers):\n        log.info(parcel['Authorization'])\n", false},
		"control: name of default": {"import kit\nclass Trace(Hook):\n    def enter(self, parcel=kit.headers):\n        log.info(parcel['Authorization'])\n", false},
	} {
		t.Run(name, func(t *testing.T) {
			r := pythonReport(t, map[string]string{"trace.py": headerLogHead + tt.source})
			if len(r.Uses) != 1 || gapKind(r.Uses[0].Gaps, "log_protocol_credential") != tt.want || gapKind(r.Uses[0].Gaps, "log_sensitive_field_hint") == tt.want {
				t.Errorf("credential is not %v: %+v", tt.want, r.Uses)
			}
		})
	}
}

// Controls: these hold with and without the class of the header. No read here is a credential
// by its place. An empty want is a log without a record.
func TestPythonHeaderControls(t *testing.T) {
	const hint, helper = "log_sensitive_field_hint", "log_transform_unresolved"
	for name, tt := range map[string]struct{ body, want string }{
		"unknown helper":        {"log.info(shorten(parcel.headers['Authorization']))", helper},
		"digest":                {"import hashlib\nlog.info(hashlib.sha256(parcel.headers['Authorization'].encode()).hexdigest())", helper},
		"compared by a call":    {"import hmac\nlog.info(hmac.compare_digest(parcel.headers['Authorization'], other))", helper},
		"ordinary header":       {"log.info(parcel.headers['User-Agent'])", ""},
		"header of the project": {"log.info(parcel.headers.get('X-Api-Token'))", hint},

		"field of data":                 {"log.info(parcel.data.get('authorization'))", hint},
		"field of data, by key":         {"log.info(parcel.data['authorization'])", hint},
		"attribute of data":             {"log.info(parcel.data.authorization)", hint},
		"headers in data":               {"log.info(parcel.data.headers['authorization'])", hint},
		"plain dictionary":              {"log.info(parcel['authorization'])", hint},
		"plain dictionary, get":         {"log.info(parcel.get('authorization'))", hint},
		"key headers of plain data":     {"log.info(parcel['headers']['authorization'])", hint},
		"key with a dot":                {"log.info(parcel['kept.headers']['authorization'])", hint},
		"name headers of plain data":    {"headers = parcel\nlog.info(headers['Authorization'])", hint},
		"other table of the server":     {"log.info(parcel.environ['authorization'])", hint},
		"attribute of the object":       {"log.info(parcel.authorization)", hint},
		"ordinary cookie":               {"log.info(parcel.cookies.get('theme'))", ""},
		"headers of a called body":      {"log.info(parcel.json().headers['authorization'])", hint},
		"headers of a body, by name":    {"note = parcel.body()\nlog.info(note.headers['authorization'])", hint},
		"headers of an unknown call":    {"log.info(parcel.send().headers['authorization'])", hint},
		"headers of a key":              {"log.info(parcel['kept'].headers['authorization'])", hint},
		"headers of a key, by get":      {"log.info(parcel.get('kept').headers['authorization'])", hint},
		"headers of an item":            {"log.info(parcel.kept[0].headers['authorization'])", hint},
		"headers of an item, in a loop": {"for one in parcel.kept:\n    log.info(one.headers['authorization'])", hint},
		"headers of an item, unpacked":  {"one, _ = parcel.kept\nlog.info(one.headers['authorization'])", hint},
		"object of the headers":         {"log.info(parcel.headers.limits['cookie'])", hint},
		"attribute of that object":      {"log.info(parcel.headers.limits.cookie)", hint},
		"table in the headers":          {"log.info(parcel.headers['limits']['cookie'])", hint},
		"item of the headers":           {"log.info(parcel.headers[0]['cookie'])", hint},
		"unknown read of the headers":   {"log.info(parcel.headers.has('Authorization'))", hint},
		"unknown call on the field":     {"log.info(parcel.headers['Authorization'].redacted())", hint},
		"unknown call on a part":        {"log.info(parcel.headers['Authorization'].split(' ')[1].redacted())", hint},
		"object that the code makes":    {"import kit\nreply = kit.Reply()\nreply.headers['Authorization'] = 'none'\nlog.info(reply.headers['Authorization'])", ""},
	} {
		t.Run(name, func(t *testing.T) {
			for _, place := range []string{"function that nobody calls", "route known by its form"} {
				if got := strings.Join(headerLogs(t, tt.body)[place], " "); got != tt.want {
					t.Errorf("%s: %q, want %q", place, got, tt.want)
				}
			}
		})
	}
	// A fact of the header is no content. A function that nobody calls has no record of it.
	for name, body := range map[string]string{
		"length":     "log.info(len(parcel.headers.get('Authorization', '')))",
		"presence":   "log.info(bool(parcel.headers.get('Authorization')))",
		"comparison": "log.info(parcel.headers['Authorization'] == other)",
	} {
		t.Run(name, func(t *testing.T) {
			got := headerLogs(t, body)
			if slices.ContainsFunc(got["route known by its form"], func(kind string) bool { return kind != "log_non_content_only" }) || len(got["route known by its form"]) == 0 || len(got["function that nobody calls"]) != 0 {
				t.Errorf("%v", got)
			}
		})
	}
}
