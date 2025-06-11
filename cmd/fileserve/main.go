package main

import (
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
)

//nolint:gochecknoglobals
var (
	addr = flag.String("addr", ":8282", "the address to listen on")
	name = flag.String("file", "./.tmp/cover.html", "the coverage file")
)

func main() {
	flag.Parse()

	file, err := os.Open(*name)
	if err != nil {
		panic(err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			panic(err)
		}
	}()

	stat, err := file.Stat()
	if err != nil {
		panic(err)
	}

	filename := stat.Name()
	modtime := stat.ModTime()

	log.Println("serving", filename, "and listening on", *addr)
	err = http.ListenAndServe(*addr, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { //nolint:gosec
		http.ServeContent(w, r, filename, modtime, file)
	}))
	if !errors.Is(err, http.ErrServerClosed) {
		panic(err)
	}
}
