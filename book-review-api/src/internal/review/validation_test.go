package review

import (
	"errors"
	"strings"
	"testing"
)

func TestValidateNew(t *testing.T) {
	tests := []struct {
		name          string
		bookID        string
		text          string
		score         int
		invalidFields []string
	}{
		{"valid", "OL262421W", "Great book", 6, nil},
		{"lowest score", "OL262421W", "Great book", 1, nil},
		{"highest score", "OL262421W", "Great book", 10, nil},
		{"score zero", "OL262421W", "Great book", 0, []string{"score"}},
		{"score eleven", "OL262421W", "Great book", 11, []string{"score"}},
		{"negative score", "OL262421W", "Great book", -3, []string{"score"}},
		{"empty text", "OL262421W", "", 6, []string{"review"}},
		{"text at the limit", "OL262421W", strings.Repeat("a", 5000), 6, nil},
		{"text over the limit", "OL262421W", strings.Repeat("a", 5001), 6, []string{"review"}},
		{"accented letters count as one character", "OL262421W", strings.Repeat("è", 5000), 6, nil},
		{"edition ID", "OL7353617M", "Great book", 6, []string{"id"}},
		{"empty book ID", "", "Great book", 6, []string{"id"}},
		{"lowercase book ID", "ol262421w", "Great book", 6, []string{"id"}},
		{"book ID with a path", "OL1W/../../x", "Great book", 6, []string{"id"}},
		{"book ID with SQL", "OL1W' OR '1'='1", "Great book", 6, []string{"id"}},
		{"book ID too long for the database", "OL123456789012345678W", "Great book", 6, []string{"id"}},
		{"everything wrong", "x", "", 99, []string{"id", "review", "score"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateNew(tt.bookID, tt.text, tt.score)
			assertInvalidFields(t, err, tt.invalidFields)
		})
	}
}

func TestValidateContent(t *testing.T) {
	assertInvalidFields(t, ValidateContent("Still great", 7), nil)
	assertInvalidFields(t, ValidateContent("", 0), []string{"review", "score"})
}

func assertInvalidFields(t *testing.T, err error, want []string) {
	t.Helper()
	if len(want) == 0 {
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		return
	}
	var validationErr *ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("want a ValidationError, got %v", err)
	}
	var got []string
	for _, f := range validationErr.Fields {
		got = append(got, f.Field)
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("invalid fields = %v, want %v", got, want)
	}
}
