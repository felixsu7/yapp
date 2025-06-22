package ui

import (
	"yapp"

	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

func LoginPage(errs error) Node {
	registerLink := A(
		Class("button is-pulled-right is-light is-outlined is-link is-responsive"),
		Href(yapp.RouteRegister),
		Text("Don't have an account?"),
	)
	header := H1(Class("title mb-5"), Text("Login"), registerLink)

	// Bulma's is-fullheight[-with-navbar] does not work well in mobile browsers.
	// See: https://github.com/jgthms/bulma/issues/2659
	return baseLayout("Yapp: Login", Section(Class("hero is-fullheight-with-navbar"),
		navbar(SessionProps{}),
		heroBody(Div(Class("box"),
			header,
			loginForm(errs),
			forgotPasswordLink(),
		)),
		footer(),
	))
}

func loginForm(errs error) Node {
	return UIForm{
		Fields: []UIField{
			usernameField(errs),
			passwordField(errs),

			Wrap(Hr()),
			FormSubmit{
				Value:   "Login",
				Classes: "is-medium is-white",
			},
		},
		Action: yapp.RouteLogin,
		Errors: errs,
	}
}

func forgotPasswordLink() Node {
	return A(
		Class("button mt-5 is-warning is-small is-fullwidth"),
		Text("Forgot Password?"),
		Disabled(),
	)
}

func errorSubscript(msg string) Node {
	return P(Class("has-text-danger is-size-7"), Text(msg))
}
