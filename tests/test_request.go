package tests

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gkampitakis/go-snaps/snaps"
	"github.com/yosssi/gohtml"
)

type testRequest struct {
	name         string
	path         string
	method       string
	body         []byte
	cookies      []*http.Cookie
	extraHeaders http.Header
}

func (tr testRequest) do(t *testing.T, snapshot *snaps.Config, handler http.Handler) []*http.Cookie {
	t.Helper()

	var cookies []*http.Cookie

	t.Run(tr.name, func(t *testing.T) {
		t.Helper()

		bodyReader := bytes.NewBuffer(bytes.Clone(tr.body))

		res := httptest.NewRecorder()

		method := http.MethodGet
		if tr.method != "" {
			method = tr.method
		}

		req := httptest.NewRequest(method, "http://example.com"+tr.path, bodyReader)

		for key := range tr.extraHeaders {
			req.Header.Add(key, tr.extraHeaders.Get(key))
		}
		for _, cookie := range tr.cookies {
			req.AddCookie(cookie)
		}

		handler.ServeHTTP(res, req)

		requestString := req.Method + " " + req.URL.String()
		formattedRes := helperCleanBody(res.Body.Bytes())

		cleanedReqHeaders := helperCleanHeaders(req.Header)
		cleanedResHeaders := helperCleanHeaders(res.Header())

		stringedReqBody := "<empty request body>"
		if len(tr.body) != 0 {
			stringedReqBody = string(tr.body)
		}

		snapshot.MatchSnapshot(t, requestString, cleanedReqHeaders, stringedReqBody, "=====", res.Result().Status, cleanedResHeaders, string(formattedRes))

		cookies = helperExtractCookies(res)
	})

	return cookies
}

func (tr testRequest) merge(parent testRequest) testRequest {
	merged := tr
	if merged.name == "" {
		merged.name = parent.name
	}
	if merged.path == "" {
		merged.path = parent.path
	}
	if merged.method == "" {
		merged.method = parent.method
	}
	if len(merged.body) == 0 {
		merged.body = bytes.Clone(parent.body)
	}
	if len(merged.cookies) == 0 {
		merged.cookies = slices.Clone(parent.cookies)
	}
	if len(merged.extraHeaders) == 0 {
		merged.extraHeaders = parent.extraHeaders.Clone()
	}

	return merged
}

type simpleURLTest struct {
	name string
	page string
}

func (st simpleURLTest) do(t *testing.T, snapshot *snaps.Config, handler http.Handler) {
	t.Helper()
	full := testRequest{
		name: st.name,
		path: st.page,
	}

	_ = full.do(t, snapshot, handler)
}

func helperCleanHeaders(headers http.Header) http.Header {
	cloned := make(http.Header)
	for key, value := range headers {
		clonedValue := slices.Clone(value)
		cloned[key] = clonedValue
	}

	for idx, value := range cloned.Values("Set-Cookie") {
		if value != "" {
			setCookie, err := http.ParseSetCookie(value)
			if err != nil {
				panic(err)
			}
			cloned["Set-Cookie"][idx] = helperCleanCookie(setCookie).String()
		}
	}

	if value := cloned.Get("Cookie"); value != "" {
		cookies, err := http.ParseCookie(value)
		if err != nil {
			panic(err)
		}

		cleanedCookies := make([]string, len(cookies))

		for idx, cookie := range cookies {
			cleanedCookies[idx] = helperCleanCookie(cookie).String()
		}

		cloned.Set("Cookie", strings.Join(cleanedCookies, "; "))
	}

	return cloned
}

func helperCleanBody(body []byte) []byte {
	body = datetimeRegex.ReplaceAll(body, []byte("TEST-DA-TE TI:ME:00"))
	body = gohtml.FormatBytes(body)

	return body
}

func helperCleanCookie(cookie *http.Cookie) *http.Cookie {
	if cookie.Name == "session_token" && cookie.Value != "" {
		cookie.Value = "random_token"
	}

	if !cookie.Expires.Equal(time.UnixMilli(0)) {
		cookie.Expires = testExpiresTime
	}

	return cookie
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
