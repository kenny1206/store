package wrappers

import (
	"github.com/go-kit/kit/endpoint"
)

func (w *Wrappers) Wrap(es []string, ms ...endpoint.Middleware) {
	var o endpoint.Middleware
	var others []endpoint.Middleware
	if len(ms) < 0 {
		return
	} else if len(ms) == 1 {
		o = ms[0]
	} else {
		o = ms[0]
		others = ms[1:]
	}
	c := endpoint.Chain(o, others...)
	for _, ep := range es {
		wi, ok := w.items[ep]
		if ok {
			wi(w.endpoints, c)
		}
	}
}

func (w *Wrappers) WrapAll(ms ...endpoint.Middleware) {
	w.WrapAllExcept(nil, ms...)
}

func (w *Wrappers) WrapAllExcept(ex []string, ms ...endpoint.Middleware) {
	m := make(map[string]bool)
	for _, ep := range ex {
		m[ep] = true
	}
	var es []string
	for k := range w.items {
		if !m[k] {
			es = append(es, k)

		}
	}
	w.Wrap(es, ms...)
}
