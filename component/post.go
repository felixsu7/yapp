package component

import (
	"time"

	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

type PostProps struct {
	Content           string
	AuthorDisplayName string
	AuthorUsername    string
	PostedWhen        time.Time
	Navbar            NavbarProps
}

func getName(username, display string) string {
	if display == "" {
		return username
	}

	return display
}

func PostPage(props PostProps) Node {
	pageTitle := title(getName(props.AuthorUsername, props.AuthorDisplayName) + "'s Post")

	return baseLayout(Group{pageTitle, postBody(props)})
}

func postBody(props PostProps) Node {
	return Section(Class("hero is-fullheight-with-navbar"),
		navbar(props.Navbar),
		heroBody(Div(
			Class("box"),
			Cite(
				Class("is-pulled-right is-relative is-overlay"),
				Text(time.Since(props.PostedWhen).Truncate(time.Second).String()+" ago."),
			),
			H4(Class("title is-4"), Text(getName(props.AuthorUsername, props.AuthorDisplayName))),
			H6(Class("subtitle is-6"), Text("@"+props.AuthorUsername)),
			Hr(),
			Div(Class("content"), Text(props.Content)),
		)),
		footer(),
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
