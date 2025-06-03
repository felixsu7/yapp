package component

import (
	"os"

	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

func baseLayout(body Node) Node {
	_, eruda := os.LookupEnv("ERUDA")

	return Doctype(HTML(Lang("en"),
		Head(
			Meta(Charset("UTF-8")),
			Meta(Name("viewport"), Content("width=device-width, initial-scale=1")),
			Meta(Name("color-scheme"), Content("light dark")),

			If(eruda, erudaConsole()),

			stylesheet("bulma.min.css"),
			stylesheet("yapp.css"),

			script("htmx.min.js", false),
			script("alpine.min.js", true),
			script("yapp.js", false),
		),
		Body(Class("has-navbar-fixed-top"),
			body,
		),
	))
}

func stylesheet(src string) Node {
	return Link(Rel("stylesheet"), Href("/public/"+src))
}

func script(src string, deferred bool) Node {
	return Script(Src("/public/"+src), If(deferred, Defer()))
}
