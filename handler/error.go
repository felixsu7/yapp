package handler

import (
	"net/http"
	"strconv"
	"strings"
)

type ErrorType int

type Error struct {
	// If not public, the message will be "Internal Server Error".
	Message string
	// If not public, the code will be 500.
	StatusCode int
}

func NewError(message string, code int) Error {
	return Error{
		Message:    message,
		StatusCode: code,
	}
}

func (e Error) Error() string {
	var sb strings.Builder

	if e.StatusCode != 0 {
		sb.WriteString(strconv.FormatInt(int64(e.StatusCode), 10) + " ")
	}

	if e.Message != "" {
		sb.WriteString(e.Message)
	}

	if sb.Len() == 0 {
		return "empty AppError"
	}

	return sb.String()
}

// TODO Present the error to the user nicer.
func (e Error) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	msg := e.Message
	code := e.StatusCode

	if msg == "" {
		msg = "Internal Server Error"
	}

	if code == 0 {
		code = http.StatusInternalServerError
	}

	http.Error(w, msg, code)
}
