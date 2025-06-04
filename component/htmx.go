package component

import (
	. "maragu.dev/gomponents"
)

func HxBoost() Node {
	return Attr("hx-boost", "true")
}

func HxPost(link string) Node {
	return Attr("hx-post", link)
}
