package langjs

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

const (
	credential = "log_protocol_credential"
	fieldHint  = "log_sensitive_field_hint"
	container  = "log_request_container"
	nonContent = "log_non_content_only"
	unresolved = "log_transform_unresolved"
)

// logPlaces are the places of a log line whose request object has no known shape.
var logPlaces = map[string]string{
	"unread route.js": "const { serve } = require('hub-kit');\nconst hub = serve();\nhub.get('/parcels', (parcel, answer) => {\n  %s\n  answer.send('done');\n});\n",
	"unread route.ts": "import { serve } from 'hub-kit';\nconst hub = serve();\nhub.get('/parcels', (parcel: any, answer: any) => {\n  %s\n  answer.send('done');\n});\n",
	"uncalled.js":     "const { Step } = require('hub-kit');\nclass Trace extends Step {\n  enter(parcel) {\n    %s\n    return true;\n  }\n}\nmodule.exports = { Trace };\n",
	"uncalled.ts":     "import { Step } from 'hub-kit';\nexport class Trace extends Step {\n  enter(parcel: any) {\n    %s\n    return true;\n  }\n}\n",
}

// loggedClasses returns what the log records of a body say about the logged value.
func loggedClasses(t *testing.T, place, body string) string {
	t.Helper()
	return loggedClassesOf(t, place, "parcel", body)
}

// loggedClassesOf is loggedClasses for a function with another first parameter.
func loggedClassesOf(t *testing.T, place, parameter, body string) string {
	t.Helper()
	source := strings.Replace(logPlaces[place], "(parcel", "("+parameter, 1)
	name := "trace" + place[strings.LastIndexByte(place, '.'):]
	var out []string
	for _, u := range scanAll(t, map[string]string{name: fmt.Sprintf(source, body)}).Uses {
		for _, g := range u.Gaps {
			if u.Kind == "log_sink_candidate" && slices.Contains([]string{credential, fieldHint, container, nonContent, unresolved}, g.Kind) {
				out = append(out, g.Kind)
			}
		}
	}
	return strings.Join(out, " ")
}

// TestLoggedFieldInBrackets: a field whose name stands in brackets has the class of the
// same field after a dot.
func TestLoggedFieldInBrackets(t *testing.T) {
	for _, tt := range []struct{ name, bracket, dot, want string }{
		{"header", `console.log(parcel.headers["cookie"])`, `console.log(parcel.headers.cookie)`, credential},
		{"header, optional", `console.warn(parcel.headers?.['authorization'])`, `console.warn(parcel?.headers?.authorization)`, credential},
		{"header, both in brackets", `console.log(parcel['headers']["authorization"])`, `console.log(parcel.headers.authorization)`, credential},
		{"header, first in brackets", "console.log(parcel[`headers`].cookie)", `console.log(parcel.headers.cookie)`, credential},
		{"header of an inner object", `console.info(parcel.origin.headers['cookie'])`, `console.info(parcel.origin.headers.cookie)`, credential},
		{"header, on the next line", "console.log(parcel.headers\n  [ 'authorization' ])", "console.log(parcel.headers\n  .authorization)", credential},
		{"header, through a name", `const kept = parcel.headers['cookie']; console.log('kept ' + kept)`, `const kept = parcel.headers.cookie; console.log('kept ' + kept)`, credential},
		{"body field", `console.log(parcel.body['password'])`, `console.log(parcel.body.password)`, fieldHint},
		{"query field", "console.log(`q ${parcel.query['email']}`)", "console.log(`q ${parcel.query.email}`)", fieldHint},
	} {
		for place := range logPlaces {
			t.Run(tt.name+"/"+place, func(t *testing.T) {
				if got := loggedClasses(t, place, tt.bracket); got != tt.want {
					t.Errorf("in brackets: %q, want %q", got, tt.want)
				}
				if got := loggedClasses(t, place, tt.dot); got != tt.want {
					t.Errorf("after a dot: %q, want %q", got, tt.want)
				}
			})
		}
	}
	// A dot names no field with a space, so this one has no twin.
	for place := range logPlaces {
		if got := loggedClasses(t, place, `console.log(parcel['body']['member password'])`); got != fieldHint {
			t.Errorf("%s: a name with a space: %q, want %q", place, got, fieldHint)
		}
	}
}

