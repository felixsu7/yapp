package component

import (
	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

func RegisterPage() Node {
	return baseLayout(Group{title("Yapp: Register"), registerPageBody()})
}

func registerPageBody() Node {
	loginLink := A(
		Class("button is-pulled-right is-light is-outlined is-link is-responsive"),
		Href("/login"),
		Text("Already have an account?"),
	)
	header := H1(Class("title mb-5"), Text("Register"), loginLink)

	// Bulma's is-fullheight[-with-navbar] does not work well in mobile browsers.
	// See: https://github.com/jgthms/bulma/issues/2659
	return Section(Class("hero is-fullheight-with-navbar"),
		navbar(NavbarProps{}),
		heroBody(Div(Class("box"),
			header,
			registerForm(),
		)),
		footer(),
	)
}

func registerForm() Node {
	return Form(Method("POST"), Action("/register"),
		formField("text", "username", Text("Username")),
		formField("email", "email", Text("Email Address")),
		formField("password", "password", Text("Password")),
		formField("text", "display_name", Group{
			Text("Display Name"),
			Span(Class("has-text-dark"), Text(" (Optional)")),
		}),
		Hr(),
		formSubmit("Register", "is-medium is-white"),
		registerFormDisclaimer(),
	)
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
