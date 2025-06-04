package component

import (
	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

func LoginPage() Node {
	return baseLayout(Group{title("Yapp: Login"), loginPageBody()})
}

func loginPageBody() Node {
	registerLink := A(
		Class("button is-pulled-right is-light is-outlined is-link is-responsive"),
		Href("/register"),
		Text("Don't have an account?"),
	)
	header := H1(Class("title mb-5"), Text("Login"), registerLink)

	// Bulma's is-fullheight[-with-navbar] does not work well in mobile browsers.
	// See: https://github.com/jgthms/bulma/issues/2659
	return Section(Class("hero is-fullheight-with-navbar"),
		navbar(NavbarProps{}),
		heroBody(Div(Class("box"),
			header,
			loginForm(),
			forgotPasswordLink(),
		)),
		footer(),
	)
}

func loginForm() Node {
	return Form(Method("POST"), Action("/login"),
		formField("text", "username", Text("Username")),
		formField("password", "password", Text("Password")),
		Hr(),
		formSubmit("Login", "is-medium is-white"),
	)
}

func forgotPasswordLink() Node {
	return A(
		Class("button mt-5 is-warning is-small is-fullwidth"),
		Text("Forgot Password?"),
		// 	Href("/forgotpassword"),
		Disabled(),
	)
}
