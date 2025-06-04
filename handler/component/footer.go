package component

import (
	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

func footer() Node {
	return heroFoot(creditsFooter())
}

func creditsFooter() Node {
	return Div(Class("content has-text-centered"),
		P(
			Strong(Text("Yapp")),
			Text(" by "),
			A(Href("https://github.com/felixsu7"), Text("felixsu7")),
			Text("."),
		),
	)
}
