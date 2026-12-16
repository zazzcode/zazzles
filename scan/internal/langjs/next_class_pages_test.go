package langjs

import (
	"strings"
	"testing"
)

// TestNextClassPages reads static getInitialProps of class pages and their render method.
func TestNextClassPages(t *testing.T) {
	const load = "static async getInitialProps({ query }) { return { html: query.html } }"
	const show = "render() { return <div dangerouslySetInnerHTML={{ __html: this.props.html }} /> }"
	for _, tt := range []struct{ name, page, gap string }{
		{"class", "import React from 'react'; export default class Page extends React.Component { " + load + show + " }", ""},
		{"named class", "import { Component } from 'react'; class Page extends Component { " + load + show + " } export default Page;", ""},
		{"context by name", "import React from 'react'; export default class Page extends React.Component { static async getInitialProps(ctx) { return { html: ctx.query.html } } " + show + " }", ""},
		{"field with a function", "import React from 'react'; export default class Page extends React.PureComponent { static getInitialProps = async ({ query }) => ({ html: query.html }); " + show + " }", ""},
		{"assigned to the class", "import React from 'react'; class Page extends React.Component { " + show + " } Page.getInitialProps = async ({ query }) => ({ html: query.html }); export default Page;", ""},
		{"props taken apart", "import React from 'react'; export default class Page extends React.Component { " + load + " render() { const { html } = this.props; return <div dangerouslySetInnerHTML={{ __html: html }} /> } }", ""},
		{"method of the class", "import React from 'react'; export default class Page extends React.Component { " + load + " body(text) { return <div dangerouslySetInnerHTML={{ __html: text }} /> } render() { return this.body(this.props.html) } }", ""},
		{"inside a wrapper", "import React from 'react'; import { withRouter } from 'next/router'; class Page extends React.Component { " + load + show + " } export default withRouter(Page);", "unresolved_wrapper"},
		{"base class of the project", "import Base from '../components/Base'; export default class Page extends Base { " + show + " }", "unresolved_handler"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := analyzeNext(t, nextRepo(t, map[string]string{
				"pages/show.jsx":      tt.page,
				"components/Base.jsx": "import React from 'react'; export default class Base extends React.Component { static async getInitialProps({ query }) { return { html: query.html } } }",
			}))
			e := entryNamed(r, "GET /show")
			if e == nil {
				t.Fatal("no entry")
			}
			if tt.gap != "" && !gapKind(e.Gaps, tt.gap) {
				t.Errorf("no gap %s: %v", tt.gap, e.Gaps)
			}
			if uses := usesOf(r, "xss_candidate", "pages/show.jsx"); (len(uses) != 1 || len(uses[0].Dependencies) == 0) && tt.name != "base class of the project" {
				t.Errorf("%d records", len(uses))
			}
		})
	}
}

func TestNextClassPagesWithoutRequestData(t *testing.T) {
	for name, want := range map[string]struct {
		page string
		gap  bool
	}{
		"no getInitialProps": {"import React from 'react'; export default class Page extends React.Component { render() { return null } }", false},
		"unread base class":  {"import Base from 'invented'; export default class Page extends Base { render() { return null } }", true},
	} {
		r := analyzeNext(t, nextRepo(t, map[string]string{"pages/show.jsx": want.page}))
		e := entryNamed(r, "GET /show")
		if (e != nil) != want.gap || e != nil && !strings.Contains(e.Gaps[0].Detail, "extends") {
			t.Errorf("%s: entry %+v", name, e)
		}
	}
}
