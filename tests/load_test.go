package tests

import (
	"net/http"
	"testing"

	"yapp/handler"
	"yapp/service"
	"yapp/service/datalayer"

	"github.com/jaswdr/faker/v2"
)

const testSeed = 123456789

func TestLoad(t *testing.T) {
	snapshotHTML := helperSnapConfig("load")

	cfg := helperConfig()
	// cfg.Database.Source = "file:yapp.db?cache=shared&_fk=1"
	//
	// db, err := sql.Open(cfg.Database.Driver, cfg.Database.Source)
	// if err != nil {
	// 	panic(err)
	// }
	//
	// times, err := migrate.Exec(db, cfg.Database.Driver, yapp.Migrations(), migrate.Up)
	// if err != nil {
	// 	panic(err)
	// }
	//
	// slog.Info("Applied migrations!", slog.Int("migrations", times))
	// if err := db.Ping(); err != nil {
	// 	panic(err)
	// }

	userDatalayer := datalayer.NewInMemUserDataLayer()

	services := &service.Services{
		User:    service.NewUserService(userDatalayer, cfg),
		Session: service.NewSessionService(datalayer.NewInMemSessionDataLayer(), cfg),
		Post:    service.NewPostService(datalayer.NewInMemPostDataLayer(), cfg),
		Board:   service.NewBoardService(datalayer.NewInMemBoardDataLayer(), cfg),
		Config:  cfg,
	}

	mux := http.NewServeMux()
	handler.Install(mux, services)

	testFaker := faker.NewWithSeedInt64(testSeed)
	tf := &testFaker

	users := make([]*service.User, 20)

	for i := range users {
		person := tf.Person()
		register := &service.CreateUserParams{
			Username:     person.FirstName(),
			EmailAddress: tf.Internet().Email(),
			DisplayName:  person.Name(),
		}

		user, err := userDatalayer.Create(t.Context(), register)
		if err != nil {
			panic(err)
		}

		users[i] = user
	}

	for range 5 {
		for _, user := range users {
			_, err := services.Post.NewPost(t.Context(), user, &service.CreatePostParams{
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
		test.do(t, snapshotHTML, mux)
	}
}
