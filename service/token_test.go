package service

import (
	"strings"
	"testing"
)

const hexOnly = "0123456789abcdef"

func TestNewToken(t *testing.T) {
	for range 10 {
		token := newToken()

		t.Run("length", func(t *testing.T) {
			if len(token) != 64 {
				t.FailNow()
			}
		})

		t.Run("hex", func(t *testing.T) {
			for _, char := range token {
				if !strings.ContainsRune(hexOnly, char) {
					t.FailNow()
				}
			}
		})
	}
}
