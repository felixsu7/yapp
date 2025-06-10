package tests

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
	"yapp/handler"
	"yapp/handler/routes"
	"yapp/store"

	"github.com/gkampitakis/go-snaps/snaps"
	"github.com/yosssi/gohtml"
)

var dbCounter = atomic.Int64{} //nolint:gochecknoglobals

type simpleURLTest struct {
	name string
	page string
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

func helperSnapperMaker(snap *snaps.Config) func(t *testing.T, res *httptest.ResponseRecorder, req *http.Request) {
	return func(t *testing.T, res *httptest.ResponseRecorder, req *http.Request) {
		t.Helper()

		requestString := fmt.Sprintf("%s %s", req.Method, req.URL.String())
		formatted := gohtml.FormatBytes(res.Body.Bytes())

		snap.MatchSnapshot(t, requestString, res.Result().Status, res.Header(), string(formatted))
	}
}

func helperRequesterMaker(t *testing.T, handler http.Handler, method string) func(string, io.Reader) (*httptest.ResponseRecorder, *http.Request) {
	t.Helper()

	return func(url string, body io.Reader) (*httptest.ResponseRecorder, *http.Request) {
		t.Helper()
		res := httptest.NewRecorder()
		req := httptest.NewRequest(method, "http://example.com"+url, body)
		handler.ServeHTTP(res, req)

		return res, req
	}
}

func helperPageComparerMaker(snapper *snaps.Config, router http.Handler) func(string) func(*testing.T) {
	snapshotHTML := helperSnapperMaker(snapper)

	return func(url string) func(t *testing.T) {
		return func(t *testing.T) {
			t.Helper()
			if router == nil {
				router = helperNewRouter(t)
			}
			res := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "http://example.com"+url, nil)

			router.ServeHTTP(res, req)

			snapshotHTML(t, res, req)
		}
	}
}

func helperSnapMaker(name string) *snaps.Config {
	return snaps.WithConfig(snaps.Filename(name), snaps.Ext(".html"), snaps.Dir("./testdata"))
}

func helperConfig() *store.Config {
	dbCounter.Add(1)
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
			Source: "file:test" + strconv.FormatInt(dbCounter.Load(), 10) + ".db?mode=memory&cache=shared&_fk=1",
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
