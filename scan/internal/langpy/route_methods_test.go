package langpy

import "testing"

func TestPythonMethodsFromCall(t *testing.T) {
	const body = `
    def show():
        value = request.args['name']
        if encoded == 'yes':
            return '<p>' + escape(value) + '</p>'
        return '<p>' + value + '</p>'
`
	for _, tc := range []struct{ name, header, methods, argument, second string }{
		{"one method", aroundFlask, "[verb]", "'POST'", "'PUT'"},
		{"an endpoint named after a verb", aroundFlask, "[verb], endpoint='get'", "'POST'", "'PUT'"},
		{"a list", aroundFlask, "verb", "['POST']", "['PUT']"},
		{"a name in the file", aroundFlask + "METHOD = 'POST'\n", "[METHOD]", "'POST'", "'PUT'"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := tc.header + "def publish(verb, encoded):\n    @app.route('/card', methods=" + tc.methods + ")" + body
			other := "publish(" + tc.second + ", encoded='no')\n"
			checkEntries(t, source+other, "ALL /card xss=encoded xss=raw")
			checkEntries(t, source+"publish("+tc.argument+", 'yes')\n"+other, "ALL /card xss=encoded xss=raw", "POST /card xss=encoded")
		})
	}
	for _, method := range []string{"", ", methods=['GET']"} {
		checkEntries(t, aroundFlask+"def publish(encoded):\n    @app.route('/card'"+method+")"+body+"publish('yes')\n", "GET /card xss=encoded", "GET /card xss=encoded xss=raw")
	}
}
