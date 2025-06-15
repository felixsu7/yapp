package ui

import (
	"errors"
	"yapp/handler"
	"yapp/store"

	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

func LoginPage(errs store.UIFormError) Node {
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
			loginForm(errs),
			forgotPasswordLink(),
		)),
		footer(),
	))
}

func loginForm(errs store.UIFormError) Node {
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
		Action: handler.RouteLogin,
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

func usernameField(errs store.UIFormError) TextField {
	var classes string
	footer := make(Group, 0)

	if errors.Is(errs, store.ErrUsernameFieldNotFilled) {
		footer = append(footer, errorSubscript("Not Filled In"))
		classes = "is-danger"
	}
	if errors.Is(errs, store.ErrUserNotExist) {
		footer = append(footer, errorSubscript("User Does Not Exist"))
		classes = "is-danger"
	}
	if errors.Is(errs, store.ErrUserExist) {
		footer = append(footer, errorSubscript("Username Has Already Been Used"))
		classes = "is-danger"
	}
	if errors.Is(errs, store.ErrInvalidUsername) {
		footer = append(footer, errorSubscript("Invalid Username"))
		classes = "is-danger"
	}
	if errors.Is(errs, store.ErrUsernameTooShort) {
		footer = append(footer, errorSubscript("Username is Too Short"))
		classes = "is-danger"
	}
	if errors.Is(errs, store.ErrUsernameTooLong) {
		footer = append(footer, errorSubscript("Username is Too Long"))
		classes = "is-danger"
	}

	return TextField{
		Name:    "username",
		Classes: classes,
		Footer:  Div(Class("mt-1"), footer),
		Value:   errs.Values.Get("username"),
	}
}

func passwordField(errs store.UIFormError) TextField {
	var classes string
	footer := make(Group, 0)

	if errors.Is(errs, store.ErrPasswordFieldNotFilled) {
		footer = append(footer, errorSubscript("Not Filled In"))
		classes = "is-danger"
	}
	if errors.Is(errs, store.ErrWrongPassword) {
		footer = append(footer, errorSubscript("Wrong Password"))
		classes = "is-danger"
	}
	if errors.Is(errs, store.ErrPasswordTooShort) {
		footer = append(footer, errorSubscript("Password is Too Short"))
		classes = "is-danger"
	}
	if errors.Is(errs, store.ErrPasswordTooLong) {
		footer = append(footer, errorSubscript("Password is Too Long"))
		classes = "is-danger"
	}

	return TextField{
		Name:    "password",
		Type:    "password",
		Classes: classes,
		Footer:  Div(Class("mt-1"), footer),
		Value:   errs.Values.Get("password"),
	}
}

func errorSubscript(msg string) Node {
	return P(Class("has-text-danger is-size-7"), Text(msg))
}
