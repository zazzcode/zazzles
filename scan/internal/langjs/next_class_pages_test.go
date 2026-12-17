package langjs

import (
	"fmt"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestNextClassPages reads getInitialProps of class pages and their render method. Each page
// prints a request value as raw HTML.
func TestNextClassPages(t *testing.T) {
	const head = "import React from 'react'; import { withRouter } from 'next/router'; import { observer, wrap } from 'invented'; import Base from '../components/Base'; "
	const load = "static async getInitialProps({ query }) { return { html: query.html } } "
	const show = "render() { return <div dangerouslySetInnerHTML={{ __html: this.props.html }} /> } "
	const assigned = "Page.getInitialProps = async ({ query }) => ({ html: query.html }); "
	const class = "class Page extends React.Component { "
	for _, tt := range []struct {
		name, page string
		records    int
		gap        string
	}{
		{"class", "export default " + class + load + show + "}", 1, ""},
		{"named class", class + load + show + "} export default Page;", 1, ""},
		{"context by name", "export default " + class + "static async getInitialProps(ctx) { return { html: ctx.query.html } } " + show + "}", 1, ""},
		{"field with a function", "export default class Page extends React.PureComponent { static getInitialProps = async ({ query }) => ({ html: query.html }); " + show + "}", 1, ""},
		{"field with a name", "const load = async ({ query }) => ({ html: query.html }); export default " + class + "static getInitialProps = load; " + show + "}", 1, ""},
		{"field with an unread call", "export default " + class + "static getInitialProps = wrap(async ({ query }) => ({ html: query.html })); " + show + "}", 0, "unresolved_wrapper"},
		{"assigned to the class", class + show + "} " + assigned + "export default Page;", 1, ""},
		{"props taken apart", "export default " + class + load + "render() { const { html } = this.props; return <div dangerouslySetInnerHTML={{ __html: html }} /> } }", 1, ""},
		{"method of the class", "export default " + class + load + "body(text) { return <div dangerouslySetInnerHTML={{ __html: text }} /> } render() { return this.body(this.props.html) } }", 1, ""},
		{"handler for the browser", "export default " + class + load + "save() {} render() { return <div onClick={this.save} dangerouslySetInnerHTML={{ __html: this.props.html }} /> } }", 1, "unknown_value"},
		{"inside a wrapper", class + load + show + "} export default withRouter(Page);", 1, "unresolved_wrapper"},
		{"assigned, inside a wrapper", class + show + "} " + assigned + "export default withRouter(Page);", 1, "unresolved_wrapper"},
		{"name replaced by its wrapper", "let Page = " + class + load + show + "}; Page = withRouter(Page); export default Page;", 1, "unresolved_wrapper"},
		{"decorator", "@observer export default " + class + load + show + "}", 1, "unresolved_wrapper"},
		{"function inside a wrapper", "function Page({ html }) { return <div dangerouslySetInnerHTML={{ __html: html }} /> } " + assigned + "export default withRouter(Page);", 1, "unresolved_wrapper"},
		{"unread class above", "import Frame from 'invented'; export default class Page extends Frame { " + load + show + "}", 1, "unresolved_wrapper"},
		{"two components in a wrapper", "class Layout extends React.Component {} " + class + load + show + "} " + "Page.getInitialProps = async ({ query }) => ({}); export default wrap(Layout, Page);", 0, "unresolved_handler"},
		{"base class of the project", "export default class Page extends Base { " + show + "}", 0, "unresolved_handler"},
		{"state", "export default " + class + load + "state = { html: this.props.html }; render() { return <div dangerouslySetInnerHTML={{ __html: this.state.html }} /> } }", 0, "unknown_value"},
		{"another name for this", "export default " + class + load + "render() { const { props } = this; return <div dangerouslySetInnerHTML={{ __html: props.html }} /> } }", 0, "unknown_value"},
		{"method that is not entered", "export default " + class + load + "body({ html }) { return <div dangerouslySetInnerHTML={{ __html: html }} /> } render() { return this.body({ html: this.props.html }) } }", 0, "unknown_value"},
		{"base data", "export default class Page extends Base { static async getInitialProps(ctx) { const more = await super.getInitialProps(ctx); return { html: ctx.query.html } } " + show + "}", 1, "unknown_value"},
		{"method as a value", "export default " + class + load + "row(x) { return <p dangerouslySetInnerHTML={{ __html: x }} /> } render() { return this.props.html.map(this.row) } }", 0, "unknown_value"},
		{"method that the browser runs", "export default " + class + load + "componentDidMount() { el.innerHTML = this.props.html } render() { return null } }", 0, "unknown_value"},
		{"bound method", "export default " + class + load + "constructor(props) { super(props); this.body = this.body.bind(this) } body(text) { return <div dangerouslySetInnerHTML={{ __html: text }} /> } render() { return this.body(this.props.html) } }", 1, "unknown_value"},
		{"constructor that only calls super", "export default " + class + "constructor(props) { super(props) } " + load + show + "}", 1, ""},
		{"function of another component", "function Header() { return null } " + class + show + "} " + assigned + "Header.getInitialProps = async () => ({ user: 'x' }); export default Page;", 1, ""},
		{"assignment beside a base class", "export default class Page extends Base { " + show + "} Page.getInitialProps = async ({ query }) => ({ html: query.html });", 1, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := analyzeNext(t, nextRepo(t, map[string]string{
				"pages/show.jsx":      head + tt.page,
				"components/Base.jsx": "import React from 'react'; export default class Base extends React.Component { static async getInitialProps({ query }) { return { html: query.html } } }",
			}))
			e := entryNamed(r, "GET /show")
			if e == nil {
				t.Fatal("no entry")
			}
			if tt.gap == "" && len(e.Gaps) > 0 || tt.gap == "unresolved_wrapper" && !gapKind(e.Gaps, "unresolved_handler") && !gapKind(e.Gaps, tt.gap) || tt.gap != "" && tt.gap != "unresolved_wrapper" && !gapKind(e.Gaps, tt.gap) {
				t.Errorf("want the gap %q: %v", tt.gap, e.Gaps)
			}
			records := 0
			for _, u := range usesOf(r, "xss_candidate", "pages/show.jsx") {
				if u.EntryID != e.ID {
					continue
				}
				if len(u.Dependencies) > 0 {
					records++
				}
				if limits := analysis.UnreadAround(u); (tt.gap == "unresolved_wrapper") != (len(limits) > 0) {
					t.Errorf("limits of the record: %v", limits)
				}
			}
			if records != tt.records {
				t.Errorf("%d records, want %d", records, tt.records)
			}
		})
	}
}

