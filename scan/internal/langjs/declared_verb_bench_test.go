package langjs

import "testing"

// Use the same parsed call for the syntax check and the inventory caller.
func BenchmarkExpressVerb(b *testing.B) {
	for _, tc := range []struct{ name, text, method string }{
		{"direct", "app.get('/p', h)", "GET"},
		{"alias", "app.del('/p', h)", "DELETE"},
		{"chain", "app.route('/p').get(h).post(h)", "POST"},
		{"receiver", "app.use(gate).get('/p', h)", "GET"},
		{"miss", "app.GET('/p', h)", ""},
		{"computed", "app[verb]('/p', h)", ""},
	} {
		b.Run(tc.name, func(b *testing.B) {
			f, call := expressVerbCall(b, tc.text, tc.text)
			m := f.module
			b.Run("syntax", func(b *testing.B) {
				if _, ok := readRegistration(m.src, call); ok != (tc.method != "") {
					b.Fatalf("registration = %t", ok)
				}
				b.ReportAllocs()
				for b.Loop() {
					readRegistration(m.src, call)
				}
			})
			b.Run("inventory", func(b *testing.B) {
				routes, _ := routesFromCall(m.file, m.src, call, nil, true)
				if tc.method == "" && len(routes) != 0 || tc.method != "" && (len(routes) != 1 || routes[0].Method != tc.method) {
					b.Fatalf("routes %+v", routes)
				}
				b.ReportAllocs()
				for b.Loop() {
					routesFromCall(m.file, m.src, call, nil, true)
				}
			})
		})
	}
}
