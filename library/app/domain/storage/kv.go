package storage

import (
	"context"
)

type Stringer interface {
	String() string
}

type KV interface {
	// Put
	// val type must be string or Stringer
	Put(ctx context.Context, key string, val interface{}) error

	Get(ctx context.Context, key string) (string, error)

	Delete(ctx context.Context, key string) error
}