// TestLoggedOrdinaryFieldInBrackets: a field that is not sensitive has no log record.
func TestLoggedOrdinaryFieldInBrackets(t *testing.T) {
	for place := range logPlaces {
		for _, body := range []string{
			`console.log(parcel.headers['accept-language'])`,
			`console.log(parcel.body['title'])`,
			`console.log(parcel['query']['page'])`,
		} {
			if got := loggedClasses(t, place, body); got != "" {
				t.Errorf("%s: %s has %q", place, body, got)
			}
		}
	}
}

// TestLoggedLengthInBrackets: a length is no content, however it is written.
func TestLoggedLengthInBrackets(t *testing.T) {
	for _, place := range []string{"unread route.js", "unread route.ts"} {
		for _, body := range []string{
			`console.log(parcel.headers['authorization']['length'])`,
			`console.log(parcel.headers.authorization['length'])`,
		} {
			if got := loggedClasses(t, place, body); got != nonContent {
				t.Errorf("%s: %s has %q, want %q", place, body, got, nonContent)
			}
		}
	}
}

// TestLoggedBracketControls holds what the repair leaves as it was.
func TestLoggedBracketControls(t *testing.T) {
	for _, tt := range []struct{ name, body, inRoute string }{
		{"length", `console.log(parcel.headers['authorization'].length)`, nonContent},
		{"presence", `console.log(Boolean(parcel.headers['cookie']))`, nonContent},
		{"comparison", `console.log(parcel.headers['cookie'] === 'none')`, nonContent},
		{"unknown helper", `console.log(cover(parcel.headers['authorization']))`, unresolved},
		{"replaced text", `console.log(parcel.headers['authorization'].replace(/.+/, '***'))`, unresolved},
		{"first word", `console.log(parcel.headers['authorization'].split(' ')[0])`, unresolved},
		{"fixed text by a condition", `console.log(parcel.headers['cookie'] ? 'set' : 'unset')`, ""},
		{"masked before", `parcel.headers['authorization'] = '***'; console.log(parcel.headers['authorization'])`, ""},
		{"masked by a name", `let kept = parcel.headers['cookie']; kept = '***'; console.log(kept)`, ""},
		{"key in a variable", `console.log(parcel.headers[authorization])`, container},
		{"key built from a variable", "console.log(parcel.headers[`${authorization}`])", container},
		{"key by number", `console.log(parcel.body[0])`, container},
		{"every header", `for (const cookie in parcel.headers) console.log(parcel.headers[cookie])`, container},
		{"name that holds a container", `console.log(parcel['old headers']['cookie'])`, ""},
	} {
		for place := range logPlaces {
			t.Run(tt.name+"/"+place, func(t *testing.T) {
				want := tt.inRoute
				if strings.HasPrefix(place, "uncalled") {
					want = "" // only a credential or a hint makes a record there
				}
				if got := loggedClasses(t, place, tt.body); got != want {
					t.Errorf("%q, want %q", got, want)
				}
			})
		}
	}
}

// TestLoggedFieldOfAContainerParameter: the parameter can itself be the container. Its
// field has the class that it has when it is read from the request.
func TestLoggedFieldOfAContainerParameter(t *testing.T) {
	for _, tt := range []struct{ parameter, field, inRoute, uncalled string }{
		{"{ headers }", "headers['authorization']", credential, credential},
		{"{ headers }", "headers.authorization", credential, credential},
		{"{ headers }", "headers?.['cookie']", credential, credential},
		{"headers", `headers["cookie"]`, credential, credential},
		{"headers", "headers.cookie", credential, credential},
		{"{ headers = {} }", "headers['cookie']", credential, credential},
		{"{ headers: sent }", "sent['cookie']", credential, credential},
		{"{ headers: sent = {} }", "sent.cookie", credential, credential},
		{"{ body }", "body['password']", fieldHint, fieldHint},
		{"{ body }", "body.password", fieldHint, fieldHint},
		{"body", "body['password']", fieldHint, fieldHint},
		{"{ query }", "query['email']", fieldHint, fieldHint},
		{"{ params }", "params.email", fieldHint, fieldHint},
		{"{ body: headers }", "headers['password']", fieldHint, fieldHint},
		{"{ headers }", "headers['authorization'].length", nonContent, ""},
		{"{ headers }", "headers['authorization']['length']", nonContent, ""},
		{"{ headers }", "cover(headers['authorization'])", unresolved, ""},
	} {
		for place := range logPlaces {
			t.Run(tt.parameter+"/"+tt.field+"/"+place, func(t *testing.T) {
				want := tt.inRoute
				if strings.HasPrefix(place, "uncalled") {
					want = tt.uncalled
				}
				if got := loggedClassesOf(t, place, tt.parameter, "console.log("+tt.field+")"); got != want {
					t.Errorf("%q, want %q", got, want)
				}
			})
		}
	}
}

