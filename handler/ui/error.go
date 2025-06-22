package ui

import (
	"net/http"
	"strconv"

	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

type ErrorProps struct {
	Title    string
	Subtitle string
	Code     int
}

func ErrorPage(props ErrorProps) Node {
	errorTitle := props.Title
	if errorTitle == "" {
		errorTitle = strconv.Itoa(props.Code) + " " + http.StatusText(props.Code)
	}
	return baseLayout("Yapp: Error!", Section(Class("hero"),
		Div(Class("hero-body"),
			H1(Class("title is-1"), Text(errorTitle)),
			Hr(),
			H3(Class("subtitle is-3"), Text(props.Subtitle)),
		),
	))
}

// Hack to pass around form values and requirements.
type FormDetails struct {
	Username    string
	Email       string
	DisplayName string
}

func (fd FormDetails) Error() string {
	return "bad form"
}
