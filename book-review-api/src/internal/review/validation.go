package review

import (
	"regexp"
	"unicode/utf8"
)

const (
	MinScore      = 1
	MaxScore      = 10
	MaxTextLength = 5000
)

// Only work IDs are accepted (OL...W). Edition IDs end in M.
var workIDPattern = regexp.MustCompile(`^OL[0-9]{1,17}W$`)

type FieldError struct {
	Field   string
	Message string
}

// ValidationError lists every invalid field of a request.
type ValidationError struct {
	Fields []FieldError
}

func (e *ValidationError) Error() string {
	return "invalid review"
}

func NewValidationError(field, message string) *ValidationError {
	return &ValidationError{Fields: []FieldError{{Field: field, Message: message}}}
}

// ValidateNew checks the fields of a new review. The text must already be trimmed.
func ValidateNew(bookID, text string, score int) error {
	var fields []FieldError
	if !workIDPattern.MatchString(bookID) {
		fields = append(fields, FieldError{"id", "must be an Open Library work ID, such as OL262421W"})
	}
	fields = append(fields, contentErrors(text, score)...)
	return toError(fields)
}

// ValidateContent checks the fields that can change in an update.
func ValidateContent(text string, score int) error {
	return toError(contentErrors(text, score))
}

func contentErrors(text string, score int) []FieldError {
	var fields []FieldError
	switch length := utf8.RuneCountInString(text); {
	case length == 0:
		fields = append(fields, FieldError{"review", "must not be empty"})
	case length > MaxTextLength:
		fields = append(fields, FieldError{"review", "must be at most 5000 characters"})
	}
	if score < MinScore || score > MaxScore {
		fields = append(fields, FieldError{"score", "must be between 1 and 10"})
	}
	return fields
}

func toError(fields []FieldError) error {
	if len(fields) == 0 {
		return nil
	}
	return &ValidationError{Fields: fields}
}
