// Package review holds the review model and its validation rules.
package review

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

type Status string

const (
	StatusProcessing Status = "PROCESSING"
	StatusCompleted  Status = "COMPLETED"
	StatusFailed     Status = "FAILED"
)

var ErrNotFound = errors.New("review not found")

type Review struct {
	ID            uuid.UUID
	BookID        string
	Text          string
	Score         int
	Status        Status
	FailureReason string
	Book          Book // filled in by the enricher; empty while processing
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type Book struct {
	Title       string
	Authors     []Author
	Subjects    []string
	Description string
	CoverURL    string
}

type Author struct {
	Name      string `json:"name"`
	BirthDate string `json:"birth_date"`
	DeathDate string `json:"death_date"`
}
