package ui

import (
	"errors"
	"io"
	"strconv"
	"strings"

	"yapp/service"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

type UIField interface {
	Node(error) Node
}

type NodeWrapper struct {
	Wraps Node
}

func Wrap(n Node) NodeWrapper {
	return NodeWrapper{Wraps: n}
}

func (n NodeWrapper) Node(error) Node {
	return n.Wraps
}

type TextField struct {
	Name        string
	Type        string
	Label       Node
	Placeholder string
	Value       string
	Classes     string
	Footer      Node
}

func (f TextField) Node(error) Node {
	inputType := "text"
	if f.Type != "" {
		inputType = f.Type
	}

	var labelNode Node
	if f.Label != nil {
		labelNode = Label(Class("label"), For(f.Name), f.Label)
	}
	if f.Label == nil && f.Name != "" {
		labelNode = Label(Class("label"), For(f.Name), Text(cases.Title(language.English).String(f.Name)))
	}

	return Group{
		labelNode,
		Div(Class("field"), Div(Class("control is-expanded"),
			Input(Class(strings.TrimSpace("input "+f.Classes)),
				Type(inputType),
				Name(f.Name),
				If(f.Placeholder != "", Placeholder(f.Placeholder)),
				If(f.Value != "", Value(f.Value)),
			),
		), f.Footer),
	}
}

type TextArea struct {
	Name        string
	Value       string
	Placeholder string
	Rows        int
	Classes     string
	Footer      Node
}

func (f TextArea) Node(errs error) Node {
	return Div(Class("field"), Textarea(Class(strings.TrimSpace("textarea "+f.Classes)), Rows(strconv.Itoa(f.Rows)), Placeholder(f.Placeholder), Name(f.Name), Text(f.Value)), f.Footer)
}

type FormSubmit struct {
	Value   string
	Classes string
	Footer  Node
}

func (f FormSubmit) Node(errs error) Node {
	return Div(Class("field"),
		Div(Class("control is-expanded"),
			Input(Class(strings.TrimSpace("input "+f.Classes)),
				Type("submit"),
				Value(f.Value),
			),
		), f.Footer)
}

type UIForm struct {
	Fields []UIField
	Action string
	Errors error
}

func (uf UIForm) Render(w io.Writer) error {
	return Form(Method("POST"), Action(uf.Action), Map(uf.Fields, func(f UIField) Node { return f.Node(uf.Errors) })).Render(w)
}

func usernameField(err error) TextField {
	var classes string
	footer := make(Group, 0)

	if errors.Is(err, service.ErrUsernameFieldNotFilled) {
		footer = append(footer, errorSubscript("Not Filled In"))
		classes = "is-danger"
	}
	if errors.Is(err, service.ErrUserNotExist) {
		footer = append(footer, errorSubscript("User Does Not Exist"))
		classes = "is-danger"
	}
	if errors.Is(err, service.ErrUserExist) {
		footer = append(footer, errorSubscript("Username Has Already Been Used"))
		classes = "is-danger"
	}
	if errors.Is(err, service.ErrIncorrectCredentials) {
		footer = append(footer, errorSubscript("Incorrect Credentials"))
		classes = "is-danger"
	}
	if errors.Is(err, service.ErrInvalidUsername) {
		footer = append(footer, errorSubscript("Invalid Username"))
		classes = "is-danger"
	}
	if errors.Is(err, service.ErrUsernameTooShort) {
		footer = append(footer, errorSubscript("Username is Too Short"))
		classes = "is-danger"
	}
	if errors.Is(err, service.ErrUsernameTooLong) {
		footer = append(footer, errorSubscript("Username is Too Long"))
		classes = "is-danger"
	}

	var formDetails FormDetails
	errors.As(err, &formDetails)

	return TextField{
		Name:    "username",
		Classes: classes,
		Value:   formDetails.Username,
		Footer:  Div(Class("mt-1"), footer),
	}
}

func passwordField(err error) TextField {
	var classes string
	footer := make(Group, 0)

	if errors.Is(err, service.ErrPasswordFieldNotFilled) {
		footer = append(footer, errorSubscript("Not Filled In"))
		classes = "is-danger"
	}
	if errors.Is(err, service.ErrIncorrectCredentials) {
		footer = append(footer, errorSubscript("Incorrect Credentials"))
		classes = "is-danger"
	}
	if errors.Is(err, service.ErrPasswordTooShort) {
		footer = append(footer, errorSubscript("Password is Too Short"))
		classes = "is-danger"
	}
	if errors.Is(err, service.ErrPasswordTooLong) {
		footer = append(footer, errorSubscript("Password is Too Long"))
		classes = "is-danger"
	}

	var formDetails FormDetails
	errors.As(err, &formDetails)

	return TextField{
		Name:    "password",
		Type:    "password",
		Classes: classes,
		Footer:  Div(Class("mt-1"), footer),
	}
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

	var formDetails FormDetails
	errors.As(err, &formDetails)

	return TextField{
		Name:    "email",
		Type:    "email",
		Label:   Text("Email Address"),
		Classes: classes,
		Value:   formDetails.Email,
		Footer:  Div(Class("mt-1"), footer),
	}
}

func displayNameField(err error) TextField {
	var classes string
	footer := make(Group, 0)

	var formDetails FormDetails
	errors.As(err, &formDetails)

	return TextField{
		Name:    "display_name",
		Label:   Group{Text("Display Name"), Span(Class("has-text-dark"), Text(" (Optional)"))},
		Classes: classes,
		Value:   formDetails.DisplayName,
		Footer:  Div(Class("mt-1"), footer),
	}
}
