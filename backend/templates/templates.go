package templates

import (
	"embed"
	"html/template"
)

//go:embed *.html
var FS embed.FS

var All *template.Template

func init() {
	All = template.Must(template.ParseFS(FS,
		"layout.html",
		"dashboard.html",
		"photos.html",
		"panels.html",
		"weather.html",
		"rail.html",
		"calendar.html",
		"kilocode.html",
		"sonos.html",
	))
}
