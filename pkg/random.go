package pkg

import (
	"math/rand"
	"time"
)

func RandomString(length int) string {
	seededRand := rand.New(rand.NewSource(time.Now().UnixNano()))
	b := make([]byte, length)
	for i := range b {
		b[i] = CHARSET_ALPHA_NUMERIC[seededRand.Intn(len(CHARSET_ALPHA_NUMERIC))]
	}
	return string(b)
}
