package kafka

import (
	"github.com/segmentio/kafka-go"
	"store/library/log"
	"time"
)

type Config struct {
	Log *log.Logger
	RC  *kafka.ReaderConfig
	PC  *ProducerConfig
}

// client default implements queue.Queue
type client struct {
}

// defaultClient
//
// nothing to do by default
var defaultClient = &client{}

func (c *client) Push(key string, value interface{}) (int64, error) {
	return 0, nil
}

func (c *client) Pop(key string, value interface{}, timeout time.Duration) error {
	return nil
}
