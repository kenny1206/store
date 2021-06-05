package kafka

import (
	"context"
	"errors"
	"github.com/golang/mock/gomock"
	"github.com/segmentio/kafka-go"
	"reflect"
	"store/library/app/infrastructure/kafka/mock_kafka"
	"store/library/log"
	"testing"
	"time"
)

func MessageReaderFromTest(t *testing.T) MessageReader {
	ctrl := gomock.NewController(t)
	m := mock_kafka.NewMockMessageReader(ctrl)
	m.EXPECT().Close().Return(nil).AnyTimes()
	m.EXPECT().ReadMessage(gomock.Eq(context.Background())).Return(msg, nil).AnyTimes()
	m.EXPECT().ReadMessage(gomock.Not(context.Background())).DoAndReturn(func(ctx context.Context) (kafka.Message, error) {
		time.Sleep(time.Second * 2)
		return msg, errors.New("timeout")
	}).AnyTimes()
	return m
}

func Test_consumer_Pop(t *testing.T) {
	m := MessageReaderFromTest(t)
	type fields struct {
		client *client
		log    *log.Logger
		r      MessageReader
	}
	type args struct {
		key     string
		value   interface{}
		timeout time.Duration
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
				r:      m,
			},
			args: args{
				key:     "",
				value:   &msg,
				timeout: 0,
			},
		},
		{
			name: "timeout",
			fields: fields{
				client: defaultClient,
				log:    l,
				r:      m,
			},
			args: args{
				key:     "",
				value:   &value,
				timeout: time.Second,
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &consumer{
				client: tt.fields.client,
				log:    tt.fields.log,
				r:      tt.fields.r,
			}
			if err := c.Pop(tt.args.key, tt.args.value, tt.args.timeout); (err != nil) != tt.wantErr {
				t.Errorf("Pop() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_consumer_Consume(t *testing.T) {
	m := MessageReaderFromTest(t)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()
	type fields struct {
		client *client
		log    *log.Logger
		r      MessageReader
	}
	type args struct {
		context context.Context
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    kafka.Message
		wantErr bool
	}{
		{
			name: "block",
			fields: fields{
				client: defaultClient,
				log:    l,
				r:      m,
			},
			args: args{context: context.Background()},
			want: msg,
		},
		{
			name: "timeout",
			fields: fields{
				client: defaultClient,
				log:    l,
				r:      m,
			},
			args:    args{context: ctx},
			want:    msg,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &consumer{
				client: tt.fields.client,
				log:    tt.fields.log,
				r:      tt.fields.r,
			}
			got, err := c.Consume(tt.args.context)
			if (err != nil) != tt.wantErr {
				t.Errorf("Consume() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Consume() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_consumer_Close(t *testing.T) {
	m := MessageReaderFromTest(t)
	type fields struct {
		client *client
		log    *log.Logger
		r      MessageReader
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
				r:      m,
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &consumer{
				client: tt.fields.client,
				log:    tt.fields.log,
				r:      tt.fields.r,
			}
			if err := c.Close(); (err != nil) != tt.wantErr {
				t.Errorf("Close() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestNewConsumer(t *testing.T) {
	rc := kafka.ReaderConfig{
		Brokers: []string{"127.0.0.1:9092"},
		Topic:   "test",
	}
	type args struct {
		c Config
	}
	tests := []struct {
		name    string
		args    args
		want    *consumer
		wantErr bool
	}{
		{
			name: "Success",
			args: args{c: Config{
				Log: l,
				RC:  &rc,
				PC:  nil,
			}},
			want: &consumer{
				client: defaultClient,
				log:    l,
				r:      kafka.NewReader(rc),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewConsumer(tt.args.c)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewConsumer() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got == nil || !reflect.DeepEqual(got.log, tt.want.log) || !reflect.DeepEqual(got.client, tt.want.client) {
				t.Errorf("NewConsumer() got = %v, want %v", got, tt.want)
			}
		})
	}
}
