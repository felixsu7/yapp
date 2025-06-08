// Package ui provides UI components and layouts using Gomponents.
package ui

import (
	"html"
	"strings"

	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

func title(title string) Node {
	return TitleEl(Text(title))
}

func erudaConsole() Node {
	return Group([]Node{
		Script(Src("/public/eruda.min.js")),
		Script(Text("eruda.init();")),
	})
}

func lineBreaker(body string) string {
	escaped := html.EscapeString(body)

	return strings.ReplaceAll(escaped, string('\n'), "<br>")
}

func linkButton(children ...Node) Node {
	return A(append(children, Role("button"))...)
}

func button(classes, href, text string) Node {
	return A(Class("button "+classes), Text(text), Href(href))
}

func logoutButton() Node {
	return A(HxPost("/logout"), Class("button is-danger"), Text("Logout"))
}
