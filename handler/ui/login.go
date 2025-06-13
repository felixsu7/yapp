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
	form := UIForm{
		Fields: []FormField{
			{
				Type:        TextField,
				Placeholder: nil,
				Name:        "username",
				Label:       Text("Username"),
				Value:       "",
				Errors:      []error{},
			},
			{
				Type:        PasswordField,
				Placeholder: nil,
				Name:        "password",
				Label:       Text("Password"),
				Value:       "",
				Errors:      []error{},
			},
			{
				Type:        PlaceholderOnly,
				Placeholder: Hr(),
			},
			{
				Type:    SubmitButton,
				Value:   "Login",
				Classes: "is-medium is-white",
			},
		},
		Path:   "/login",
		Header: nil,
	}

	return form.Node()
	// return Form(Method("POST"), Action(handler.RouteLogin),
	// 	formField("text", "username", Text("Username")),
	// 	formField("password", "password", Text("Password")),
	// 	Hr(),
	// 	formSubmit("Login", "is-medium is-white"),
	// )
}

func forgotPasswordLink() Node {
	return A(
		Class("button mt-5 is-warning is-small is-fullwidth"),
		Text("Forgot Password?"),
		// 	Href("/forgotpassword"),
		Disabled(),
	)
}
