package tests

import (
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"yapp/handler"
	"yapp/handler/routes"
	"yapp/store"

	"github.com/gkampitakis/go-snaps/snaps"
	_ "github.com/mattn/go-sqlite3"
	"github.com/yosssi/gohtml"
)

type simpleURLTest struct {
	name string
	page string
}

// TestCleanSlate tests against a new application, database has been migrated yet no data, and client has no cookies or any data.
func TestCleanSlate(t *testing.T) {
	t.Parallel()
	router := helperNewRouter(t)
	helperPageComparer := helperPageComparerMaker(t, snaps.WithConfig(snaps.Dir("../testdata"), snaps.Ext(".html")), router)

	maxPostID := strconv.FormatInt(int64(math.MaxInt32)+1, 10)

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

		{"makepost", "/makepost"},
		{"postlist", "/postlist"},

		{"posts with no id", "/post"},
		{"posts with trailing slash", "/post/"},
		{"malformed post id", "/post/abc123"},

		{"post id greater than max int32", "/post/" + maxPostID},
		{"negative post id", "/post/-123"},
		{"zero post id", "/post/0"},
		{"valid but nonexistent post", "/post/123"},
	}

	//nolint:paralleltest
	for _, test := range tests {
		t.Run(test.name, helperPageComparer(test.page))
	}
}

func helperPageComparerMaker(t *testing.T, snapper *snaps.Config, router http.Handler) func(string) func(*testing.T) {
	t.Helper()

	return func(url string) func(t *testing.T) {
		return func(t *testing.T) {
			t.Helper()
			if router == nil {
				router = helperNewRouter(t)
			}
			res := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "http://example.com"+url, nil)
			requestString := fmt.Sprintf("%s %s", req.Method, req.URL.String())

			router.ServeHTTP(res, req)

			formatted := gohtml.FormatBytes(res.Body.Bytes())

			snapper.MatchSnapshot(t, requestString, res.Result().Status, res.Header(), string(formatted))
		}
	}
}

func helperNewRouter(t *testing.T) http.Handler {
	t.Helper()
	config, err := store.LoadConfig("test.config.toml")
	if err != nil {
		panic(err)
	}

	store, err := store.New(config)
	if err != nil {
		panic(err)
	}

	ctx := handler.NewContext(store)

	router := routes.New(ctx)

	return router
}
