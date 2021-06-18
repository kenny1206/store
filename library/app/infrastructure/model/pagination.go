package model

// Pagination
// 分页
type Pagination struct {
	PageSize int32 `json:"page_size"`
	Page     int32 `json:"page"`
}

// Fix
// 修正分页的参数
func (p *Pagination) Fix() {
	if p.PageSize == 0 {
		p.PageSize = 10
	}
	if p.Page == 0 {
		p.Page = 1
	}
}

func (p *Pagination) Offset() int32 {
	p.Fix()
	return (p.Page - 1) * p.PageSize
}

