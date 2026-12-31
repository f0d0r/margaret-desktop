package database

type Page[T any] struct {
	Items []T   `json:"items"`
	Total int64 `json:"total"`
}

type PageParams struct {
	Query  string `json:"query"`
	Sort   string `json:"sort"`
	Limit  int    `json:"limit"`
	Offset int    `json:"offset"`
}
