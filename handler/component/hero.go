package component

import (
	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

func heroHead(brand, start, end Node) Node {
	return Div(Class("hero-head"),
		Nav(Class("navbar is-fixed-top has-background-dark"),
			XData("{ open: false }"),

			Div(Class("navbar-brand"), brand),
			Div(Class("navbar-menu"),
				XBind("class", "open ? 'is-active' : ''"),

				Div(Class("navbar-start"), start),
				Div(Class("navbar-end"), end),
			),
		),
	)
}

func heroBody(body Node) Node {
	return Div(Class("hero-body"),
		Div(Class("container"),
			Div(Class("columns is-centered"),
				Div(Class("column is-half"),
					Div(body),
				),
			),
		),
	)
}

func heroFoot(foot Node) Node {
	return Div(Class("hero-foot"),
		Footer(Class("footer"), foot),
	)
}
