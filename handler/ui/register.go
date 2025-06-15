package ui

import (
	"errors"
	"yapp/handler"
	"yapp/store"

	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

func RegisterPage(errs store.UIFormError) Node {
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
			registerForm(errs),
		)),
		footer(),
	))
}

func registerForm(errs store.UIFormError) Node {
	return UIForm{
		Action: handler.RouteRegister,
		Errors: errs,
		Fields: []UIField{
			usernameField(errs),
			emailField(errs),
			passwordField(errs),
			displayNameField(errs),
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

func emailField(errs store.UIFormError) TextField {
	var classes string
	footer := make(Group, 0)

	if errors.Is(errs, store.ErrEmailRequired) {
		footer = append(footer, errorSubscript("Not Filled In"))
		classes = "is-danger"
	}
	if errors.Is(errs, store.ErrInvalidEmail) {
		footer = append(footer, errorSubscript("Invalid Email Address"))
		classes = "is-danger"
	}
	if errors.Is(errs, store.ErrEmailUsed) {
		footer = append(footer, errorSubscript("Email Address Has Already Been Used"))
		classes = "is-danger"
	}

	return TextField{
		Name:    "email",
		Type:    "email",
		Label:   Text("Email Address"),
		Classes: classes,
		Footer:  Div(Class("mt-1"), footer),
		Value:   errs.Values.Get("email"),
	}
}

func displayNameField(errs store.UIFormError) TextField {
	var classes string
	footer := make(Group, 0)

	return TextField{
		Name:    "display_name",
		Label:   Group{Text("Display Name"), Span(Class("has-text-dark"), Text(" (Optional)"))},
		Classes: classes,
		Footer:  Div(Class("mt-1"), footer),
		Value:   errs.Values.Get("display_name"),
	}
}
