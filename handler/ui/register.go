package ui

import (
	"yapp/handler"

	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

func RegisterPage() Node {
	loginLink := A(
		Class("button is-pulled-right is-light is-outlined is-link is-responsive"),
		Href(handler.RouteLogin),
		Text("Already have an account?"),
	)
	header := H1(Class("title mb-5"), Text("Register"), loginLink)

	// Bulma's is-fullheight[-with-navbar] does not work well in mobile browsers.
	// See: https://github.com/jgthms/bulma/issues/2659
	return baseLayout("Yapp: Register", Section(Class("hero is-fullheight-with-navbar"),
		navbar(SessionProps{}),
		heroBody(Div(Class("box"),
			header,
			registerForm(),
		)),
		footer(),
	))
}

func registerForm() Node {
	return UIForm{
		Action: handler.RouteRegister,
		Fields: []UIField{
			TextField{
				Name: "username",
			},
			TextField{
				Name:  "email",
				Type:  "email",
				Label: Text("Email Address"),
			},
			TextField{
				Name: "password",
				Type: "password",
			},
			TextField{
				Name:  "display_name",
				Label: Group{Text("Display Name"), Span(Class("has-text-dark"), Text(" (Optional)"))},
			},
			Wrap(Hr()),
			FormSubmit{
				Value:   "Register",
				Classes: "is-medium is-white",
			},
			Wrap(registerFormDisclaimer()),
		},
	}
}

func registerFormDisclaimer() Node {
	return P(Sub(
		Text("By registering, you agree to Yapp's non-existent "),
		A(Text("Terms of Service")),
		Text(" and "),
		A(Text("Privacy Policy")),
		Text("."),
	))
}
