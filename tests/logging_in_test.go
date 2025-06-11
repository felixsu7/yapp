package tests

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestLoggingIn(t *testing.T) {
	router := helperNewRouter(t)
	get := helperRequesterMaker(t, router, http.MethodGet, nil)
	post := helperRequesterMaker(t, router, http.MethodPost, nil)

	t.Run("registering with display name", func(t *testing.T) {
		snapshotHTML := helperSnapshotMaker(helperSnapConfig("registering_with_display_name"))

		formData := helperRegisterForm("test", "test@example.com", "qwertyuiop123", "Test User")
		formHeaders := helperFormHeaders()

		postedW, postedR := post("/register", formHeaders, []byte(formData.Encode()))
		snapshotHTML(t, postedW, postedR)

		cookies := helperExtractCookies(postedW)

		authedGet := helperRequestAndSnapshotMaker(helperRequesterMaker(t, router, http.MethodGet, cookies), snapshotHTML)
		authedPost := helperRequestAndSnapshotMaker(helperRequesterMaker(t, router, http.MethodPost, cookies), snapshotHTML)

		authedGet(t, "/home", nil, nil)
		authedGet(t, "/newpost", nil, nil)
		authedPost(t, "/post", formHeaders, []byte(helperNewPostForm("Test").Encode()))
		authedGet(t, "/post/1", nil, nil)

		authedPost(t, "/post", formHeaders, []byte(helperNewPostForm("Hello, world!!!!").Encode()))
		authedGet(t, "/post/2", nil, nil)
		authedGet(t, "/postlist", nil, nil)

		authedPost(t, "/post", formHeaders, []byte(helperNewPostForm("Hello!\nWorld!\nTest!").Encode()))
		authedPost(t, "/post", formHeaders, []byte(helperNewPostForm("Test!\nWorld!\nHello!").Encode()))
		authedGet(t, "/postlist", nil, nil)
		res, req := get("/postlist", nil, nil)
		snapshotHTML(t, res, req)
	})

	t.Run("registering with no display name", func(t *testing.T) {
		snapshotHTML := helperSnapshotMaker(helperSnapConfig("registering_with_no_display_name"))

		formData := helperRegisterForm("testalt", "testalt@example.net", "mnbvcxz098", "")
		formHeaders := helperFormHeaders()

		postedW, postedR := post("/register", formHeaders, []byte(formData.Encode()))
		snapshotHTML(t, postedW, postedR)

		cookies := helperExtractCookies(postedW)

		authedGet := helperRequestAndSnapshotMaker(helperRequesterMaker(t, router, http.MethodGet, cookies), snapshotHTML)
		authedPost := helperRequestAndSnapshotMaker(helperRequesterMaker(t, router, http.MethodPost, cookies), snapshotHTML)

		authedPost(t, "/post", formHeaders, []byte(helperNewPostForm("QWERTY").Encode()))
		authedPost(t, "/post", formHeaders, []byte(helperNewPostForm("ZXCVBNM").Encode()))
		authedPost(t, "/post", formHeaders, []byte(helperNewPostForm("\nA\nB\nC\nD\n").Encode()))

		authedGet(t, "/post/5", nil, nil)
		authedGet(t, "/post/6", nil, nil)
		authedGet(t, "/post/7", nil, nil)

		authedGet(t, "/post/8", nil, nil)

		authedGet(t, "/postlist", nil, nil)
	})

	t.Run("invalid registers", func(t *testing.T) {
		snapshotHTML := helperSnapshotMaker(helperSnapConfig("invalid_registers"))

		formHeaders := helperFormHeaders()
		helper := func(username, email, password, displayName string) {
			t.Helper()
			formData := helperRegisterForm(username, email, password, displayName)
			postedW, postedR := post("/register", formHeaders, []byte(formData.Encode()))
			snapshotHTML(t, postedW, postedR)
		}

		helper("", "", "", "")
		helper("test", "a@a", "qwertyiop", "")
		helper("test123", "test@example.com", "poiuytrewq", "")
		helper("test0", "invalid_email", "1234567890", "")
		helper("username with spaces", "a@z", "idkanymore", "")
		helper("test098", "", "password", "")
		helper("[user$name]", "a@h", "asdfghjkl", "")

		helper("abc", "a@l", "qwertyiop", "")
		helper("qwertyuiopasdfghjklzxcvbnm", "a@b", "1234567890", "")
		helper("tester", "a@b", "1234", "")
		helper("test123", "a@b", strings.Repeat("1234", 72), "")
	})

	t.Run("logging in and out", func(t *testing.T) {
		snapshotHTML := helperSnapshotMaker(helperSnapConfig("logging_in_and_out"))
		formHeaders := helperFormHeaders()

		formData := make(url.Values)
		formData.Set("username", "test")
		formData.Set("password", "qwertyuiop123")

		postedW, postedR := post("/login", formHeaders, []byte(formData.Encode()))
		snapshotHTML(t, postedW, postedR)

		cookies := helperExtractCookies(postedW)

		authedGet := helperRequestAndSnapshotMaker(helperRequesterMaker(t, router, http.MethodGet, cookies), snapshotHTML)
		authedPost := helperRequestAndSnapshotMaker(helperRequesterMaker(t, router, http.MethodPost, cookies), snapshotHTML)
		authedGet(t, "/home", nil, nil)
		authedGet(t, "/login", nil, nil)
		authedGet(t, "/register", nil, nil)
		authedPost(t, "/logout", nil, nil)
		authedGet(t, "/home", nil, nil)
		authedGet(t, "/login", nil, nil)
		authedGet(t, "/register", nil, nil)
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

func helperNewPostForm(content string) url.Values {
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
