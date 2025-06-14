package ui

import (
	"time"
	"yapp/handler"

	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

func PostPage(session SessionProps, post PostProps) Node {
	pageTitle := post.AuthorName() + "'s Post"
	body := Div(Class("content"), Raw(lineBreaker(post.Content)))
	post.Link = ""

	return baseLayout(pageTitle, Section(Class("hero is-fullheight-with-navbar"),
		navbar(session),
		heroBody(postCard(post, body)),
		footer(),
	))
}

func NewPostPage(session SessionProps) Node {
	// body := Form(Action(handler.RoutePost), Method("POST"),
	// 	Div(Textarea(Class("textarea"), Rows("7"), Placeholder("Hello, world!"), Name("content"))),
	// 	Br(),
	// 	Div(Input(Class("input is-white"), Type("submit"), Value("Post"))))

	body := UIForm{
		Action: handler.RoutePost,
		Fields: []UIField{
			TextArea{
				Name:        "content",
				Placeholder: "Hello, world!",
				Rows:        7,
			},
			Wrap(Br()),
			FormSubmit{
				Value:   "Post",
				Classes: "is-white",
			},
		},
	}

	return baseLayout("Yapp: New Post", Section(Class("hero is-fullheight-with-navbar"),
		navbar(session),
		heroBody(postCard(PostProps{
			AuthorUsername:    session.Username,
			AuthorDisplayName: session.DisplayName,
			PostedWhen:        time.UnixMilli(0),
		}, body)),
		footer(),
	))
}

func PostList(session SessionProps, posts []PostProps) Node {
	return baseLayout("Yapp: Post List", Section(Class("hero is-fullheight-with-navbar"),
		navbar(session),
		Div(Class("hero-body"), Div(Class("container"),
			Map(posts, func(post PostProps) Node {
				body := Div(Class("content"), Raw(lineBreaker(post.Content)))

				return Div(Class("py-2"), postCard(post, body))
			}),
		)),
		footer(),
	))
}

func postCard(post PostProps, body Node) Node {
	return Div(Class("box"), Div(Class("is-pulled-right is-relative"),
		If(!post.PostedWhen.Equal(time.UnixMilli(0)), Cite(Class("mr-1"), Text(time.Since(post.PostedWhen).Truncate(time.Second).String()+" ago."))),
		If(post.Link != "", Group{A(Class("button is-small"), Href(post.Link), Text("Go to Post"))})),

		H4(Class("title is-4"), Text(post.AuthorName())),
		H6(Class("subtitle is-6"), Text("@"+post.AuthorUsername)),
		Hr(),
		body,
	)
}
