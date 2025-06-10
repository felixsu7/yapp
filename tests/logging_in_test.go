package tests

import (
	"net/http"
	"testing"
)

func TestLoggingIn(t *testing.T) {
	t.Parallel()
	router := helperNewRouter(t)
	snapshotHTML := helperSnapperMaker(helperSnapMaker("logging_in"))
	GET := helperRequesterMaker(t, router, http.MethodGet)

	t.Run("registering", func(t *testing.T) {
		t.Parallel()
		homeW, homeR := GET("/home", nil)
		snapshotHTML(t, homeW, homeR)
	})
}
