package langjs

import "testing"

// A middleware that no route reaches and that answers with a Response of the type text/html
// has the record that a route has. A type that the scanner does not know gives none.
func TestHTMLResponseOfAFunction(t *testing.T) {
	const manifest = `{"dependencies":{"next":"15.0.0"}}`
	for code, want := range map[string]int{
		`export function middleware (request) { return new Response('<b>' + request.nextUrl.searchParams.get('x'), { headers: { 'content-type': 'text/html' } }) }`:                                                 1,
		`import { NextResponse } from 'next/server'; export function middleware (request) { return new NextResponse('<b>' + request.nextUrl.searchParams.get('x'), { headers: { 'content-type': 'text/html' } }) }`: 1,
		`export function middleware (request) { return new Response('<b>' + request.nextUrl.searchParams.get('x')) }`:                                                                                               0,
		`export function middleware (request) { return new Response('<b>' + request.nextUrl.searchParams.get('x'), { headers: { 'content-type': 'application/json' } }) }`:                                          0,
		`export function middleware (request, options) { return new Response('<b>' + request.nextUrl.searchParams.get('x'), options) }`:                                                                             0,
		`export function middleware (request) { return new Response('<b>no</b>', { headers: { 'content-type': 'text/html' } }) }`:                                                                                   0,
	} {
		r := scanAll(t, map[string]string{"package.json": manifest, "middleware.ts": code})
		n := 0
		for _, u := range r.Uses {
			if u.Kind == "xss_candidate" {
				n++
			}
		}
		if n != want {
			t.Errorf("%s: %d records, want %d", code, n, want)
		}
	}
}
