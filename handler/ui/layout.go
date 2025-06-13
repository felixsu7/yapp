package ui

import (
	"os"

	"yapp/handler"

	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

func baseLayout(titleText string, body Node) Node {
	_, eruda := os.LookupEnv("ERUDA")

	return Doctype(HTML(Lang("en"),
		Head(
			Meta(Charset("UTF-8")),
			Meta(Name("viewport"), Content("width=device-width, initial-scale=1")),
			Meta(Name("color-scheme"), Content("light dark")),

			Link(Rel("apple-touch-icon"), Attr("sizes", "180x180"), Href("/public/apple-touch-icon.png")),
			Link(Rel("icon"), Type("image/png"), Attr("sizes", "32x32"), Href("/public/favicon-32x32.png")),
			Link(Rel("icon"), Type("image/png"), Attr("sizes", "16x16"), Href("/public/favicon-16x16.png")),
			Link(Rel("manifest"), Href("/public/site.webmanifest.json")),

			If(eruda, erudaConsole()),

			stylesheet("bulma.min.css"),
			stylesheet("yapp.css"),

			script("htmx.min.js", false),
			script("alpine.min.js", true),
			script("yapp.js", false),
		),
		Body(Class("has-navbar-fixed-top"),
			title(titleText),
			body,
		),
	))
}

func stylesheet(src string) Node {
	return Link(Rel("stylesheet"), Href(handler.RoutePublicDir+src))
}

func script(src string, deferred bool) Node {
	return Script(Src(handler.RoutePublicDir+src), If(deferred, Defer()))
}
