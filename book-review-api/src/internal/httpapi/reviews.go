package httpapi

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"book-review-api/internal/review"
)

// pollAfterSeconds is suggested to clients polling a review that is still processing.
const pollAfterSeconds = "2"

type reviewRequest struct {
	BookID string `json:"id"`
	Review string `json:"review"`
	Score  int    `json:"score"`
}

type reviewResponse struct {
	ID        uuid.UUID    `json:"id"`
	Status    string       `json:"status"`
	Review    string       `json:"review"`
	Score     int          `json:"score"`
	Book      bookResponse `json:"book"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
}

type bookResponse struct {
	ID          string           `json:"id"`
	Title       string           `json:"title,omitempty"`
	Authors     []authorResponse `json:"authors,omitempty"`
	Subjects    []string         `json:"subjects,omitempty"`
	Description string           `json:"description,omitempty"`
	CoverURL    string           `json:"cover_url,omitempty"`
}

type authorResponse struct {
	Name      string `json:"name"`
	BirthDate string `json:"birth_date,omitempty"`
	DeathDate string `json:"death_date,omitempty"`
}

func (h *handler) createReview(c *gin.Context) {
	var req reviewRequest
	if !bindJSON(c, &req) {
		return
	}
	r, err := h.reviews.Create(c.Request.Context(), req.BookID, req.Review, req.Score)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.Header("Location", "/review/"+r.ID.String())
	c.JSON(http.StatusAccepted, gin.H{"id": r.ID, "status": "processing"})
}

func (h *handler) getReview(c *gin.Context) {
	id, ok := reviewID(c)
	if !ok {
		return
	}
	r, err := h.reviews.Get(c.Request.Context(), id)
	if err != nil {
		h.respondError(c, err)
		return
	}
	switch r.Status {
	case review.StatusCompleted:
		c.JSON(http.StatusOK, toReviewResponse(r))
	case review.StatusFailed:
		writeProblem(c, problem{
			Status: http.StatusUnprocessableEntity,
			Detail: "The review could not be completed.",
			ID:     r.ID.String(),
			Reason: r.FailureReason,
		})
	default:
		c.Header("Retry-After", pollAfterSeconds)
		c.JSON(http.StatusAccepted, toReviewResponse(r))
	}
}

func (h *handler) updateReview(c *gin.Context) {
	id, ok := reviewID(c)
	if !ok {
		return
	}
	var req reviewRequest
	if !bindJSON(c, &req) {
		return
	}
	r, err := h.reviews.Update(c.Request.Context(), id, req.BookID, req.Review, req.Score)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, toReviewResponse(r))
}

func (h *handler) deleteReview(c *gin.Context) {
	id, ok := reviewID(c)
	if !ok {
		return
	}
	if err := h.reviews.Delete(c.Request.Context(), id); err != nil {
		h.respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// reviewID reads the ID from the path. An ID that is not a UUID cannot exist, so it is a 404.
func reviewID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		writeProblem(c, problem{Status: http.StatusNotFound, Detail: "There is no review with this ID."})
		return uuid.UUID{}, false
	}
	return id, true
}

// toReviewResponse includes the book data only once the review is completed.
func toReviewResponse(r review.Review) reviewResponse {
	resp := reviewResponse{
		ID:        r.ID,
		Status:    strings.ToLower(string(r.Status)),
		Review:    r.Text,
		Score:     r.Score,
		Book:      bookResponse{ID: r.BookID},
		CreatedAt: r.CreatedAt,
		UpdatedAt: r.UpdatedAt,
	}
	if r.Status != review.StatusCompleted {
		return resp
	}
	resp.Book.Title = r.Book.Title
	resp.Book.Subjects = r.Book.Subjects
	resp.Book.Description = r.Book.Description
	resp.Book.CoverURL = r.Book.CoverURL
	for _, a := range r.Book.Authors {
		resp.Book.Authors = append(resp.Book.Authors, authorResponse(a))
	}
	return resp
}
