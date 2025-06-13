package tests

import (
	"net/http"
	"regexp"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"yapp/handler"
	"yapp/handler/routes"
	"yapp/store"

	"github.com/gkampitakis/go-snaps/snaps"
)

//nolint:gochecknoglobals
var (
	dbCounter       = atomic.Int64{}
	testExpiresTime = time.UnixMilli(1562458592000) //nolint:mnd

	datetimeRegex = regexp.MustCompile(`[0-9]+-[0-9]+-[0-9]+ [0-9]+:[0-9]+:[0-9]+`) // Silly, but it works, at least for now.
)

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
