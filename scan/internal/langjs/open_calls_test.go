package langjs

import "testing"

func TestOpenResponseBinding(t *testing.T) {
	for _, lang := range []string{"js", "ts"} {
		for _, tc := range []struct {
			body string
			want bool
		}{
			{"res.status(200).send(v)", true},
			{"const out=res; out.write(v)", true},
			{"const put=res.send; put(v)", true},
			{"const out=flag?res:other; out.end(v)", true},
			{"function reply(){return res} reply().send(v)", true},
			{"const box={r:res};box.r.send(v)", true},
			{"function emit(a,b){b.end(a)} emit(v,res)", true},
			{"res.redirect(302,v)", true},
			{"const channel=socket();channel.send(v)", false},
			{"const log=stream();log.write(v)", false},
			{"const panel=widget();panel.redirect(v)", false},
		} {
			name, src := conditionalHandler(lang, "", "const [v]=[req.query.q];"+tc.body)
			r := conditionalReport(t, name, src)
			found := false
			for _, u := range r.Uses {
				if (u.Kind == "xss_candidate" || u.Kind == "open_redirect_candidate") && u.OpenCall() {
					found = true
				}
			}
			if found != tc.want {
				t.Errorf("%s %s: supplemental response %t, want %t", lang, tc.body, found, tc.want)
			}
		}
	}
}
