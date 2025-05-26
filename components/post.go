package components

import (
	"strconv"
	"time"

	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
	"yapp/models"
)

func PostPage(author, content string, date time.Time) Node {
	return FullPageWrapper(
		Article(
			H5(Text(author)),
			BlockQuote(
				Div(Text(content)),
				Footer(Cite(Text(date.Format(time.ANSIC)))),
			),
		),
		Hr(),
		linkButton(Href("/makepost"), Text("New Post")),
		Br(),
		linkButton(Href("/postlist"), Text("List of All Posts")),
	)
}

func MakePostPage() Node {
	return FullPageWrapper(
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
	)
}

func PostList(posts []*models.Post) Node {
	return FullPageWrapper(
		H2(Text("List of All Posts")),
		linkButton(Href("/makepost"), Text("New Post")),
		Br(),

		Map(posts, func(p *models.Post) Node {
			author := "id:" + strconv.FormatInt(int64(p.AuthorID), 10)

			return Div(
				Hr(),

				BlockQuote(
					Div(Text(string(p.Content))),

					Footer(
						Cite(Text(author)),
					),
				),
				linkButton(
					Href("/post/"+strconv.FormatInt(int64(p.ID), 10)),
					Text("Go to Post"),
				),
			)
		}),
	)
}
