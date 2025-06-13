package tests

import (
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

//nolint:gochecknoglobals
var (
	formHeaders = helperFormHeaders()
	alotOfBytes = make([]byte, 256)
	postFormReq = testRequest{
		method:       http.MethodPost,
		extraHeaders: formHeaders,
	}
	router http.Handler = nil
)

// TestCleanSlate tests against a new application, database has been migrated yet no data, and client has no cookies or any data.
func TestCleanSlate(t *testing.T) {
	router := helperNewRouter(t)
	snapshotHTML := helperSnapConfig("clean_slate")

	maxPostID := strconv.FormatInt(int64(math.MaxUint32)+1, 10)

	tests := []simpleURLTest{
		{"index", ""},
		{"index with trailing slash", "/"},
		{"nonexistent page", "/Q7O6CWASVVZS7BVI4YW6GDOK6K"},
		{"favicon", "/favicon.ico"},

		{"public dir with no file", "/public"},
		{"public dir with trailing slash", "/public/"},
		{"public dir with nonexistent file", "/public/Q7O6CWASVVZS7"},
		{"public dir with test.txt", "/public/test.txt"},

		{"home", "/home"},
		{"register", "/register"},
		{"login", "/login"},

		{"newpost", "/newpost"},
		{"postlist", "/postlist"},

		{"posts with no id", "/post"},
		{"posts with trailing slash", "/post/"},
		{"malformed post id", "/post/abc123"},

		{"post id greater than max uint32", "/post/" + maxPostID},
		{"negative post id", "/post/-123"},
		{"zero post id", "/post/0"},
		{"valid but nonexistent post", "/post/123"},
	}

	for _, test := range tests {
		test.do(t, snapshotHTML, router)
	}

	testRequest{path: "/logout", method: http.MethodPost}.do(t, snapshotHTML, router)
}

func FirstRegister(t *testing.T) {
	snapshotHTML := helperSnapConfig("first_register")
	firstCookies := testRequest{
		name: "registering",
		path: "/register",
		body: helperRegisterForm("testuser1", "test1@example.com", "testpassword", "First TestUser"),
	}.merge(postFormReq).do(t, snapshotHTML, router)

	firstAuthed := testRequest{
		cookies: firstCookies,
	}

	firstAuthedReqs := []testRequest{
		{path: "/home"},
		{path: "/newpost"},
		{path: "/postlist"},
		{path: "/post/-1"},
		{path: "/post/0"},
		{path: "/post/abc"},
		{path: "/post/1"},
		{path: "/post/2"},
		{path: "/post/1024"},
		{path: "/post"},
		{path: "/post", body: helperNewPostForm("Hello, world!")},
		{path: "/post", body: helperNewPostForm("\nH\ni\n!\n")},
		{path: "/post", body: helperNewPostForm("")},
		{path: "/post", body: helperNewPostForm(strings.Repeat("A", 1000))},
		{path: "/post", body: helperNewPostForm(strings.Repeat(" ", 1000))},
		{path: "/post", body: helperNewPostForm(strings.Repeat("\n", 200))},
		{path: "/post", body: helperNewPostForm(string(alotOfBytes))},
		{path: "/postlist"},
		{path: "/post/1"},
		{path: "/post/2"},
		{path: "/post/3"},
		{path: "/post/4"},
		{path: "/post/5"},
		{path: "/post/6"},
		{path: "/post/7"},
		{path: "/post/8"},
	}

	for _, req := range firstAuthedReqs {
		merged := req.merge(firstAuthed)
		if len(merged.body) != 0 {
			merged = merged.merge(postFormReq)
		}
		merged.do(t, snapshotHTML, router)

	}
}

func SecondRegister(t *testing.T) {
	snapshotHTML := helperSnapConfig("second_register")
	secondCookies := testRequest{
		name: "registering 2",
		path: "/register",
		body: helperRegisterForm("testuser2", "test2@example.net", "1234567890", ""),
	}.merge(postFormReq).do(t, snapshotHTML, router)

	secondAuthed := testRequest{
		cookies: secondCookies,
	}

	secondAuthedReqs := []testRequest{
		{path: "/home"},
		{path: "/newpost"},
		{path: "/postlist"},
		{path: "/post/1"},
		{path: "/post/2"},
		{path: "/post"},
		{path: "/post", body: helperNewPostForm("Hello, world!")},
		{path: "/post", body: helperNewPostForm("\nH\ni\n!\n")},
		{path: "/post", body: helperNewPostForm("")},
		{path: "/post/8"},
		{path: "/post/9"},
		{path: "/post/10"},
		{path: "/post/11"},
	}

	for _, req := range secondAuthedReqs {
		merged := req.merge(secondAuthed)
		if len(merged.body) != 0 {
			merged = merged.merge(postFormReq)
		}
		merged.do(t, snapshotHTML, router)

	}
}

func LoggingInAndOut(t *testing.T) {
	snapshotHTML := helperSnapConfig("logging_in_and_out")
	thirdCookies := testRequest{
		name: "logging in out",
		path: "/login",
		body: helperLoginForm("testuser1", "testpassword"),
	}.merge(postFormReq).do(t, snapshotHTML, router)

	thirdAuthed := testRequest{
		cookies: thirdCookies,
	}

	thirdAuthedReqs := []testRequest{
		{path: "/home"},
		{path: "/newpost"},
		{path: "/postlist"},
		{path: "/login"},
		{path: "/register"},
		{path: "/login", method: http.MethodPost},
		{path: "/register", method: http.MethodPost},
		{path: "/logout", method: http.MethodPost},
		{path: "/home"},
		{path: "/logout", method: http.MethodPost},
	}

	for _, req := range thirdAuthedReqs {
		merged := req.merge(thirdAuthed)
		if len(merged.body) != 0 {
			merged = merged.merge(postFormReq)
		}
		merged.do(t, snapshotHTML, router)

	}
}

func InvalidLogins(t *testing.T) {
	snapshotHTML := helperSnapConfig("invalid_logins")
	invalidLogins := [][2]string{
		{"nonexistent", "password123"},
		{"", ""},
		{"usernamehere", ""},
		{"", "passwordhere"},
		{"testuser1", "wrongpassword"},
		{"testuser1", strings.Repeat("long", 20)},
		{strings.Repeat("long", 20), "password123"},
		{string(alotOfBytes), "password123"},
		{string(alotOfBytes), string(alotOfBytes)},
		{"testuser2", "testpassword"},
	}

	for _, attempt := range invalidLogins {
		attemptReq := testRequest{
			path:         "/login",
			method:       http.MethodPost,
			extraHeaders: formHeaders,
			body:         helperLoginForm(attempt[0], attempt[1]),
		}
		attemptReq.do(t, snapshotHTML, router)

	}
}

func InvalidRegisters(t *testing.T) {
	snapshotHTML := helperSnapConfig("invalid_registers")
	invalidRegisters := [][4]string{
		{"", "", "", ""},
		{"testuser1", "test123@example.com", "password123", ""},
		{"user123", "test1@example.com", "password123", ""},
		{"abc", "a@example.com", "password123", ""},
		{strings.Repeat("user", 24), "test123@example.com", ""},
		{"user123", "a@example.com", "short", ""},
		{"user123", "a@example", strings.Repeat("long", 20), ""},
		{"[username]", "a@example", "password123", ""},
		{"user name", "a@example", "password123", ""},
		{string(alotOfBytes[:16]), "a@example", "password123", ""},
		{"user123", "test email@example.com", "password123", ""},
		{"user123", "", "password123", ""},
		{"user123", "example@test.", "password123", ""},
	}

	for _, attempt := range invalidRegisters {
		attemptReq := testRequest{
			path:         "/register",
			method:       http.MethodPost,
			extraHeaders: formHeaders,
			body:         helperRegisterForm(attempt[0], attempt[1], attempt[2], attempt[3]),
		}
		attemptReq.do(t, snapshotHTML, router)

	}
}

func TestAuthedUser(t *testing.T) {
	for i := range alotOfBytes {
		alotOfBytes[i] = byte(i)
	}
	router = helperNewRouter(t)

	t.Run("first register", FirstRegister)
	t.Run("second register", SecondRegister)
	t.Run("logging in and out", LoggingInAndOut)
	t.Run("invalid logins", InvalidLogins)
	t.Run("invalid registers", InvalidRegisters)

	// t.Run("expiring sessions", func(t *testing.T) {})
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
