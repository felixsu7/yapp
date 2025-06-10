package tests

import (
	"math"
	"net/http"
	"strconv"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

type simpleURLTest struct {
	name string
	page string
}

// TestCleanSlate tests against a new application, database has been migrated yet no data, and client has no cookies or any data.
func TestCleanSlate(t *testing.T) {
	router := helperNewRouter(t)
	snapshotHTML := helperSnapshotMaker(helperSnapConfig("clean_slate"))
	get := helperRequesterMaker(t, router, http.MethodGet, nil)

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

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			res, req := get(test.page, nil, nil)
			snapshotHTML(t, res, req)
		})
	}
}
