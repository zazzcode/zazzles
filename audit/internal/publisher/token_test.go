package publisher

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// A refused token is told apart from the other cases of no access, and GitHub is not asked again
// with it.
func TestTokenRefused(t *testing.T) {
	s := &stub{reply: func(req *http.Request) *http.Response {
		if req.URL.Host == "registry.npmjs.org" {
			return reply(200, `{"name":"`+strings.Split(req.URL.Path, "/")[1]+`","repository":{"url":"git+https://github.com/o/`+strings.Split(req.URL.Path, "/")[1]+`.git"}}`)
		}
		return reply(401, `{"message":"Bad credentials"}`)
	}}
	o := options(s)
	o.Token = "made_up_token"
	var installed []Installed
	for i := range 3 * workers {
		installed = append(installed, Installed{Ecosystem: "npm", Name: fmt.Sprintf("p%02d", i), Version: "1.0.0", Public: true})
	}
	saved := Fetch(context.Background(), o, installed, nil)
	for _, p := range saved.Packages {
		if p.State != NoAccess || p.Cause != TokenRefused {
			t.Fatalf("%+v", p)
		}
	}
	asked := 0
	for _, req := range s.requests {
		if req.URL.Host == "api.github.com" {
			asked++
		}
	}
	// The requests under way when the first answer arrives still go out.
	if asked == 0 || asked > workers {
		t.Errorf("%d requests to GitHub", asked)
	}
	if data, err := saved.Encode(); err != nil || strings.Contains(string(data), o.Token) {
		t.Errorf("the saved file holds the token: %v", err)
	}
	roundTrip(t, saved)
}

// With a token, HTTP 403 or 451 for one repository is not a refused token, and the others are asked.
func TestTokenNoAccess(t *testing.T) {
	for _, status := range []int{http.StatusForbidden, http.StatusUnavailableForLegalReasons} {
		s := &stub{reply: func(req *http.Request) *http.Response {
			if req.URL.Host == "registry.npmjs.org" {
				name := strings.Split(req.URL.Path, "/")[1]
				return reply(200, `{"name":"`+name+`","repository":{"url":"git+https://github.com/o/`+name+`.git"}}`)
			}
			return reply(status, "")
		}}
		o := options(s)
		o.Token = "made_up_token"
		var installed []Installed
		for i := range 3 * workers {
			installed = append(installed, Installed{Ecosystem: "npm", Name: fmt.Sprintf("p%02d", i), Version: "1.0.0", Public: true})
		}
		for _, p := range Fetch(context.Background(), o, installed, nil).Packages {
			if p.State != NoAccess || p.Cause != fmt.Sprintf("HTTP %d", status) {
				t.Fatalf("%d: %+v", status, p)
			}
		}
	}
}