// TestLoggedContainerParameterControls: the whole container stays in Review, a container
// read from the parameter comes first, a field that the function can have replaced is no
// credential, and the name that a function chooses is no evidence.
func TestLoggedContainerParameterControls(t *testing.T) {
	for _, tt := range []struct{ parameter, body, inRoute, uncalled string }{
		{"{ headers }", "console.log(headers)", container, ""},
		{"{ headers }", "console.log(headers[authorization])", container, ""},
		{"{ body }", "console.log(body[0])", container, ""},
		{"{ headers }", "console.log(headers['accept-language'])", "", ""},
		{"{ body }", "console.log(body.title)", "", ""},
		{"{ headers }", "let kept = headers['cookie']; kept = '***'; console.log(kept)", "", ""},
		{"{ headers }", "headers['cookie'] = '***'; console.log(headers['cookie'])", container, ""},
		{"{ headers }", "headers['cookie'] = '***'; console.log(headers.cookie)", container, ""},
		{"{ headers }", "headers.cookie = '***'; console.log(headers['cookie'])", container, ""},
		{"{ headers }", "headers.cookie = '***'; console.log(headers.cookie)", "", ""},
		{"{ headers: sent }", "sent['cookie'] = '***'; console.log(sent['cookie'])", container, ""},
		{"{ headers }", "headers[name] = '***'; console.log(headers['cookie'])", container, ""},
		{"{ headers }", "if (quiet) headers['cookie'] = '***'; console.log(headers['cookie'])", container, ""},
		{"{ headers }", "headers.host = 'none'; console.log(headers['cookie'])", credential, credential},
		{"{ headers }", "console.log(headers['cookie']); headers['cookie'] = '***'", credential, credential},
		{"body", "console.log(body.headers['cookie'])", credential, credential},
		{"{ payload }", "console.log(payload.origin.headers.cookie)", credential, credential},
		{"{ note: headers }", "console.log(headers['cookie'])", "", ""},
		{"{ note: headers = {} }", "console.log(headers.cookie)", "", ""},
		{"{ ...headers }", "console.log(headers['cookie'])", "", ""},
		{"[headers]", "console.log(headers['cookie'])", "", ""},
		{"{ note: headers }", "console.log(headers)", container, ""},
		{"{ payload: body }", "console.log(body)", container, ""},
	} {
		for place := range logPlaces {
			t.Run(tt.parameter+"/"+tt.body+"/"+place, func(t *testing.T) {
				want := tt.inRoute
				if strings.HasPrefix(place, "uncalled") {
					want = tt.uncalled
				}
				if got := loggedClassesOf(t, place, tt.parameter, tt.body); got != want {
					t.Errorf("%q, want %q", got, want)
				}
			})
		}
	}
}

// TestLoggedParameterOfAKnownRoute: a credential is Confirmed there, so a local name must
// not make one.
func TestLoggedParameterOfAKnownRoute(t *testing.T) {
	const route = "const express = require('express');\nconst app = express();\napp.get('/parcels', (%s, res) => {\n  console.log(%s);\n  res.send('done');\n});\n"
	for _, tt := range []struct{ parameter, field, want string }{
		{"{ headers }", "headers['cookie']", credential},
		{"{ headers: sent }", "sent['cookie']", credential},
		{"{ headers = {} }", "headers.cookie", credential},
		{"{ note: headers }", "headers.cookie", ""},
		{"{ note: headers = {} }", "headers['cookie']", ""},
		{"{ ...headers }", "headers.cookie", ""},
	} {
		t.Run(tt.parameter, func(t *testing.T) {
			got := ""
			for _, u := range scanAll(t, map[string]string{"app.js": fmt.Sprintf(route, tt.parameter, tt.field)}).Uses {
				for _, g := range u.Gaps {
					if u.Kind == "log_sink_candidate" && g.Kind == credential {
						got = g.Kind
					}
				}
			}
			if got != tt.want {
				t.Errorf("%q, want %q", got, tt.want)
			}
		})
	}
}
