package storage

import (
	"crypto/rand"
	"encoding/hex"
)

func newToken() string {
	buf := make([]byte, 32)
	_, err := rand.Read(buf)
	if err != nil {
		panic(err)
	}

	return hex.EncodeToString(buf)
}
