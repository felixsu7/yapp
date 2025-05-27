package component

import (
	"html"
	"os"
	"strings"

	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

func lineBreaker(body string) string {
	escaped := html.EscapeString(body)

	return strings.ReplaceAll(escaped, string('\n'), "<br>")
}

func linkButton(children ...Node) Node {
	return A(append(children, Role("button"))...)
}

func erudaConsole() Node {
	return Group([]Node{
		Script(Src("/public/eruda.min.js")),
		Script(Text("eruda.init();")),
	})
}

func FullPageWrapper(n ...Node) Node {
	_, eruda := os.LookupEnv("ERUDA")

	return Doctype(HTML(
		Head(
			Meta(Charset("UTF-8")),
			Meta(Name("viewport"), Content("width=device-width, initial-scale=1")),
			Meta(Name("color-scheme"), Content("light dark")),

			If(eruda, erudaConsole()),

			Script(Src("/public/htmx.min.js")),
			Script(Src("/public/alpine.min.js"), Defer()),

			Link(Rel("stylesheet"), Href("/public/bulma.min.css")),
			Link(Rel("stylesheet"), Href("/public/styles.css")),

			TitleEl(Text("Yapp")),
		),
		Body(
			append(n, Class("container"))...,
		),
	))
}
