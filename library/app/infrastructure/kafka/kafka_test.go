package kafka

import (
	"encoding/json"
	"github.com/segmentio/kafka-go"
	"os"
	"store/library/log"
	"testing"
	"time"
)

var (
	l     *log.Logger
	msg   kafka.Message
	value struct{}
)

func TestMain(m *testing.M) {
	l, _ = log.New(true)
	v, _ := json.Marshal(value)
	msg = kafka.Message{
		Topic:         "",
		Partition:     0,
		Offset:        0,
		HighWaterMark: 0,
		Key:           nil,
		Value:         v,
		Headers:       nil,
		Time:          time.Time{},
	}
	os.Exit(m.Run())
}

func Test_client_Pop(t *testing.T) {
	type args struct {
		key     string
		value   interface{}
		timeout time.Duration
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			name: "success",
			args: args{
				key:     "",
				value:   nil,
				timeout: 0,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &client{}
			if err := c.Pop(tt.args.key, tt.args.value, tt.args.timeout); (err != nil) != tt.wantErr {
				t.Errorf("Pop() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_client_Push(t *testing.T) {
	type args struct {
		key   string
		value interface{}
	}
	tests := []struct {
		name    string
		args    args
		want    int64
		wantErr bool
	}{
		{
			name: "success",
			args: args{
				key:   "",
				value: nil,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &client{}
			got, err := c.Push(tt.args.key, tt.args.value)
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
