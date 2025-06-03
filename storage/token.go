package storage

import (
	"crypto/rand"
)

func newToken() string {
	return rand.Text() + rand.Text()
}
