package ui

import (
	"yapp"

	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

func RegisterPage(err error) Node {
	loginLink := A(
		Class("button is-pulled-right is-light is-outlined is-link is-responsive"),
		Href(yapp.RouteLogin),
		Text("Already have an account?"),
	)
	header := H1(Class("title mb-5"), Text("Register"), loginLink)

	// Bulma's is-fullheight[-with-navbar] does not work well in mobile browsers.
	// See: https://github.com/jgthms/bulma/issues/2659
	return baseLayout("Yapp: Register", Section(Class("hero is-fullheight-with-navbar"),
		navbar(SessionProps{}),
		heroBody(Div(Class("box"),
			header,
			registerForm(err),
		)),
		footer(),
	))
}

func registerForm(err error) Node {
	return UIForm{
		Action: yapp.RouteRegister,
		Errors: err,
		Fields: []UIField{
			usernameField(err),
			emailField(err),
			passwordField(err),
			displayNameField(err),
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
