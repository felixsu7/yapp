package main

import (
	"fmt"
	"io"
	"regexp"
)

var linkifier = regexp.MustCompile(`\[\[.+\]\]`)

func linkify(body []byte) []byte {
	return linkifier.ReplaceAllFunc(body, func(b []byte) []byte {
		title := b[2 : len(b)-2]

		return fmt.Appendf([]byte{}, "<a href=\"/view/%s\">%s</a>", title, title)
	})
}

func renderTemplate(w io.Writer, tmpl string, data any) error {
	return templates.ExecuteTemplate(w, tmpl+".html", data)
}
