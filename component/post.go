package component

import (
	"time"

	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

func PostPage(author, content string, date time.Time) Node {
	return baseLayout(
		Group{
			Article(
				H5(Text(author)),
				BlockQuote(
					Div(Raw(lineBreaker(content))),
					Footer(Cite(Text(date.Format(time.ANSIC)))),
				),
			),
			Hr(),
			linkButton(Href("/makepost"), Text("New Post")),
			Br(),
			linkButton(Href("/postlist"), Text("List of All Posts")),
		},
	)
}

func MakePostPage() Node {
	return baseLayout(
		Group{
			H2(Text("New Post")),
			Hr(),
			Article(
				Form(
					Action("/post"),
					Method("POST"),
					BlockQuote(Div(Textarea(Name("content")))),
					Div(Input(Type("submit"), Value("Post"))),
				),
			),
		},
	)
}

type PostArgument struct {
	AuthorName string
	Content    string
	Link       string
}

func PostList(posts []PostArgument) Node {
	return baseLayout(
		Group{
			H2(Text("List of All Posts")),
			linkButton(Href("/makepost"), Text("New Post")),
			Br(),

			Map(posts, func(p PostArgument) Node {
				return Div(
					Hr(),

					BlockQuote(
						Div(Raw(lineBreaker(p.Content))),

						Footer(
							Cite(Text(p.AuthorName)),
						),
					),
					linkButton(
						Href(p.Link),
						Text("Go to Post"),
					),
				)
			}),
		},
	)
}
