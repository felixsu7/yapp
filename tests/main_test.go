package tests

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"yapp/handler"
	"yapp/handler/routes"
	"yapp/store"

	"github.com/gkampitakis/go-snaps/snaps"
	_ "github.com/mattn/go-sqlite3"
)

var s = snaps.WithConfig(snaps.Dir("../testdata"))

func HelperNewRouter(t testing.TB) http.Handler {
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

func Test(t *testing.T) {
	router := HelperNewRouter(t)

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "http://example.com/home", nil)

	router.ServeHTTP(w, r)

	body, err := io.ReadAll(w.Body)
	if err != nil {
		panic(err)
	}

	s.MatchSnapshot(t, w.Result().Status, w.Header(), string(body))
}
