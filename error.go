package main

import (
	"log"
	"net/http"
)

func internalServerError(w http.ResponseWriter, err error) {
	log.Println(err)
	http.Error(w, "internal server error", http.StatusInternalServerError)
}
