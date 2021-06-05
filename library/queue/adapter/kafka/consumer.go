package kafka

import (
	"context"
	"encoding/json"
	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
	"time"
	"store/library/log"
)

type MessageReader interface {
	Close() error
	ReadMessage(ctx context.Context) (kafka.Message, error)
}

type consumer struct {
	*client
	log *log.Logger
	r   MessageReader
}

// NewConsumer create a kafka.consumer
//
// c.RC must not nil
func NewConsumer(c Config) (*consumer, error) {
	consumer := &consumer{
		client: defaultClient,
		r:      kafka.NewReader(*c.RC),
		log:    c.Log,
	}

	return consumer, nil
}

// Pop implements queue.Queue as a consumer
//
// overwrite Pop of defaultClient
func (c *consumer) Pop(key string, value interface{}, timeout time.Duration) error {
	var ctx context.Context
	var cancel func()

	if timeout != 0 {
		ctx, cancel = context.WithTimeout(context.Background(), timeout)
		defer cancel()
	} else {
		ctx = context.Background()
	}

	m, err := c.Consume(ctx)
	if err != nil {
		return err
	}
	return json.Unmarshal(m.Value, value)
}

// Consume used to consume message as a kafka client
func (c *consumer) Consume(context context.Context) (kafka.Message, error) {
	msg, err := c.r.ReadMessage(context)
	str := "consume message from kafka"
	if err != nil {
		c.log.Error(str, zap.Error(err))
	} else {
		c.log.Debug(str, zap.Any("message", msg))
	}
	return msg, err
}

func (c *consumer) Close() error {
	return c.r.Close()
}
