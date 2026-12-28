package parse

import (
	"strings"
	"testing"
)

// Each piece is markup, or one of: {e} an escaped value, {r} output that
// was not read, {} a template tag that writes nothing.
func placement(pieces string) (string, bool) {
	var p HTMLPlacement
	for len(pieces) > 0 {
		open := strings.Index(pieces, "{")
		if open < 0 {
			p.Text(pieces)
			break
		}
		end := open + strings.Index(pieces[open:], "}")
		p.Text(pieces[:open])
		switch pieces[open+1 : end] {
		case "e":
			p.Context()
			p.Escaped()
		case "r":
			p.Lose()
		}
		pieces = pieces[end+1:]
		if pieces == "" {
			p.Text("")
		}
	}
	return p.Context()
}

func TestHTMLPlacementSamePlace(t *testing.T) {
	for _, tc := range []struct {
		before, body string
		same         bool
	}{
		{"", "<p>x</p>", true},
		{"<script>var a = ", "1", true},
		{"<style>", "p{}", true},
		{"<script>", "", true},
		{"<a title=\"", "x", true},
		{"<noscript>", "<img src=\"x\">", true},
		{"<noscript>", "<!-- x -->", true},
		{"<noscript><a title='x'>", "<b title=\"x\"></b>", true},
		{"<title>", "<b", false},
		{"", "<script>", false},
		{"<script>", "</script>", false},
		{"<script>", "</script><script>", true},
		{"<script>", "</script><style>", false},
		{"<script>", "<!--", false},
		{"<script>", "<", false},
		{"<script>", "</scr", false},
		{"<title>", "</title>", false},
		{"<a title=\"", "\" id='", false},
		{"<a title=\"", "\" title='", false},
		{"<a ", "", false},
		{"", "<svg>", false},
		{"", "{r}", false},
	} {
		var before HTMLPlacement
		before.Text(tc.before)
		after := before
		if tc.body == "{r}" {
			after.Lose()
		} else {
			after.Text(tc.body)
		}
		if before.SamePlace(after) != tc.same || after.SamePlace(before) != tc.same {
			t.Errorf("%q then %q: same place %v, want %v", tc.before, tc.body, !tc.same, tc.same)
		}
	}
	// No piece can follow in a tag, so it is no place.
	var tag HTMLPlacement
	if tag.Text("<a "); tag.SamePlace(tag) {
		t.Error("a tag that is half read is a place")
	}
}

func TestHTMLPlacement(t *testing.T) {
	for _, tc := range []struct{ pieces, want string }{
		{"<p>", "html_text"},
		{"<p>{e}</p><b>", "html_text"},
		{"<script>", "script"},
		{"<SCRIPT type=module>var a = ", "script"},
		{"<script></script>", "html_text"},
		{"<script></scripture>", "script"},
		{"<script></script\n>", "html_text"},
		{"<script>a</script x=\"", "html_attribute"},
		{"<style>", "style"},
		{"<style></style>", "html_text"},
		{"<a href=\"", "url"},
		{"<a href='/x?q=", "url"},
		{"<a href=", "url"},
		{"<a title=\"it's ", "html_attribute"},
		{"<a title=x", "unquoted_attribute"},
		{"<a onclick=\"", "active_attribute"},
		{"<a style=", "active_attribute"},
		{"<iframe srcdoc=\"", "active_attribute"},
		{"<a title=\"x\" ", "html_tag"},
		{"<a ", "html_tag"},
		{"<a title=\"<script>\">", "html_text"},
		{"<a title='\"<script>'>", "html_text"},
		{"<a title=x\"y><script>", "script"},
		{"<a \"x>y\"><script>", "script"},
		{"<!DOCTYPE html><p>", "html_text"},
		{"<!-- <script> -->", "html_text"},
		{"<!-- > <a title=\"--><script>\">", "script"},
		{"<!--><script>", "script"},
		{"<!---><script>", "script"},
		{"<!-- --!><script>", "script"},
		{"<!-- ---!><script>-->", "script"},
		{"a < b <script>", "script"},
		{"</><script>", "script"},
		{"</ a=\"><script>\">", "script"},
		{"<? a=\"><script>\">", "script"},
		{"<br/><script/>", "script"},
		// Only a script with "<!--" and then "<script" has a closing tag that
		// may not end it.
		{"<script><!-- </script>", "html_text"},
		{"<script><!-- a --></script><p>", "html_text"},
		{"<script><!--<script></script>", ""},
		{"<script><!-- a <SCRIPT ></script>", ""},
		{"<script>'<script'; <!-- </script>", "html_text"},
		{"<style><!-- p{} --></style><p>", "html_text"},
		{"<style><!-- <script> </style><p>", "html_text"},
		{"<title>a</title><p>", "html_text"},
		{"<textarea>{e}</textarea>", "html_text"},
		{"<noscript><img src=\"x\"></noscript>", "html_text"},
		{"<textarea><a title=\"</textarea><script>\">", ""},
		{"<title><script></title>", ""},
		// Inside SVG and MathML these elements hold markup, and the walk does
		// not know where that content ends.
		{"<svg><title>a</title></svg>", ""},
		{"<svg><style><a title=\"</style><b title='\"><script>", ""},
		{"<math><script>", ""},
		{"<svg/><script>", ""},
		{"<svg></svg><textarea>", ""},
		{"<select><style><a title=\"</style><b title='\"><script>", ""},
		{"<select><option>a</option></select><script>", ""},
		{"<select><option>a</option></select><p>", "html_text"},
		{"<svg><path d=\"M0\"/></svg><p>", "html_text"},
		{"<plaintext>", ""},
		{"<svg><![CDATA[ x ]]>", ""},

		// Pieces join in text, in a quoted value and in a script or style body.
		{"<p>{}</p>", "html_text"},
		{"<a class=\"a {}b\" href=\"", "url"},
		{"<a href=\"/x/{e}\" title=\"", "html_attribute"},
		{"<script>var a = {};{}", "script"},
		{"<script>a{}</script>", "html_text"},
		{"<script>{e}</script>", "html_text"},
		// They do not join inside a tag or a delimiter.
		{"<scr{}ipt>", ""},
		{"<{}script>", ""},
		{"<script></scr{}ipt>", ""},
		{"<script></script{}>", ""},
		{"<script><{}/script>", ""},
		{"<script><!{}--", ""},
		{"<script>a <{e}", ""},
		{"<a {}href=\"", ""},
		{"<a href=x{} title=\"", ""},
		{"<a href={e} title=\"", ""},
		{"<a {e}>", ""},
		{"<!-- {} -->", ""},
		{"<!-- {e} -->", ""},
		{"<!{}-- -->", ""},
		{"<p>{r}</p>", ""},
		// The whitespace at the end of a piece can be absent.
		{"< {e}><p>", ""},
		{"<\n{}script>", ""},
		{"</ {}script>", ""},
		{"<p>a {} b", "html_text"},
		{"<p> {} \n{e} <b>", "html_text"},
		{"<script><! {}--<script></script>", ""},
		{"<script></scr {}ipt>", ""},
		{"<script>< {}/script>", ""},
		{"<script><!--<scr{}ipt></script>", ""},
		{"<script><scr{}ure></script>", "html_text"},
		{"<style><!{}-- </style><p>", "html_text"},
		// A part of the closing tag of a text element is a delimiter too.
		{"<title><a title=\"</ti{}\ntle><script>", ""},
		{"<title><a title=\"</title{}><script>", ""},
		{"<title><a title=\"</ti {e}", ""},
		{"<title>a{}</title><p>", "html_text"},
	} {
		got, ok := placement(tc.pieces)
		if !ok {
			got = ""
		}
		if got != tc.want {
			t.Errorf("%q: got %q, want %q", tc.pieces, got, tc.want)
		}
	}
}

