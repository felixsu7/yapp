package ui

import (
	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

type FieldType int

const (
	TextField FieldType = iota
	SubmitButton
	EmailField
	PasswordField
	// CheckboxField
	// OptionsField
	PlaceholderOnly
)

type FormField struct {
	Type        FieldType
	Placeholder Node
	Name        string
	Label       Node
	Value       string
	Errors      []error
	Classes     string
	// Checked     bool
	// Options     []Node
}

type UIForm struct {
	Fields []FormField
	Header Node
	Path   string
}

func (f *UIForm) Node() Node {
	return Form(Method("POST"), Action(f.Path),
		Map(f.Fields, func(field FormField) Node {
			switch field.Type {
			case TextField, EmailField, PasswordField, SubmitButton:
				var inputType string
				switch field.Type {
				case TextField:
					inputType = "text"
				case EmailField:
					inputType = "email"
				case PasswordField:
					inputType = "password"
				case SubmitButton:
					inputType = "submit"
				}
				return Group{
					If(field.Label != nil, Label(Class("label"), For(field.Name), field.Label)),
					Div(Class("field"),
						Div(Class("control is-expanded"),
							Input(Class("input "+field.Classes),
								Type(inputType),
								If(field.Type != SubmitButton, Name(field.Name)),
								Value(field.Value),
							),
						),
					),
				}
			case PlaceholderOnly:
				return field.Placeholder
			}
			return nil
		}),
	)
}

func formField(inputType, name string, label Node) Node {
	return Group{
		Label(Class("label"), For(name), label),
		Div(Class("field"),
			Div(Class("control is-expanded"),
				Input(Class("input"),
					Type(inputType),
					Name(name),
				),
			),
		),
	}
}

func formSubmit(value, classes string) Node {
	return Div(Class("field"),
		Div(Class("control is-expanded"),
			Input(Class("input "+classes),
				Type("submit"),
				Value(value),
			),
		),
	)
}

// func csrfToken(csrf string) Node {
// 	return Input(Type("hidden"), Name("CSRF_TOKEN"), Value(csrf))
// }
