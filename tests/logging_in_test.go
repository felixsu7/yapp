package tests

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

var formHeaders = helperFormHeaders() //nolint:gochecknoglobals

func TestLoggingIn(t *testing.T) {
	router := helperNewRouter(t)

	t.Run("registering with display name", func(t *testing.T) {
		snapshotHTML := helperSnapConfig("registering_with_display_name")

		formData := helperRegisterForm("test", "test@example.com", "qwertyuiop123", "Test User")
		formHeaders := helperFormHeaders()

		cookies := testRequest{
			path:         "/register",
			method:       http.MethodPost,
			body:         formData,
			cookies:      []*http.Cookie{},
			extraHeaders: formHeaders,
		}.do(t, snapshotHTML, router)

		authedParent := testRequest{
			cookies: cookies,
		}

		testRequest{path: "/home"}.merge(authedParent).do(t, snapshotHTML, router)
		testRequest{path: "/newpost"}.merge(authedParent).do(t, snapshotHTML, router)
		testRequest{path: "/post", method: http.MethodPost, extraHeaders: formHeaders, body: helperNewPostForm("Test")}.merge(authedParent).do(t, snapshotHTML, router)
		testRequest{path: "/post/1"}.merge(authedParent).do(t, snapshotHTML, router)

		testRequest{path: "/post", method: http.MethodPost, extraHeaders: formHeaders, body: helperNewPostForm("Hello, world!!!!")}.merge(authedParent).do(t, snapshotHTML, router)
		testRequest{path: "/post/2"}.merge(authedParent).do(t, snapshotHTML, router)
		testRequest{path: "/postlist"}.merge(authedParent).do(t, snapshotHTML, router)

		testRequest{path: "/post", method: http.MethodPost, extraHeaders: formHeaders, body: helperNewPostForm("Hello!\nWorld!\nTest!")}.merge(authedParent).do(t, snapshotHTML, router)
		testRequest{path: "/post", method: http.MethodPost, extraHeaders: formHeaders, body: helperNewPostForm("Test!\nWorld!\nHello!")}.merge(authedParent).do(t, snapshotHTML, router)
		testRequest{path: "/postlist"}.merge(authedParent).do(t, snapshotHTML, router)
		testRequest{path: "/postlist"}.do(t, snapshotHTML, router)
	})

	t.Run("registering with no display name", func(t *testing.T) {
		snapshotHTML := helperSnapConfig("registering_with_no_display_name")

		formData := helperRegisterForm("testalt", "testalt@example.net", "mnbvcxz098", "")

		cookies := testRequest{path: "/register", method: http.MethodPost, extraHeaders: formHeaders, body: formData}.do(t, snapshotHTML, router)

		authedParent := testRequest{
			cookies: cookies,
		}

		testRequest{path: "/post", method: http.MethodPost, extraHeaders: formHeaders, body: helperNewPostForm("QWERTY")}.merge(authedParent).do(t, snapshotHTML, router)
		testRequest{path: "/post", method: http.MethodPost, extraHeaders: formHeaders, body: helperNewPostForm("ZXCVBNM")}.merge(authedParent).do(t, snapshotHTML, router)
		testRequest{path: "/post", method: http.MethodPost, extraHeaders: formHeaders, body: helperNewPostForm("\nA\nB\nC\nD\n")}.merge(authedParent).do(t, snapshotHTML, router)

		testRequest{path: "/post/5"}.merge(authedParent).do(t, snapshotHTML, router)
		testRequest{path: "/post/6"}.merge(authedParent).do(t, snapshotHTML, router)
		testRequest{path: "/post/7"}.merge(authedParent).do(t, snapshotHTML, router)

		testRequest{path: "/post/8"}.merge(authedParent).do(t, snapshotHTML, router)

		testRequest{path: "/postlist"}.merge(authedParent).do(t, snapshotHTML, router)
	})

	t.Run("invalid registers", func(t *testing.T) {
		snapshotHTML := helperSnapConfig("invalid_registers")

		helper := func(username, email, password, displayName string) {
			t.Helper()
			formData := helperRegisterForm(username, email, password, displayName)
			testRequest{path: "/register", method: http.MethodPost, extraHeaders: formHeaders, body: formData}.do(t, snapshotHTML, router)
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
		snapshotHTML := helperSnapConfig("logging_in_and_out")

		formData := helperLoginForm("test", "qwertyuiop123")

		cookies := testRequest{path: "/login", method: http.MethodPost, extraHeaders: formHeaders, body: formData}.do(t, snapshotHTML, router)
		authedParent := testRequest{
			cookies: cookies,
		}

		testRequest{path: "/home"}.merge(authedParent).do(t, snapshotHTML, router)
		testRequest{path: "/login"}.merge(authedParent).do(t, snapshotHTML, router)
		testRequest{path: "/register"}.merge(authedParent).do(t, snapshotHTML, router)
		testRequest{path: "/logout", method: http.MethodPost}.merge(authedParent).do(t, snapshotHTML, router)
		testRequest{path: "/home"}.merge(authedParent).do(t, snapshotHTML, router)
		testRequest{path: "/login"}.merge(authedParent).do(t, snapshotHTML, router)
		testRequest{path: "/register"}.merge(authedParent).do(t, snapshotHTML, router)
	})
}

func helperNewPostForm(content string) []byte {
	formData := make(url.Values)
	formData.Set("content", content)

	return []byte(formData.Encode())
}

func helperLoginForm(username, password string) []byte {
	formData := make(url.Values)
	formData.Set("username", username)
	formData.Set("password", password)

	return []byte(formData.Encode())
}

func helperRegisterForm(username, email, password, displayName string) []byte {
	formData := make(url.Values)
	formData.Set("username", username)
	formData.Set("email", email)
	formData.Set("password", password)
	formData.Set("display_name", displayName)

	return []byte(formData.Encode())
}

func helperFormHeaders() http.Header {
	postedHeaders := make(http.Header)
	postedHeaders.Set("Content-Type", "application/x-www-form-urlencoded")

	return postedHeaders
}
