package storage

import (
	"strings"
	"testing"
)

const hexOnly = "0123456789abcdef"

func TestNewToken(t *testing.T) {
	t.Parallel()
	for range 10 {
		token := newToken()

		t.Run("length", func(t *testing.T) {
			t.Parallel()
			if len(token) != 64 {
				t.FailNow()
			}
		})

		t.Run("hex", func(t *testing.T) {
			t.Parallel()
			for _, char := range token {
				if !strings.ContainsRune(hexOnly, char) {
					t.FailNow()
				}
			}
		})
	}
}
