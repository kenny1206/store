package wrappers

import (
	"github.com/go-kit/kit/endpoint"
	"reflect"
)

type EndpointItem func(m endpoint.Middleware)

type Wrappers struct {
	items map[string]EndpointItem
}

// New
// endpoints use interface to support all kinds of endpoints
func New(endpoints interface{}) *Wrappers {
	w := &Wrappers{
		items: make(map[string]EndpointItem),
	}
	s := reflect.ValueOf(endpoints).Elem()
	t := s.Type()
	for i := 0; i < s.NumField(); i++ {
		f := s.Field(i)
		n := t.Field(i).Name
		w.Register(n, func(m endpoint.Middleware) {
			wf := m(f.Interface().(endpoint.Endpoint))
			f.Set(reflect.ValueOf(wf))
		})
	}
	return w
}

// Register
// There is no lock for thread safe, please don't Register concurrently
func (w *Wrappers) Register(s string, ei EndpointItem) {
	w.items[s] = ei
}
