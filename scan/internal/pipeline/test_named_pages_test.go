package pipeline

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// A page of the application can have a name that ends like a test, and so can a file that sets
// up its pages. The page keeps its record, and the setting or the filter stays in the evidence.
// Files with the common names of tests are left out, as the last two cases show.
func TestPagesNamedLikeTests(t *testing.T) {
	phpCall := func(page string) map[string]string {
		return map[string]string{
			"show.php":             "<?php\nfunction page($name, $data) { extract($data); include __DIR__ . \"/web/$name.php\"; }\n",
			"start.php":            "<?php\nrequire 'show.php';\npage('" + page + "', ['q' => $_GET['q']]);\n",
			"web/" + page + ".php": "<?php echo $q ?><p>\n",
		}
	}
	phpSetting := func(file string) map[string]string {
		return map[string]string{
			"show.php":             "<?php\n$twig = new \\Twig\\Environment($loader);\necho $twig->render('hall.html.twig', ['q' => $_GET['q']]);\n",
			file:                   "<?php\nclass Setup { function make($l) { return new \\Twig\\Environment($l, ['autoescape' => false]); } }\n",
			"views/hall.html.twig": "<p>{{ q }}</p>\n",
		}
	}
	pySetting := func(file string) map[string]string {
		return map[string]string{
			"web.py":              "from flask import Flask, render_template, request\napp = Flask(__name__)\n@app.get('/')\ndef index():\n    return render_template('hall.html', q=request.args.get('q', ''))\n",
			file:                  "from web import app\napp.jinja_env.autoescape = False\n",
			"templates/hall.html": "<p>{{ q }}</p>\n",
		}
	}
	pyFilter := pySetting("tests.py")
	pyFilter["tests.py"] = "from markupsafe import Markup\nfrom web import app\n@app.template_filter('bold')\ndef bold(v):\n    return Markup('<b>' + v + '</b>')\n"
	pyFilter["templates/hall.html"] = "<p>{{ q|bold }}</p>\n"
	for name, tt := range map[string]struct {
		files map[string]string
		// record is the file of the record, setup a file whose code the record shows.
		record, setup string
	}{
		"page *Test.php":           {phpCall("SpeedTest"), "start.php", "show.php"},
		"page *Cest.php":           {phpCall("SpeedCest"), "start.php", "show.php"},
		"page of another name":     {phpCall("SpeedCheck"), "start.php", "show.php"},
		"setting in *Test.php":     {phpSetting("src/HallTest.php"), "show.php", "src/HallTest.php"},
		"setting in *Cest.php":     {phpSetting("src/HallCest.php"), "show.php", "src/HallCest.php"},
		"setting in tests.py":      {pySetting("tests.py"), "templates/hall.html", "tests.py"},
		"filter in tests.py":       {pyFilter, "templates/hall.html", "tests.py"},
		"page of a common name":    {phpCall("speed_test"), "", ""},
		"setting of a common name": {pySetting("test_hall.py"), "templates/hall.html", ""},
	} {
		t.Run(name, func(t *testing.T) {
			r, err := Analyze(writeFixture(t, tt.files), "")
			if err != nil {
				t.Fatal(err)
			}
			var records, setups []string
			for _, u := range r.Uses {
				if u.Kind != "xss_candidate" {
					continue
				}
				records = append(records, u.Sink.Span.File)
				for _, e := range u.Context {
					if e.Kind == analysis.TemplateSetting && strings.Contains(e.Text, "autoescape") || e.Kind == "helper_definition" {
						setups = append(setups, e.Span.File)
					}
				}
			}
			if got, want := strings.Join(records, " "), tt.record; got != want {
				t.Errorf("records at %q, want %q", got, want)
			}
			if got, want := strings.Join(setups, " "), tt.setup; got != want {
				t.Errorf("setup shown from %q, want %q", got, want)
			}
		})
	}
}
