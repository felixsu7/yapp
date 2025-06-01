package component

import (
	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

func navbar() Node {
	return heroHead(Group{yappBrand(), navbarBurger()}, navbarMenu(), navbarEnd())
}

func yappBrand() Node {
	return A(Class("navbar-item"),
		Strong(
			Class("is-size-4 is-family-code has-text-info"),
			Text("Yapp"),
		),
	)
}

func navbarBurger() Node {
	return A(Class("navbar-burger"),
		XBind("class", "open ? 'navbar-burger is-active' : 'navbar-burger'"),
		XOn("click", "open = !open"),

		Span(Aria("hidden", "true")),
		Span(Aria("hidden", "true")),
		Span(Aria("hidden", "true")),
		Span(Aria("hidden", "true")),
	)
}

func navbarMenu() Node {
	return Group{
		navbarItem(A(Text("A"))),
		navbarItem(A(Text("B"))),
		navbarItem(A(Text("C"))),
	}
}

func navbarEnd() Node {
	return navbarItem(
		Div(Class("buttons"),
			A(Class("button is-primary"), Text("Primary")),
			A(Class("button is-light"), Text("Light")),
		),
	)
}

func navbarItem(n ...Node) Node {
	return Div(append(n, Class("navbar-item"))...)
}
