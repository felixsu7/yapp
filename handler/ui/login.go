package ui

import (
	"yapp/handler"

	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

func LoginPage() Node {
	registerLink := A(
		Class("button is-pulled-right is-light is-outlined is-link is-responsive"),
		Href(handler.RouteRegister),
		Text("Don't have an account?"),
	)
	header := H1(Class("title mb-5"), Text("Login"), registerLink)

	// Bulma's is-fullheight[-with-navbar] does not work well in mobile browsers.
	// See: https://github.com/jgthms/bulma/issues/2659
	return baseLayout("Yapp: Login", Section(Class("hero is-fullheight-with-navbar"),
		navbar(SessionProps{}),
		heroBody(Div(Class("box"),
			header,
			loginForm(),
			forgotPasswordLink(),
		)),
		footer(),
	))
}

func loginForm() Node {
	return UIForm{
		Fields: []UIField{
			TextField{
				Name: "username",
			},
			TextField{
				Name: "password",
				Type: "password",
			},
			Wrap(Hr()),
			FormSubmit{
				Value:   "Login",
				Classes: "is-medium is-white",
			},
		},
		Action: handler.RouteLogin,
		Errors: []error{},
	}
}

func forgotPasswordLink() Node {
	return A(
		Class("button mt-5 is-warning is-small is-fullwidth"),
		Text("Forgot Password?"),
		Disabled(),
	)
}