// A field inside a tag has a context of its own, and loses what follows.
func TestHTMLPlacementInsideTag(t *testing.T) {
	var p HTMLPlacement
	p.Text("<input value=")
	if got, ok := p.Context(); !ok || got != "unquoted_attribute" {
		t.Errorf("got %q, %v", got, ok)
	}
	p.Escaped()
	p.Text("><p>")
	if _, ok := p.Context(); ok {
		t.Error("an unquoted value can end the attribute")
	}
}

// Each body starts and ends in plain text, or its fields have several places.
func TestHTMLPlacementRepeats(t *testing.T) {
	for _, tc := range []struct {
		before, body string
		want         bool
	}{
		{"<ul>", "<li class=\"a\"><a href='/x'>b</a></li>", true},
		{"", "", true},
		{"", "a", true},
		{"", "<script>var a;</script>", true},
		{"", "<p></p><script>", false},
		{"", "<a title=\"", false},
		{"<a title=\"", "x", false},
		{"<script>", "x", false},
		{"<textarea>", "x", false},
		{"", "<textarea>", false},
		{"", "a <", false},
		{"", "a < ", false},
		{"", "<!--", false},
		// The second run comes after the svg element of the first.
		{"", "<title>a</title><svg></svg>", false},
		{"", "<p>a</p><svg></svg>", true},
	} {
		var p HTMLPlacement
		p.Text(tc.before)
		if got := p.Repeats(func(body *HTMLPlacement) { body.Text(tc.body) }); got != tc.want {
			t.Errorf("%q then %q: got %v", tc.before, tc.body, got)
		}
		if _, ok := p.Context(); !ok {
			t.Errorf("%q: the check changed the walk", tc.before)
		}
	}
}

// The classifier of one prefix and the walk agree on ordinary markup.
func TestHTMLPlacementMatchesPrefixContext(t *testing.T) {
	for _, prefix := range []string{
		"", "<p>", "<p class=\"a\">text", "<script>", "<script>var a=1;</script><p>", "<style>p{", "<a href=\"", "<a href='",
		"<a class=\"x\" href=\"/u/", "<img src=", "<div onclick=\"", "<div style=\"", "<input value=", "<input value=\"", "<input ",
		"<form action=\"", "<button formaction=\"", "<p title='", "<ul><li>", "<table><tr><td class=\"c\">",
	} {
		var p HTMLPlacement
		p.Text(prefix)
		if got, ok := p.Context(); !ok || got != HTMLOutputContext(prefix) {
			t.Errorf("%q: walk %q, prefix %q", prefix, got, HTMLOutputContext(prefix))
		}
	}
}
