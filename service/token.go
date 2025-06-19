package service

import (
	"crypto/rand"
	"encoding/hex"
)

const tokenSize = 256 / 8

func newToken() string {
	buf := make([]byte, tokenSize)
	_, err := rand.Read(buf)
	if err != nil {
		panic(err)
	}

	return hex.EncodeToString(buf)
}
