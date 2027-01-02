package library

import "github.com/f0d0r/margaret-desktop/internal/database"

type BookListItem struct {
	ID         int64    `json:"id"`
	Title      string   `json:"title"`
	Authors    []string `json:"authors"`
	Bookmarked bool     `json:"bookmarked"`
	Rating     *float64 `json:"rating"`
	CoverURL   *string  `json:"coverUrl"`
}

// AuthorRef identifies an author for the details view and the future editor.
type AuthorRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// PublisherRef identifies the publisher of a book.
type PublisherRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// SeriesRef identifies the series a book belongs to.
type SeriesRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// TagRef identifies a tag assigned to a book.
type TagRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// BookIdentifierRef is a typed external identifier of a book
// (scheme is a normalized lowercase key, e.g. "calibre", "isbn").
type BookIdentifierRef struct {
	ID     int64  `json:"id"`
	Scheme string `json:"scheme"`
	Value  string `json:"value"`
}

// BookFileRef is a single downloadable file (one format) of a book.
type BookFileRef struct {
	ID       int64  `json:"id"`
	Format   string `json:"format"`
	FileName string `json:"fileName"`
	Size     int64  `json:"size"`
}

// BookDetails carries everything the inspector (and later the metadata
// editor) needs about a book. Relational fields keep their IDs so the
// editor can modify them; nullable fields are nil when unset. Slice
// fields are non-nil (JSON []) when the book has no such entries.
type BookDetails struct {
	ID             int64               `json:"id"`
	Title          string              `json:"title"`
	Authors        []AuthorRef         `json:"authors"`
	Description    *string             `json:"description"`
	Publisher      *PublisherRef       `json:"publisher"`
	Series         *SeriesRef          `json:"series"`
	SeriesPosition *string             `json:"seriesPosition"`
	PublishedDate  *string             `json:"publishedDate"`
	Languages      []string            `json:"languages"`
	Tags           []TagRef            `json:"tags"`
	Identifiers    []BookIdentifierRef `json:"identifiers"`
	Rating         *float64            `json:"rating"`
	Bookmarked     bool                `json:"bookmarked"`
	CoverURL       *string             `json:"coverUrl"`
	Files          []BookFileRef       `json:"files"`
	CreatedAt      string              `json:"createdAt"`
}

type LibraryPageParams struct {
	database.PageParams
	ShelfID int64 `json:"shelfId"`
}
