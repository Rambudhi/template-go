package utils

import (
	"math/rand"
	"time"

	"github.com/oklog/ulid"
)

const letterBytes = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// GenerateRandomString generates a random string of given length
func GenerateRandomString(length int) string {
	b := make([]byte, length)
	for i := range b {
		b[i] = letterBytes[rand.Intn(len(letterBytes))]
	}
	return string(b)
}

func GenerateRandNumber() int {
	rand.NewSource(time.Now().UnixNano())
	numRange := 10000000
	return numRange + rand.Intn(numRange-1)
}

func GenerateThreadID() string {
	t := time.Now()
	entropy := rand.New(rand.NewSource(t.UnixNano()))
	uniqueID := ulid.MustNew(ulid.Timestamp(t), entropy)
	return uniqueID.String()
}
