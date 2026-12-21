// Package reportview embeds the common offline report header, layout and view selector.
package reportview

import (
	_ "embed"
	"html/template"
)

//go:embed base.css
var base string

//go:embed views.js
var Script string

// Styles returns the embedded stylesheet without any project data.
func Styles() template.CSS { return template.CSS(base) }

// Header holds shared templates for full and script-free evidence pages.
const Header = `{{define "icon"}}<link rel="icon" href="data:image/svg+xml,%3Csvg xmlns='http%3A%2F%2Fwww.w3.org%2F2000%2Fsvg' viewBox='0 0 26 26'%3E%3Crect width='26' height='26' rx='6' fill='%23165f52'/%3E%3Cpath d='M6 7H19L7 19H20' fill='none' stroke='white' stroke-width='3'/%3E%3C/svg%3E">{{end}}
{{define "brand"}}<div class="logo"><b aria-hidden="true">Z</b>Zazzles</div>{{end}}
{{define "selector"}}<div class="view" role="group" aria-label="View" hidden>View <button data-view="cards">Report cards</button><button data-view="rows">Expandable rows</button><button data-view="split">Split view</button></div>{{end}}`
