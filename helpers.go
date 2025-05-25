package main

import (
	"fmt"
	"html"
	"regexp"
)

var linkifier = regexp.MustCompile(`\[\[.+\]\]`)

func linkify(body []byte) []byte {
	escaped := html.EscapeString(string(body))

	return linkifier.ReplaceAllFunc([]byte(escaped), func(b []byte) []byte {
		title := b[2 : len(b)-2]

		return fmt.Appendf([]byte{}, "<a href=\"/view/%s\">%s</a>", title, title)
	})
}
