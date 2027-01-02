package mapper

import (
	"database/sql"
	"testing"
)

func TestString(t *testing.T) {
	if got := String(sql.NullString{}); got != nil {
		t.Fatalf("String(NULL) = %v, want nil", *got)
	}
	got := String(sql.NullString{String: "abc", Valid: true})
	if got == nil || *got != "abc" {
		t.Fatalf("String(abc) = %v, want pointer to abc", got)
	}
	// Empty but valid string must stay a non-nil pointer to "".
	got = String(sql.NullString{String: "", Valid: true})
	if got == nil || *got != "" {
		t.Fatalf("String(empty valid) = %v, want pointer to empty string", got)
	}
}

func TestFloat64(t *testing.T) {
	if got := Float64(sql.NullFloat64{}); got != nil {
		t.Fatalf("Float64(NULL) = %v, want nil", *got)
	}
	got := Float64(sql.NullFloat64{Float64: 4.5, Valid: true})
	if got == nil || *got != 4.5 {
		t.Fatalf("Float64(4.5) = %v, want pointer to 4.5", got)
	}
	got = Float64(sql.NullFloat64{Float64: 0, Valid: true})
	if got == nil || *got != 0 {
		t.Fatalf("Float64(0 valid) = %v, want pointer to 0", got)
	}
}

func TestInt64(t *testing.T) {
	if got := Int64(sql.NullInt64{}); got != nil {
		t.Fatalf("Int64(NULL) = %v, want nil", *got)
	}
	got := Int64(sql.NullInt64{Int64: 42, Valid: true})
	if got == nil || *got != 42 {
		t.Fatalf("Int64(42) = %v, want pointer to 42", got)
	}
	got = Int64(sql.NullInt64{Int64: 0, Valid: true})
	if got == nil || *got != 0 {
		t.Fatalf("Int64(0 valid) = %v, want pointer to 0", got)
	}
}
