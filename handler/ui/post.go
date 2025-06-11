package ui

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
	Link              string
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
	body := Div(Class("content"), Raw(lineBreaker(props.Content)))

	return Section(Class("hero is-fullheight-with-navbar"),
		navbar(props.Navbar),
		heroBody(postCard(props, body)),
		footer(),
	)
}

func MakePostPage(props NavbarProps) Node {
	return baseLayout(Group{
		title("Yapp: New Post"),
		makePostBody(props),
	})
}

func makePostBody(props NavbarProps) Node {
	body := Form(Action("/post"), Method("POST"),
		Div(Textarea(Class("textarea"), Rows("7"), Placeholder("Hello, world!"), Name("content"))),
		Br(),
		Div(Input(Class("input is-white"), Type("submit"), Value("Post"))),
	)

	return Section(Class("hero is-fullheight-with-navbar"),
		navbar(props),
		heroBody(postCard(PostProps{
			AuthorUsername:    props.Username,
			AuthorDisplayName: props.DisplayName,
			PostedWhen:        time.UnixMilli(0),
		}, body)),
		footer(),
	)
}

func PostList(props NavbarProps, posts []PostProps) Node {
	return baseLayout(Group{
		title("Yapp: Post List"),
		postListBody(props, posts),
	})
}

func postListBody(props NavbarProps, posts []PostProps) Node {
	return Section(Class("hero is-fullheight-with-navbar"),
		navbar(props),
		Div(Class("hero-body"), Div(Class("container"),
			Map(posts, func(post PostProps) Node {
				body := Div(Class("content"), Raw(lineBreaker(post.Content)))

				return Div(Class("py-2"), postCard(post, body))
			}),
		)),
		footer(),
	)
}

func postCard(props PostProps, body Node) Node {
	return Div(Class("box"), Div(Class("is-pulled-right is-relative"),
		If(!props.PostedWhen.Equal(time.UnixMilli(0)), Cite(Class("mr-1"), Text(time.Since(props.PostedWhen).Truncate(time.Second).String()+" ago."))),
		If(props.Link != "", Group{A(Class("button is-small"), Href(props.Link), Text("Go to Post"))})),

		H4(Class("title is-4"), Text(getName(props.AuthorUsername, props.AuthorDisplayName))),
		H6(Class("subtitle is-6"), Text("@"+props.AuthorUsername)),
		Hr(),
		body,
	)
}
