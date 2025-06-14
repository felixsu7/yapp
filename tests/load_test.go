package tests

import (
	"database/sql"
	"strings"
	"testing"
	"time"
	"yapp/handler"
	"yapp/handler/routes"
	"yapp/models/factory"
	"yapp/store"

	"github.com/jaswdr/faker/v2"
)

const testSeed = 1234567890

func TestLoad(t *testing.T) {
	snapshotHTML := helperSnapConfig("load")
	cfg := helperConfig()
	// cfg.Database.Source = "file:yapp.db?cache=shared&_fk=1"

	s, err := store.New(cfg)
	if err != nil {
		panic(err)
	}

	ctx := handler.NewContext(s)

	router := routes.New(ctx)

	testFaker := faker.NewWithSeedInt64(testSeed)
	tf := &testFaker

	f := factory.New()
	userT := f.NewUser(t.Context(),
		factory.UserMods.UsernameFunc(func() string {
			return strings.ReplaceAll(tf.Person().Name(), " ", "")
		}),
		factory.UserMods.EmailFunc(func() sql.Null[string] {
			return sql.Null[string]{V: tf.Internet().Email(), Valid: true}
		}),
		factory.UserMods.DisplayNameFunc(func() sql.Null[string] {
			return sql.Null[string]{V: tf.Person().Name(), Valid: true}
		}),
		factory.UserMods.PasswordHash([]byte("password123")),
		factory.UserMods.CreatedAtFunc(func() time.Time {
			return tf.Time().Time(testExpiresTime)
		}),
		factory.UserMods.LastSeenFunc(time.Now),
	)

	users, err := userT.CreateMany(t.Context(), s, 20)
	if err != nil {
		panic(err)
	}

	for range 5 {
		for _, user := range users {
			_, err := s.NewPost(t.Context(), user, store.PostForm{
				Content: []byte(tf.Lorem().Paragraph(1)),
			})
			if err != nil {
				panic(err)
			}
		}
	}

	tests := []simpleURLTest{
		{page: "/postlist"},
		{page: "/postlist/"},
		{page: "/postlist/0"},
		{page: "/postlist/-1"},
		{page: "/postlist/abc"},
		{page: "/postlist/1"},
		{page: "/postlist/2"},
		{page: "/postlist/3"},
		{page: "/postlist/4"},
		{page: "/postlist/5"},
		{page: "/postlist/6"},
		{page: "/postlist/7"},
		{page: "/postlist/8"},
		{page: "/postlist/9"},
		{page: "/postlist/10"},
	}

	for _, test := range tests {
		test.do(t, snapshotHTML, router)
	}
}
