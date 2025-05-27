package yapp

import (
	"net/http"
	"strconv"
	"strings"
)

type ErrorType int

type AppError struct {
	// If not public, the message will be "Internal Server Error".
	Message string
	// If not public, the code will be 500.
	StatusCode int
}

func (e AppError) Error() string {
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
func (e AppError) ServeHTTP(w http.ResponseWriter, r *http.Request) {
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

func NewError(message string, code int) AppError {
	return AppError{
		Message:    message,
		StatusCode: code,
	}
}
