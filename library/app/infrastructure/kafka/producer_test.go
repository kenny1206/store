package kafka

import (
	"context"
	"errors"
	"github.com/golang/mock/gomock"
	"github.com/segmentio/kafka-go"
	"reflect"
	"store/library/log"
	"store/library/app/infrastructure/kafka/mock_kafka"
	"testing"
	"time"
)

func MessageWriterFromTest(t *testing.T) MessageWriter {
	ctrl := gomock.NewController(t)
	m := mock_kafka.NewMockMessageWriter(ctrl)
	m.EXPECT().Close().Return(nil).AnyTimes()
	m.EXPECT().WriteMessages(gomock.Eq(context.Background()), gomock.Eq(msg)).Return(nil).AnyTimes()
	m.EXPECT().WriteMessages(gomock.Not(context.Background()), gomock.Any()).DoAndReturn(func(ctx context.Context, arg1 interface{}) error {
		time.Sleep(time.Second * 2)
		return errors.New("timeout")
	}).AnyTimes()
	return m
}

func Test_producer_Push(t *testing.T) {
	w := MessageWriterFromTest(t)
	type fields struct {
		client *client
		log    *log.Logger
		w      MessageWriter
	}
	type args struct {
		k string
		v interface{}
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    int64
		wantErr bool
	}{
		{
			name: "block",
			fields: fields{
				client: defaultClient,
				log:    l,
				w:      w,
			},
			args: args{
				k: "",
				v: value,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &producer{
				client: tt.fields.client,
				log:    tt.fields.log,
				w:      tt.fields.w,
			}
			got, err := p.Push(tt.args.k, tt.args.v)
			if (err != nil) != tt.wantErr {
				t.Errorf("Push() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("Push() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_producer_Produce(t *testing.T) {
	w := MessageWriterFromTest(t)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()
	type fields struct {
		client *client
		log    *log.Logger
		w      MessageWriter
	}
	type args struct {
		context  context.Context
		messages []kafka.Message
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr bool
	}{
		{
			name: "block",
			fields: fields{
				client: defaultClient,
				log:    l,
				w:      w,
			},
			args: args{
				context:  context.Background(),
				messages: []kafka.Message{msg},
			},
		},
		{
			name: "timeout",
			fields: fields{
				client: defaultClient,
				log:    l,
				w:      w,
			},
			args: args{
				context:  ctx,
				messages: []kafka.Message{msg},
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &producer{
				client: tt.fields.client,
				log:    tt.fields.log,
				w:      tt.fields.w,
			}
			if err := p.Produce(tt.args.context, tt.args.messages...); (err != nil) != tt.wantErr {
				t.Errorf("Produce() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_producer_Close(t *testing.T) {
	m := MessageWriterFromTest(t)
	type fields struct {
		client *client
		log    *log.Logger
		w      MessageWriter
	}
	tests := []struct {
		name    string
		fields  fields
		wantErr bool
	}{
		{
			name: "success",
			fields: fields{
				client: defaultClient,
				log:    l,
				w:      m,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &producer{
				client: tt.fields.client,
				log:    tt.fields.log,
				w:      tt.fields.w,
			}
			if err := p.Close(); (err != nil) != tt.wantErr {
				t.Errorf("Close() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestNewProducer(t *testing.T) {
	pc := ProducerConfig{
		Addr:  nil,
		Topic: "",
	}
	type args struct {
		c Config
	}
	tests := []struct {
		name    string
		args    args
		want    *producer
		wantErr bool
	}{
		{
			name: "success",
			args: args{Config{
				Log: l,
				RC:  nil,
				PC:  &pc,
			}},
			want: &producer{
				client: defaultClient,
				log:    l,
				w: &kafka.Writer{
					Addr:  kafka.TCP(pc.Addr...),
					Topic: pc.Topic,
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewProducer(tt.args.c)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewProducer() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got == nil || !reflect.DeepEqual(got.log, tt.want.log) || !reflect.DeepEqual(got.client, tt.want.client) {
				t.Errorf("NewProducer() got = %v, want %v", got, tt.want)
			}
		})
	}
}
