package domain

import (
	"fmt"

	errs "github.com/markgredasov/viewcode-platform/errors"
)

const (
	DefaultPageToken = 1
	DefaultPageSize  = 20
	MaxPageSize      = 30
)

type Pagination struct {
	Page       uint64
	PageSize   uint64
	Total      uint64
	TotalPages uint64
}

func NewPagination(page, size uint64) Pagination {
	if size > MaxPageSize {
		size = MaxPageSize
	}

	return Pagination{
		Page:       page,
		PageSize:   size,
		Total:      0,
		TotalPages: 0,
	}
}

func (p *Pagination) GetOffsetLimit() (uint64, uint64, error) {
	if p.Page == 0 || p.PageSize == 0 {
		msg := fmt.Sprintf("invalid page=%d page_size=%d to get offset, limit", p.Page, p.PageSize)
		return 0, 0, errs.Validation(msg)
	}
	offset := (p.Page - 1) * p.PageSize
	return offset, p.PageSize, nil
}

func (p *Pagination) ParseCount(count uint64) {
	p.Total = count
	if p.PageSize == 0 {
		p.TotalPages = 0
		return
	}
	p.TotalPages = (count + p.PageSize - 1) / p.PageSize
}