// TestNextWrapperLimitsOnlyTheRender: a wrapper around the component does not run before
// getServerSideProps, so a record there has no limit. A wrapper that is read leaves none.
func TestNextWrapperLimitsOnlyTheRender(t *testing.T) {
	const data = "import React from 'react'; export async function getServerSideProps({ query }) { console.log('n', query.password.length); return { props: { html: query.html } } } function Page({ html }) { return <div dangerouslySetInnerHTML={{ __html: html }} /> } "
	for export, limited := range map[string]bool{
		"export default React.memo(Page);":                                true,
		"const id = (C) => (props) => C(props); export default id(Page);": false,
	} {
		r := analyzeNext(t, nextRepo(t, map[string]string{"pages/show.jsx": data + export}))
		for kind, want := range map[string]bool{"log_sink_candidate": false, "xss_candidate": limited} {
			uses := usesOf(r, kind, "pages/show.jsx")
			if len(uses) == 0 {
				t.Errorf("%s: no %s", export, kind)
			}
			for _, u := range uses {
				if (len(analysis.UnreadAround(u)) > 0) != want {
					t.Errorf("%s: %s has the limits %v", export, kind, analysis.UnreadAround(u))
				}
			}
		}
	}
}

// TestNextPageFromAnotherFile: the page file only exports a component of another file.
func TestNextPageFromAnotherFile(t *testing.T) {
	long := strings.Repeat("// a comment that makes the file longer than the page\n", 20)
	r := analyzeNext(t, nextRepo(t, map[string]string{
		"pages/show.jsx":  "export { default } from '../views/Show'",
		"pages/class.jsx": "import Page from '../views/Class'; export default Page",
		"views/Show.jsx":  long + "function Show({ html }) { return <div dangerouslySetInnerHTML={{ __html: html }} /> } Show.getInitialProps = async ({ query }) => ({ html: query.html }); export default Show;",
		"views/Class.jsx": long + "import React from 'react'; export default class Show extends React.Component { static async getInitialProps({ query }) { return { html: query.html } } render() { return <div dangerouslySetInnerHTML={{ __html: this.props.html }} /> } }",
	}))
	for name, file := range map[string]string{"GET /show": "views/Show.jsx", "GET /class": "views/Class.jsx"} {
		if entryNamed(r, name) == nil {
			t.Errorf("no entry %s", name)
		}
		if uses := usesOf(r, "xss_candidate", file); len(uses) == 0 || len(uses[0].Dependencies) == 0 {
			t.Errorf("%s: %d records", file, len(uses))
		}
	}
}

// TestNextClassPagesMethodOfTheClass: the class of the page decides what a method is, also
// when its value is not read, and a wrapper never takes the place of the page.
func TestNextClassPagesMethodOfTheClass(t *testing.T) {
	r := analyzeNext(t, nextRepo(t, map[string]string{
		"pages/show.jsx": `import React from 'react'; import DOMPurify from 'isomorphic-dompurify'; import { clean } from 'invented';
class Base extends React.Component { clean(x) { return DOMPurify.sanitize(x) } }
export default class Page extends Base { clean = clean; static async getInitialProps({ query }) { return { html: query.html } } render() { return <div dangerouslySetInnerHTML={{ __html: this.clean(this.props.html) }} /> } }`,
	}))
	for _, u := range usesOf(r, "xss_candidate", "pages/show.jsx") {
		if u.XSS != nil && u.XSS.Protection == "sanitized" {
			t.Errorf("the method of the base class is taken: %+v", u.XSS)
		}
	}
	if e := entryNamed(r, "GET /show"); e == nil || !gapKind(e.Gaps, "unknown_value") {
		t.Error("no entry, or no gap for the method that is not read")
	}
}

// TestNextClassPagesMethodBudget: methods that call each other many times stay bounded.
func TestNextClassPagesMethodBudget(t *testing.T) {
	calls := func(name string) string { return strings.Repeat("this."+name+"(x);", 40) }
	r := analyzeNext(t, nextRepo(t, map[string]string{"pages/show.jsx": fmt.Sprintf(`import React from 'react';
export default class Page extends React.Component { static async getInitialProps({ query }) { return { html: query.html } }
c(x) { return <div dangerouslySetInnerHTML={{ __html: x }} /> } b(x) { %s } a(x) { %s } render() { const x = this.props.html; %s return null } }`, calls("c"), calls("b"), calls("a"))}))
	if n := len(usesOf(r, "xss_candidate", "pages/show.jsx")); n == 0 || n > 24 {
		t.Errorf("%d records", n)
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
		if (e != nil) != want.gap || e != nil && (!gapKind(e.Gaps, "unresolved_handler")) {
			t.Errorf("%s: entry %+v", name, e)
		}
	}
}
