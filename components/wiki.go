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

func erudaNode() Node {
	return Group([]Node{
		Script(Src("/static/eruda.js")),
		Script(Text("eruda.init();")),
	})
}

func FullPageWrapper(n Node) Node {
	_, eruda := os.LookupEnv("ERUDA")

	return HTML(
		Head(
			If(eruda, erudaNode()),
			Link(Rel("stylesheet"), Href("/static/pico.slate.min.css")),
		),
		Body(n),
	)
}

func ViewComponent(title string, body []byte, exists bool) Group {
	var n Group
	if exists {
		raw := string(lineBreaker(linkify(body)))
		n = []Node{
			P(A(Href("/edit/"+title), Text("[Edit Page]"))),
			Br(),
			Div(Raw(raw)),
		}
	} else {
		n = []Node{
			P(A(Href("/edit/"+title), Text("[Create Page]"))),
			Br(),
			P(B(Text("This page does not exist."))),
		}
	}

	return []Node{
		H1(Text(title)),
		P(A(Href("/list"), Text("[List of All Pages]"))),
		n,
	}
}

func EditComponent(title string, body []byte) Group {
	return []Node{
		H1(Text("Editing " + title)),
		Br(),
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
		Br(),
		Ul(
			Map(pages, func(p string) Node {
				return Li(A(Href("/view/"+p), Text(p)))
			}),
		),
	}
}
