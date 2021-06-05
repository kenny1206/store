package primitive

import "context"

// Pagination for request
// 分页
type Pagination struct {
	PageSize int32 `json:"page_size"`
	Page     int32 `json:"page"`
}

type mdPaginationKey struct {
}

func FromContext(ctx context.Context) (*Pagination, bool) {
	p, ok := ctx.Value(mdPaginationKey{}).(*Pagination)
	return p, ok
}

func NewContext(ctx context.Context, p *Pagination) context.Context {
	return context.WithValue(ctx, mdPaginationKey{}, p)
}
