package dtos

// PaginationRequest is a struct for pagination request. It contains the page number and the page size. Page number starts from 1.
type PaginationRequest struct {
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
}

type Pagination struct {
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
	Total    int64 `json:"total"`
}

type DataResponse[T any] struct {
	Data       []T         `json:"data"`
	Pagination *Pagination `json:"pagination"`
}

type SearchRequest struct {
	PaginationRequest
	Filter  *FilterGroup `json:"filter,omitempty"`
	Sort    *SortFields  `json:"sort,omitempty"`
	Include []string     `json:"include,omitempty"`
}
