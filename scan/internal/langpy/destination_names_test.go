package langpy

import (
	"fmt"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// Run the same program on each side of the move. Each route has one call,
// so a second occurrence cannot make up for a missing one.
func TestPythonDestinationNames(t *testing.T) {
	const (
		client   = analysispacks.PythonNetworkClientContract
		redirect = "python-redirect-v1"
	)
	cases := []struct {
		name, keyword, contract string
	}{
		{"ftplib.FTP", "host", client},
		{"ftplib.FTP_TLS", "host", client},
		{"smtplib.SMTP", "host", client},
		{"smtplib.SMTP_SSL", "host", client},
		{"smtplib.LMTP", "host", client},
		{"poplib.POP3", "host", client},
		{"poplib.POP3_SSL", "host", client},
		{"imaplib.IMAP4", "host", client},
		{"imaplib.IMAP4_SSL", "host", client},
		{"telnetlib.Telnet", "host", client},
		{"socket.create_connection", "address", client},
		{"asyncio.open_connection", "host", client},
		{"xmlrpc.client.ServerProxy", "uri", client},
		{"xmlrpc.client.Server", "uri", client},
		{"urllib.robotparser.RobotFileParser", "url", client},
		{"flask.redirect", "location", redirect},
		{"django.shortcuts.redirect", "to", redirect},
		{"django.http.HttpResponseRedirect", "redirect_to", redirect},
		{"django.http.HttpResponsePermanentRedirect", "redirect_to", redirect},
		{"starlette.responses.RedirectResponse", "url", redirect},
		{"fastapi.responses.RedirectResponse", "url", redirect},
		{"aiohttp.web.HTTPFound", "location", redirect},
		{"aiohttp.web.HTTPMovedPermanently", "location", redirect},
		{"aiohttp.web.HTTPSeeOther", "location", redirect},
		{"flask.redirect", "other", ""},
		{"ftplib.FTP", "other", ""},
	}
	var src strings.Builder
	src.WriteString("import ftplib, smtplib, poplib, imaplib, telnetlib, socket, asyncio, xmlrpc.client, urllib.robotparser\n")
	src.WriteString("import flask, django.shortcuts, django.http, starlette.responses, fastapi.responses, aiohttp.web\n")
	src.WriteString("from flask import Flask, request\napp = Flask(__name__)\n")
	for i, c := range cases {
		arg := "request.args['value']"
		if c.contract == redirect {
			arg = "'/notes/' + " + arg
		}
		fmt.Fprintf(&src, "\n@app.route('/case%d')\ndef case%d():\n    return %s(%s=%s)\n", i, i, c.name, c.keyword, arg)
	}
	report := pythonReport(t, map[string]string{"app.py": src.String()})
	present, byRoute := destinationUsesByRoute(report)
	for i, c := range cases {
		t.Run(c.name+"-"+c.keyword, func(t *testing.T) {
			path := fmt.Sprintf("/case%d", i)
			if !present[path] {
				t.Fatalf("missing route %s", path)
			}
			got := byRoute[path]
			if c.contract == "" {
				if len(got) != 0 {
					t.Errorf("unexpected record for a different keyword")
				}
				return
			}
			short := c.name[strings.LastIndexByte(c.name, '.')+1:]
			if dangerousNames[short] != (c.name != "xmlrpc.client.Server") {
				t.Errorf("unexpected index membership for %q", short)
			}
			if len(got) != 1 || got[0].APIModel == nil || got[0].APIModel.ID != c.contract {
				t.Fatalf("want one %s, got %d records", c.contract, len(got))
			}
			u := got[0]
			if c.contract == client {
				if u.Outbound == nil || u.Outbound.Operation != c.name {
					t.Errorf("missing client %q", c.name)
				}
				return
			}
			if u.Redirect == nil || u.Redirect.Operation != c.name {
				t.Errorf("missing redirect %q", c.name)
			}
			for _, e := range u.Context {
				if e.Kind == analysispacks.DestinationLiteralStart && e.Text == "/notes/" {
					return
				}
			}
			t.Error("missing destination prefix")
		})
	}
}

func destinationUsesByRoute(report *analysis.AnalysisReport) (map[string]bool, map[string][]analysis.CandidateUse) {
	routes := make(map[string]string)
	present := make(map[string]bool)
	for _, e := range report.Entries {
		if e.Function == nil {
			routes[e.ID] = e.HTTPRoute().PathPattern
			present[routes[e.ID]] = true
		}
	}
	byRoute := make(map[string][]analysis.CandidateUse)
	for _, u := range report.Uses {
		if u.Redirect != nil || u.Outbound != nil {
			route := routes[u.EntryID]
			byRoute[route] = append(byRoute[route], u)
		}
	}
	return present, byRoute
}

func TestPythonDestinationConsumers(t *testing.T) {
	f := &pythonFlow{}
	if !f.knownRedirect("flask.redirect") || f.knownRedirect("redirect") || f.knownRedirect("flask.redirect_extra") {
		t.Error("redirect registration must use the entire qualified name")
	}
	v, ok := f.frameworkCall(nil, "flask.redirect", nil, nil, pythonValue{})
	if !ok || !v.rendered || v.binding != "non_html" {
		t.Errorf("unexpected Flask response classification %+v", v)
	}

	// The generic short name stays out of the index. A qualified call
	// in a function with no route still has to be found.
	r := pythonReport(t, map[string]string{"main.py": "import xmlrpc.client\ndef job(a):\n    return xmlrpc.client.Server(a)\n"})
	for _, u := range r.Uses {
		if u.Outbound != nil && u.Outbound.Operation == "xmlrpc.client.Server" {
			return
		}
	}
	t.Fatal("missing qualified client call")
}
