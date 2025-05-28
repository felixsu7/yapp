package main

import (
	"errors"
	"io/fs"
	"log/slog"
	"os"

	_ "github.com/mattn/go-sqlite3"
	"yapp/config"
	"yapp/server"
)

func main() {
	cfg, err := config.Load()
	must(err)

	ensureDirectories("data")

	server, err := server.New(cfg)
	must(err)

	slog.SetDefault(server.Log)

	err = server.Run()
	must(err)
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func ensureDirectories(dirs ...string) {
	for _, dir := range dirs {
		if err := os.Mkdir(dir, 0o750); err != nil && !errors.Is(err, fs.ErrExist) {
			panic(err)
		}
	}
}
