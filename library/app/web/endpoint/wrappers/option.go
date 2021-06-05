package wrappers

import (
	"github.com/go-kit/kit/endpoint"
)

// Item
// Should be implemented for each endpoint function
// Endpoints use interface to support all kinds of endpoints
type Item func(endpoints interface{}, m endpoint.Middleware)
