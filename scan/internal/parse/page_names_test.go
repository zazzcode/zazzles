package parse

import "testing"

// TestBetweenMarks: a page with marks that no engine is known for has a place for a value that is handed over.
func TestBetweenMarks(t *testing.T) {
	for page, want := range map[string]bool{
		"<p>[[q]]</p>": true, "<p>[[ q ]]</p>": true, "<p>[[+q]]</p>": true, "<p>[[q|raw]]</p>": true, "<p><<q>></p>": true, "<p>%q%</p>": true, "<p>%%q%%</p>": true,
		"<p>$q$</p>": true, "<p>#q#</p>": true, "<p>@q@</p>": true, "<p>q</p><p>%q%</p>": true,
		"<p>q</p>": false, `<input name="q">`: false, "<a href='/list/q/'>": false, "<p>(q)</p>": false, "<p>[q]</p>": false, "<p>[[other]]</p>": false, "<p>[[quiet]]</p>": false,
		"<p>%q</p>": false, "<p>q%</p>": false, "<p>$q%</p>": false, "<p>a-q-b</p>": false, "q": false, "": false, "<q>": false,
		// ordinary text and tables
		"<p>home | q | about</p>": false, "<pre>|q|n|</pre>": false, "<p>mail @q@host</p>": false, "<p>5%q%</p>": false, "<p>cost $ q $</p>": false,
		"<p>[[ see the q page ]]</p>": false, "<p>% q %</p>": false,
	} {
		if got := BetweenMarks(page, []string{"other name", "q"}); got != want {
			t.Errorf("%s: %v, want %v", page, got, want)
		}
	}
	if BetweenMarks("<p>%% %%</p>", []string{""}) || BetweenMarks("<p>[[q]]</p>", nil) {
		t.Error("no name is no place")
	}
}

// TestElementLines: a page without tags has a line with an element of HTML inside of another one.
func TestElementLines(t *testing.T) {
	for text, want := range map[string]bool{
		"html\n  body\n    p= q\n": true, "%section\n  %h2= title\n": true, "div#main\n  span= q": true, "ul\n\n\tli= q\n": true, "extends layout\nblock main\n  div.row\n    p(class=c)!= q\n": true,
		// words of a list, of settings and of messages, which no page has inside of each other
		"title=a\nbody=b\n": false, "title Welcome\nbutton Send\n": false, "title\tbody\nlabel\tx\n": false, "title: x\n  body: y\n": false, "  title\nbody\n": false, "main\nx\n  p\n": false,
		"nav a {\n  p\n}\n": false, "nav a,\n  p b,\n  td i {\n}\n": false,
		"p One\np Two\n": false, "title of the list\nq\n": false, "body {\n}\np .x {\n}\n": false, "a:hover,\nbody,\np\n": false, "body: x\ntitle: y\n": false,
		"select id from users\n": false, "paragraph\nbodywork\n": false, "": false,
	} {
		if got := elementLines(text); got != want {
			t.Errorf("%q: %v, want %v", text, got, want)
		}
	}
}
