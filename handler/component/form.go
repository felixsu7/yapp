package component

import (
	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

func formField(inputType, name string, label Node) Node {
	return Group{
		Label(Class("label"), For(name), label),
		Div(Class("field"),
			Div(Class("control is-expanded"),
				Input(Class("input"),
					Type(inputType),
					Name(name),
				),
			),
		),
	}
}

func formSubmit(value, classes string) Node {
	return Div(Class("field"),
		Div(Class("control is-expanded"),
			Input(Class("input "+classes),
				Type("submit"),
				Value(value),
			),
		),
	)
}

// func csrfToken(csrf string) Node {
// 	return Input(Type("hidden"), Name("CSRF_TOKEN"), Value(csrf))
// }
