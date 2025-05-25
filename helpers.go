package main

import (
	"fmt"
	"html"
	"net/http"
	"regexp"

	"github.com/a-h/templ"
	"socmedclone/components"
)

var linkifier = regexp.MustCompile(`\[\[.+\]\]`)

func linkify(body []byte) []byte {
	escaped := html.EscapeString(string(body))

	return linkifier.ReplaceAllFunc([]byte(escaped), func(b []byte) []byte {
		title := b[2 : len(b)-2]

		return fmt.Appendf([]byte{}, "<a href=\"/view/%s\">%s</a>", title, title)
	})
}

func fullPageRender(w http.ResponseWriter, r *http.Request, c templ.Component) {
	wrapped := components.FullPageWrapper(c)

	if err := wrapped.Render(r.Context(), w); err != nil {
		internalServerError(w, err)
	}
}
