package model

import (
	"net/url"
	"strings"
	"unicode"
)

// CleanText strips nonprinting runes and bounds the length of a display label.
func CleanText(s string) string {
	var clean strings.Builder
	count := 0
	for _, r := range s {
		if !unicode.IsPrint(r) || unicode.In(r, unicode.Cf, unicode.Cs, unicode.Zl, unicode.Zp) ||
			r == '\u034f' || r == '\u115f' || r == '\u1160' || r == '\u3164' || r == '\uffa0' ||
			r >= '\ufe00' && r <= '\ufe0f' || r >= '\U000e0100' && r <= '\U000e01ef' {
			continue
		}
		clean.WriteRune(r)
		count++
		if count == 200 {
			break
		}
	}
	return clean.String()
}

// AdvisoryURL allows only absolute HTTP and HTTPS links without user info.
func AdvisoryURL(s string) string {
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil {
		return ""
	}
	return s
}
