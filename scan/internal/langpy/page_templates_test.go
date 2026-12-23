package langpy

import (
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
