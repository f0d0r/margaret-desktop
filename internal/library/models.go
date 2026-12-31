package library

type BookListItem struct {
	ID         int64    `json:"id"`
	Title      string   `json:"title"`
	Authors    string   `json:"authors"`
	Bookmarked bool     `json:"bookmarked"`
	Rating     *float64 `json:"rating"`
	CoverURL   *string  `json:"coverUrl"`
}
