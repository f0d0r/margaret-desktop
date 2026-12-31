package services

import "testing"

func TestExtensionPattern(t *testing.T) {
	got := extensionPattern([]string{"epub", ".pdf", " *.mobi ", "", "azw3"})
	want := "*.epub;*.pdf;*.mobi;*.azw3"
	if got != want {
		t.Fatalf("extensionPattern = %q, want %q", got, want)
	}
}
