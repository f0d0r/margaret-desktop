package library

import "database/sql"

// publisherRef builds a *PublisherRef from a LEFT JOIN id/name pair,
// or nil when the book has no publisher.
func publisherRef(id sql.NullInt64, name sql.NullString) *PublisherRef {
	if !id.Valid {
		return nil
	}
	return &PublisherRef{ID: id.Int64, Name: name.String}
}

// seriesRef builds a *SeriesRef from a LEFT JOIN id/name pair,
// or nil when the book belongs to no series.
func seriesRef(id sql.NullInt64, name sql.NullString) *SeriesRef {
	if !id.Valid {
		return nil
	}
	return &SeriesRef{ID: id.Int64, Name: name.String}
}
