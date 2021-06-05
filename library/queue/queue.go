package queue

import (
	"time"
)

type Queue interface {
	Push(key string, value interface{}) (int64, error)
	Pop(key string, value interface{}, timeout time.Duration) error
}
