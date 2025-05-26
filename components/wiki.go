package components

import (
	"bytes"
	"fmt"
	"html"
	"os"
	"regexp"

	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

var linkifier = regexp.MustCompile(`\[\[[a-zA-Z0-9]+\]\]`)

func linkify(body []byte) []byte {
	escaped := html.EscapeString(string(body))

	return linkifier.ReplaceAllFunc([]byte(escaped), func(b []byte) []byte {
		title := b[2 : len(b)-2]

		return fmt.Appendf([]byte{}, "<a href=\"/view/%s\">%s</a>", title, title)
	})
}

func lineBreaker(body []byte) []byte {
	return bytes.ReplaceAll(body, []byte{'\n'}, []byte("<br>"))
}

func erudaConsole() Node {
	return Group([]Node{
		Script(Src("/public/eruda.min.js")),
		Script(Text("eruda.init();")),
	})
}

func linkButton(children ...Node) Node {
	return A(append(children, Role("button"))...)
}

func FullPageWrapper(n Node) Node {
	_, eruda := os.LookupEnv("ERUDA")

	return Doctype(HTML(
		Head(
			Meta(Charset("UTF-8")),
			Meta(Name("viewport"), Content("width=device-width, initial-scale=1")),
			Meta(Name("color-scheme"), Content("light dark")),

			If(eruda, erudaConsole()),

			Script(Src("/public/htmx.min.js")),
			Script(Src("/public/alpine.min.js"), Defer()),

			Link(Rel("stylesheet"), Href("/public/pico.slate.min.css")),
			Link(Rel("stylesheet"), Href("/public/styles.css")),

			TitleEl(Text("Yapp")),
		),
		Body(
			Class("container"),
			n,
		),
	))
}

func ViewComponent(title string, body []byte, exists bool) Group {
	var n Group

	if exists {
		raw := string(lineBreaker(linkify(body)))
		n = []Node{
			linkButton(Href("/edit/"+title), Text("Edit Page")),
			Hr(),
			Article(Div(Raw(raw))),
		}
	} else {
		n = []Node{
			linkButton(Href("/edit/"+title), Text("Create Page")),
			Hr(),
			P(B(Text("This page does not exist."))),
		}
	}

	return []Node{
		H1(Text(title)),
		linkButton(Href("/list"), Text("List of All Pages")),
		n,
	}
}

func EditComponent(title string, body []byte) Group {
	return []Node{
		H1(Text("Editing " + title)),
		Hr(),
		Form(
			Action("/save/"+title),
			Method("POST"),

			Div(Textarea(
				Name("body"), Rows("20"), Cols("20"),
				Text(string(body)),
			)),
			Div(Input(Type("submit"), Value("Save"))),
		),
	}
}

func ListComponent(pages []string) Group {
	return []Node{
		H1(Text("List of All Pages")),
		Hr(),
		Ul(
			Map(pages, func(p string) Node {
				return Li(A(Href("/view/"+p), Text(p)))
			}),
		),
	}
}
