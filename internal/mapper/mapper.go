// Package mapper holds shared row-to-value conversion helpers used when
// mapping sqlc query results into DTOs. Domain-specific mappers live in
// the owning package (e.g. library/mapper.go); this package only knows
// about database/sql null types.
package mapper

import "database/sql"

// String returns a pointer to v.String, or nil when v is NULL.
func String(v sql.NullString) *string {
	if !v.Valid {
		return nil
	}
	s := v.String
	return &s
}

// Float64 returns a pointer to v.Float64, or nil when v is NULL.
func Float64(v sql.NullFloat64) *float64 {
	if !v.Valid {
		return nil
	}
	f := v.Float64
	return &f
}

// Int64 returns a pointer to v.Int64, or nil when v is NULL.
func Int64(v sql.NullInt64) *int64 {
	if !v.Valid {
		return nil
	}
	i := v.Int64
	return &i
}
