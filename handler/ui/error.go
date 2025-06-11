package ui

import (
	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

func ErrorPage(header, description string) Node {
	return baseLayout("Yapp: Error!", Section(Class("hero"),
		Div(Class("hero-body"),
			H1(Class("title is-1"), Text(header)),
			Hr(),
			H3(Class("subtitle is-3"), Text(description)),
		),
		footer(),
	))
}
