package parse

import "testing"

// TestBetweenMarks: a page with marks that no engine is known for has a place for a value that is handed over.
func TestBetweenMarks(t *testing.T) {
	for page, want := range map[string]bool{
		"<p>[[q]]</p>": true, "<p>[[ q ]]</p>": true, "<p>[[+q]]</p>": true, "<p>[[q|raw]]</p>": true, "<p><<q>></p>": true, "<p>%q%</p>": true, "<p>%% q %%</p>": true,
		"<p>$q$</p>": true, "<p>#q#</p>": true, "<p>@q@</p>": true, "<p>q</p><p>%q%</p>": true,
		"<p>q</p>": false, `<input name="q">`: false, "<a href='/list/q/'>": false, "<p>(q)</p>": false, "<p>[q]</p>": false, "<p>[[other]]</p>": false, "<p>[[quiet]]</p>": false,
		"<p>%q</p>": false, "<p>q%</p>": false, "<p>$q%</p>": false, "<p>a-q-b</p>": false, "q": false, "": false, "<q>": false,
	} {
		if got := BetweenMarks(page, []string{"other name", "q"}); got != want {
			t.Errorf("%s: %v, want %v", page, got, want)
		}
	}
	if BetweenMarks("<p>%% %%</p>", []string{""}) || BetweenMarks("<p>[[q]]</p>", nil) {
		t.Error("no name is no place")
	}
}

// TestElementLines: a page without tags has lines that start with elements of HTML.
func TestElementLines(t *testing.T) {
	for text, want := range map[string]bool{
		"html\n  body\n    p= q\n": true, "h1= title\np!= q\n": true, "%section\n  %h2= title\n": true, "p.lead Text\na(href=url) More\n": true, "div#main\n  span= q": true,
		"p One\np Two\n": false, "title of the list\nq\n": false, "body {\n}\np .x {\n}\n": false, "a:hover,\nbody,\np\n": false, "body: x\ntitle: y\n": false,
		"select id from users\n": false, "paragraph\nbodywork\n": false, "": false,
	} {
		if got := elementLines(text); got != want {
			t.Errorf("%q: %v, want %v", text, got, want)
		}
	}
}
