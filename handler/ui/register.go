package ui

import (
	"errors"
	"yapp/handler"
	"yapp/service"

	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

func RegisterPage(err error) Node {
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
			registerForm(err),
		)),
		footer(),
	))
}

func registerForm(err error) Node {
	return UIForm{
		Action: handler.RouteRegister,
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

func emailField(err error) TextField {
	var classes string
	footer := make(Group, 0)

	if errors.Is(err, service.ErrEmailRequired) {
		footer = append(footer, errorSubscript("Not Filled In"))
		classes = "is-danger"
	}
	if errors.Is(err, service.ErrInvalidEmail) {
		footer = append(footer, errorSubscript("Invalid Email Address"))
		classes = "is-danger"
	}
	if errors.Is(err, service.ErrEmailUsed) {
		footer = append(footer, errorSubscript("Email Address Has Already Been Used"))
		classes = "is-danger"
	}

	return TextField{
		Name:    "email",
		Type:    "email",
		Label:   Text("Email Address"),
		Classes: classes,
		Footer:  Div(Class("mt-1"), footer),
	}
}

func displayNameField(err error) TextField {
	var classes string
	footer := make(Group, 0)

	return TextField{
		Name:    "display_name",
		Label:   Group{Text("Display Name"), Span(Class("has-text-dark"), Text(" (Optional)"))},
		Classes: classes,
		Footer:  Div(Class("mt-1"), footer),
	}
}
