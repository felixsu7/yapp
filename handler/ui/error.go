package ui

import (
	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

func ErrorPage(header, description string) Node {
	return baseLayout(Group{
		title("Yapp: Error!"),
		Section(Class("hero is-fullheight-with-navbar"),
			heroBody(Div(Class("box"),
				H1(Class("title is-1"), Text(header)),
				Hr(),
				H3(Class("subtitle is-3"), Text(description)),
			)),
			footer(),
		),
	})
}
