package tests

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestLoggingIn(t *testing.T) {
	router := helperNewRouter(t)
	snapshotHTML := helperSnapshotMaker(helperSnapConfig("logging_in"))
	post := helperRequesterMaker(t, router, http.MethodPost, nil)

	t.Run("registering", func(t *testing.T) {
		formData := helperRegisterForm("test", "test@example.com", "qwertyuiop123", "Test User")
		postedHeaders := helperFormHeaders()

		postedW, postedR := post("/register", postedHeaders, []byte(formData.Encode()))
		snapshotHTML(t, postedW, postedR)

		cookies := helperExtractCookies(postedW)

		authedGet := helperRequestAndSnapshotMaker(helperRequesterMaker(t, router, http.MethodGet, cookies), snapshotHTML)
		authedPost := helperRequestAndSnapshotMaker(helperRequesterMaker(t, router, http.MethodPost, cookies), snapshotHTML)

		authedGet(t, "/home", nil, nil)
		authedGet(t, "/makepost", nil, nil)
		authedPost(t, "/post", nil, []byte(helperMakePostForm("Test").Encode()))
		authedGet(t, "/post/1", nil, nil)
		authedPost(t, "/post", nil, []byte(helperMakePostForm("Hello, world!!!!").Encode()))
		authedGet(t, "/post/2", nil, nil)
	})
}

func helperRequestAndSnapshotMaker(requester func(string, http.Header, []byte) (*httptest.ResponseRecorder, *http.Request), snapshot func(*testing.T, *httptest.ResponseRecorder, *http.Request)) func(t *testing.T, url string, headers http.Header, body []byte) (*httptest.ResponseRecorder, *http.Request) {
	return func(t *testing.T, url string, headers http.Header, body []byte) (*httptest.ResponseRecorder, *http.Request) {
		t.Helper()
		res, req := requester(url, headers, body)
		snapshot(t, res, req)

		return res, req
	}
}

func helperMakePostForm(content string) url.Values {
	formData := make(url.Values)
	formData.Set("content", content)

	return formData
}

func helperRegisterForm(username, email, password, displayName string) url.Values {
	formData := make(url.Values)
	formData.Set("username", username)
	formData.Set("email", email)
	formData.Set("password", password)
	formData.Set("display_name", displayName)

	return formData
}

func helperFormHeaders() http.Header {
	postedHeaders := make(http.Header)
	postedHeaders.Set("Content-Type", "application/x-www-form-urlencoded")

	return postedHeaders
}

func helperExtractCookies(w *httptest.ResponseRecorder) []*http.Cookie {
	cookies := make([]*http.Cookie, len(w.Header().Values("Set-Cookie")))

	for idx, value := range w.Header().Values("Set-Cookie") {
		cookie, err := http.ParseSetCookie(value)
		if err != nil {
			panic(err)
		}
		cookies[idx] = cookie
	}

	return cookies
}
