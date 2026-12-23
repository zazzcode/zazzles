package langpy

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func shownText(u analysis.CandidateUse, kind string) string {
	var out []string
	for _, e := range u.Context {
		if e.Kind == kind {
			out = append(out, e.Span.File+" "+e.Text)
		}
	}
	return strings.Join(out, "\n")
}

// TestPageThatIsNotInTheKnownFolder: the page, the filter that it uses and the setting that
// switches escaping off are in the record.
func TestPageThatIsNotInTheKnownFolder(t *testing.T) {
	root := t.TempDir()
	writeSource(t, root, "site/shop/web.py", "from flask import Blueprint, render_template, request\nbp = Blueprint('web', __name__)\n@bp.get('/')\ndef index():\n    return render_template('index.html', term=request.args.get('term', ''))")
	writeSource(t, root, "site/shop/__init__.py", "from flask import Flask\nfrom .web import bp\ndef create_app():\n    app = Flask(__name__)\n    app.jinja_env.autoescape = False\n    app.register_blueprint(bp)\n    return app")
	writeSource(t, root, "site/shop/filters.py", "from markupsafe import Markup\ndef under(v):\n    return Markup('<u>' + v + '</u>')\ndef unused(v):\n    return Markup(v)")
	writeSource(t, root, "site/shop/templates/index.html", "<p>{{ term|under }}</p>")
	r, err := Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	uses := xssUses(r)
	if len(uses) != 1 || uses[0].Sink.Kind != analysis.TemplateRender {
		t.Fatalf("%+v", uses)
	}
	for kind, want := range map[string]string{analysis.TemplateSource: "term|under", analysis.TemplateSetting: "autoescape = False", "helper_definition": "def under(v)"} {
		if got := shownText(uses[0], kind); !strings.Contains(got, want) || strings.Contains(got, "unused") {
			t.Errorf("%s: %q", kind, got)
		}
	}
}

// TestPageWithAFolderInItsName: the whole name counts, a setting of a test does not, and one of
// two filters of a name is not shown.
func TestPageWithAFolderInItsName(t *testing.T) {
	root := t.TempDir()
	writeSource(t, root, "app.py", "from flask import Flask, request\nfrom pathlib import Path\nfrom jinja2 import Environment, FileSystemLoader\napp=Flask(__name__)\nenv=Environment(autoescape=True,loader=FileSystemLoader(Path(__file__).parent / 'templates'))\n@app.get('/')\ndef i():\n    return env.get_template('admin/index.html').render(q=request.args.get('q'))")
	writeSource(t, root, "other/shop/index.html", "<p>{{ q|safe }}</p>")
	r, err := Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	if uses := xssUses(r); len(uses) != 1 || shownText(uses[0], analysis.TemplateSource) != "" {
		t.Errorf("the page of another folder is shown: %+v", uses)
	}
	root = t.TempDir()
	writeSource(t, root, "shop/web.py", "from flask import Blueprint, render_template, request\nbp = Blueprint('web', __name__)\n@bp.get('/')\ndef index():\n    return render_template('index.html', term=request.args.get('term', ''))")
	writeSource(t, root, "tests/test_web.py", "app.jinja_env.autoescape = False")
	writeSource(t, root, "shop/filters.py", "from markupsafe import Markup\ndef under(v):\n    return Markup('<u>' + v + '</u>')")
	writeSource(t, root, "shop/more.py", "from markupsafe import Markup, escape\ndef under(v):\n    return Markup('<u>' + escape(v) + '</u>')")
	writeSource(t, root, "shop/templates/index.html", "<p>{{ term|under }}</p>")
	r, err = Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	uses := xssUses(r)
	if len(uses) != 1 || !strings.Contains(shownText(uses[0], analysis.TemplateSource), "under") {
		t.Fatalf("%+v", uses)
	}
	for _, kind := range []string{analysis.TemplateSetting, "helper_definition"} {
		if got := shownText(uses[0], kind); got != "" {
			t.Errorf("%s: %q", kind, got)
		}
	}
	writeSource(t, root, "shop/more.py", strings.Repeat("env.autoescape = False\n", maxPageSettings+1))
	writeSource(t, root, "tests/test_filters.py", "from markupsafe import Markup\ndef under(v):\n    return Markup(v)")
	r, err = Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	u := xssUses(r)[0]
	if got := shownText(u, "helper_definition"); !strings.Contains(got, "<u>") || strings.Contains(got, "test_filters") {
		t.Errorf("the filter of the application: %q", got)
	}
	if !slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool { return g.Kind == analysis.PageSetupCut }) {
		t.Error("the record does not say that settings were cut")
	}
}
