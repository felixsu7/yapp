package ui

import (
	"io"
	"strconv"
	"strings"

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
