package kafka

import (
	"context"
	"encoding/json"
	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
	"store/library/log"
)

type MessageWriter interface {
	Close() error
	WriteMessages(ctx context.Context, msgs ...kafka.Message) error
}

type producer struct {
	*client
	log *log.Logger
	w   MessageWriter
}

type ProducerConfig struct {
	Addr  []string
	Topic string
}

// NewProducer create a kafka.producer
//
// c.PC must not nil
func NewProducer(c Config) (*producer, error) {
	w := &kafka.Writer{
		Addr:     kafka.TCP(c.PC.Addr...),
		Topic:    c.PC.Topic,
		Balancer: &kafka.LeastBytes{},
	}
	p := &producer{
		client: defaultClient,
		log:    c.Log,
		w:      w,
	}
	return p, nil
}

// Push implements queue.Queue as a producer
//
// overwrite Push of defaultClient
func (p *producer) Push(k string, v interface{}) (int64, error) {
	val, _ := json.Marshal(v)
	msg := kafka.Message{
		Value: val,
	}
	err := p.Produce(context.Background(), msg)
	return 0, err
}

// Produce used to produce message as a kafka client
func (p *producer) Produce(context context.Context, messages ...kafka.Message) error {
	err := p.w.WriteMessages(context, messages...)
	str := "produce message to kafka"
	if err != nil {
		p.log.Error(str, zap.Error(err))
	} else {
		p.log.Debug(str, zap.Any("messages", messages))
	}
	return err
}

func (p *producer) Close() error {
	return p.w.Close()
}
