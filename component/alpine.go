package component

import (
	. "maragu.dev/gomponents"
)

func XInit(expression string) Node {
	return Attr("x-init", expression)
}

func XData(expression string) Node {
	return Attr("x-data", expression)
}

func XModel(expression string) Node {
	return Attr("x-model", expression)
}

func XModelable(expression string) Node {
	return Attr("x-modelable", expression)
}

func XBind(attr, expression string) Node {
	return Attr("x-bind:"+attr, expression)
}

func XOn(event, expression string) Node {
	return Attr("x-on:"+event, expression)
}

func XEffect(expression string) Node {
	return Attr("x-effect", expression)
}

func XIf(expression string) Node {
	return Attr("x-if", expression)
}

func XShow(expression string) Node {
	return Attr("x-show", expression)
}

func XText(expression string) Node {
	return Attr("x-text", expression)
}

func XHTML(expression string) Node {
	return Attr("x-html", expression)
}
