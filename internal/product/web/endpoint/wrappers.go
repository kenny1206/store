package endpoint

import (
	"store/library/app/web/endpoint/wrappers"
)

func (e *Endpoints) InitWrappers() *wrappers.Wrappers {
	w := wrappers.New(e)
	return w
}
