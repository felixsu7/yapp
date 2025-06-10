package tests

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"yapp/handler"
	"yapp/handler/routes"
	"yapp/store"

	"github.com/gkampitakis/go-snaps/snaps"
	"github.com/yosssi/gohtml"
)

//nolint:gochecknoglobals
var (
	dbCounter       = atomic.Int64{}
	testExpiresTime = time.UnixMilli(1562458592000) //nolint:mnd

	datetimeRegex = regexp.MustCompile(`[0-9]+-[0-9]+-[0-9]+ [0-9]+:[0-9]+:[0-9]+`) // Silly, but it works, at least for now.
)

func helperSnapshotMaker(snap *snaps.Config) func(t *testing.T, res *httptest.ResponseRecorder, req *http.Request) {
	return func(t *testing.T, res *httptest.ResponseRecorder, req *http.Request) {
		t.Helper()

		requestString := req.Method + " " + req.URL.String()
		formattedRes := helperCleanBody(res.Body.Bytes())

		cleanedReqHeaders := helperCleanHeaders(req.Header)
		cleanedResHeaders := helperCleanHeaders(res.Header())

		snap.MatchSnapshot(t, requestString, cleanedReqHeaders, res.Result().Status, cleanedResHeaders, string(formattedRes))
	}
}

func helperRequesterMaker(t *testing.T, handler http.Handler, method string, cookies []*http.Cookie) func(url string, headers http.Header, body []byte) (*httptest.ResponseRecorder, *http.Request) {
	t.Helper()

	return func(url string, headers http.Header, body []byte) (*httptest.ResponseRecorder, *http.Request) {
		t.Helper()

		bodyReader := bytes.NewBuffer(body)

		res := httptest.NewRecorder()
		req := httptest.NewRequest(method, "http://example.com"+url, bodyReader)

		for key := range headers {
			req.Header.Add(key, headers.Get(key))
		}
		for _, cookie := range cookies {
			req.AddCookie(cookie)
		}

		handler.ServeHTTP(res, req)

		return res, req
	}
}

func helperNewRouter(t *testing.T) http.Handler {
	t.Helper()

	cfg := helperConfig()

	store, err := store.New(cfg)
	if err != nil {
		panic(err)
	}

	ctx := handler.NewContext(store)

	router := routes.New(ctx)

	return router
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

func helperSnapConfig(name string) *snaps.Config {
	return snaps.WithConfig(snaps.Filename(name), snaps.Ext(".html"), snaps.Dir("./data"))
}

func helperConfig() *store.Config {
	newCounter := dbCounter.Add(1)
	//nolint:mnd
	return &store.Config{
		Server: struct {
			Address           string        "env-default:\":8080\" env:\"YAPP_ADDRESS\""
			ReadHeaderTimeout time.Duration "env-default:\"5s\""
			GracefulShutdown  time.Duration "env-default:\"25s\""
		}{},
		Database: struct {
			Driver string "env-required:\"true\" env:\"YAPP_DBDRIVER\""
			Source string "env-required:\"true\" env:\"YAPP_DBSOURCE\""
		}{
			Driver: "sqlite3",
			Source: "file:test" + strconv.FormatInt(newCounter, 10) + ".db?mode=memory&cache=shared&_fk=1",
		},
		Logger: struct {
			Level string "env-default:\"info\""
			File  string "env:\"YAPP_LOGFILE\""
		}{
			Level: "debug",
		},
		Sessions: struct {
			ExpirationDuration time.Duration "env-default:\"168h\""
		}{
			ExpirationDuration: time.Hour,
		},
		Usernames: struct {
			MinLength int "env-default:\"4\""
			MaxLength int "env-default:\"24\""
		}{
			MinLength: 4,
			MaxLength: 24,
		},
		Emails: struct {
			RequiredOnRegistration       bool "env-default:\"true\""
			AllowMultipleUsersOnOneEmail bool "env-default:\"false\""
		}{
			RequiredOnRegistration:       true,
			AllowMultipleUsersOnOneEmail: false,
		},
		Passwords: struct {
			MinLength int "env-default:\"8\""
			MaxLength int "env-default:\"72\""
		}{
			MinLength: 8,
			MaxLength: 72,
		},
	}
}
