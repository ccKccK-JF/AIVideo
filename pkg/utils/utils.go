package utils

import (
	"context"
	"math/rand"
	"time"

	"github.com/google/uuid"
)

func init() {
	rand.Seed(time.Now().UnixNano())
}

func GenTraceID() string {
	return uuid.New().String()
}

func ContextWithTraceID() context.Context {
	return context.WithValue(context.Background(), "trace_id", GenTraceID())
}

func RandomString(n int) string {
	letterRunes := []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")
	b := make([]rune, n)
	for i := range b {
		b[i] = letterRunes[rand.Intn(len(letterRunes))]
	}
	return string(b)
}

func MustRecover() {
	if err := recover(); err != nil {
	}
}
