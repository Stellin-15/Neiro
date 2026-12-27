// Package redisx opens Redis clients. It is named so that it does not clash
// with the go-redis package, which is also called redis.
package redisx

import (
	"errors"

	"github.com/redis/go-redis/v9"
)

// NewClient makes a client with its own connection pool. It connects when first
// used.
func NewClient(url string) (*redis.Client, error) {
	options, err := redis.ParseURL(url)
	if err != nil {
		return nil, errors.New("parse redis url: not a valid Redis URL")
	}
	return redis.NewClient(options), nil
}
