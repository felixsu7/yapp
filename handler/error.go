package handler

import "net/http"

func ErrorHandler(ctx *Context, err error) {
	http.Error(ctx.W, err.Error(), http.StatusInternalServerError)
}
