package wrappers

type Wrappers struct {
	// endpoints use interface to support all kinds of endpoints
	endpoints interface{}
	items     map[string]Item
}

// New
// endpoints use interface to support all kinds of endpoints
func New(endpoints interface{}) *Wrappers {
	return &Wrappers{
		endpoints: endpoints,
		items:     make(map[string]Item),
	}
}

// Register
// There is no lock for thread safe, please don't Register concurrently
func (w *Wrappers) Register(s string, ew Item) {
	w.items[s] = ew
}
