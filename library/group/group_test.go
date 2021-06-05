package group

import (
	"errors"
	"log"
	"os"
	"sync"
	"testing"
	"time"
)

var g *group
var js []Job

func TestMain(m *testing.M) {
	g = &group{
		js:  make(chan Job),
		wg:  &sync.WaitGroup{},
		m:   &sync.Mutex{},
		c:   &sync.Cond{L: &sync.Mutex{}},
		err: nil,
	}
	j1 := NewQuickJob(func() error {
		time.Sleep(time.Second * 2)
		log.Println("run job 1")
		return nil
	}, func(err error) {
		time.Sleep(time.Second * 2)
		log.Println(time.Now().Format(time.RFC3339), "Job 1 interrupted")
	})

	j2 := NewQuickJob(func() error {
		time.Sleep(time.Second * 3)
		log.Println("run job 2 with error")
		return errors.New("job 2 occurs error")
	}, func(err error) {
		time.Sleep(time.Second * 3)
		log.Println(time.Now().Format(time.RFC3339), "Job 2 interrupted", err)
	})

	j3 := NewQuickJob(func() error {
		time.Sleep(time.Second * 4)
		log.Println("run job 3")
		return nil
	}, func(err error) {
		time.Sleep(time.Second * 4)
		log.Println(time.Now().Format(time.RFC3339), "Job 3 interrupted", err)
	})
	js = append(js, j1, j2, j3)
	code := m.Run()
	//time.Sleep(time.Second * 5)
	os.Exit(code)
}

func TestNew(t *testing.T) {
	type args struct {
		ws []Job
	}
	tests := []struct {
		name string
		args args
		want *group
	}{
		{
			name: "success",
			args: args{ws: nil},
			want: g,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := New(tt.args.ws...); got == nil {
				t.Errorf("New() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_group_Add(t *testing.T) {
	type args struct {
		js []Job
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			name: "success",
			args: args{
				js: js,
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := g.Add(tt.args.js...); (err != nil) != tt.wantErr {
				t.Errorf("Add() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_group_Run(t *testing.T) {
	tests := []struct {
		name    string
		wantErr bool
	}{
		{
			name:    "success",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := g.Run(); (err != nil) != tt.wantErr {
				t.Errorf("Run() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_group_Close(t *testing.T) {
	type args struct {
		err error
	}
	tests := []struct {
		name string
		args args
	}{
		{
			name: "success",
			args: args{err: nil},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			time.Sleep(time.Second * 5)
			g.Close(tt.args.err)
		})
	}
}
