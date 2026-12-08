package httpapi

import (
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"book-review-api/internal/openlibrary"
	"book-review-api/internal/review"
	"book-review-api/internal/service"
	"book-review-api/internal/storage"
)

const maxBodyBytes = 64 << 10

// pendingBooksRetryAfter is how long a client should wait when too many new books
// are waiting for Open Library: the enricher checks a few of them per minute.
const pendingBooksRetryAfter = "60"

// problem is an error response in the RFC 9457 format.
type problem struct {
	Type      string       `json:"type"`
	Title     string       `json:"title"`
	Status    int          `json:"status"`
	Detail    string       `json:"detail,omitempty"`
	RequestID string       `json:"request_id,omitempty"`
	Errors    []fieldError `json:"errors,omitempty"`
	ID        string       `json:"id,omitempty"`
	Reason    string       `json:"reason,omitempty"`
}

type fieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func writeProblem(c *gin.Context, p problem) {
	p.Type = "about:blank"
	p.Title = http.StatusText(p.Status)
	p.RequestID = c.GetString(requestIDKey)
	c.Header("Content-Type", "application/problem+json")
	c.AbortWithStatusJSON(p.Status, p)
}

// respondError maps an error to its HTTP response. Internal details only go to the logs.
func (h *handler) respondError(c *gin.Context, err error) {
	var invalid *review.ValidationError
	var unavailable *openlibrary.UnavailableError
	switch {
	case errors.As(err, &invalid):
		p := problem{Status: http.StatusUnprocessableEntity, Detail: "The request contains invalid fields."}
		for _, f := range invalid.Fields {
			p.Errors = append(p.Errors, fieldError{Field: f.Field, Message: f.Message})
		}
		writeProblem(c, p)
	case errors.Is(err, review.ErrNotFound):
		writeProblem(c, problem{Status: http.StatusNotFound, Detail: "There is no review with this ID."})
	case errors.Is(err, service.ErrTooManyPendingBooks):
		h.requestLogger(c).Warn("review refused: too many books waiting for open library")
		c.Header("Retry-After", pendingBooksRetryAfter)
		writeProblem(c, problem{Status: http.StatusServiceUnavailable, Detail: "Too many reviews of new books are waiting for Open Library. Try again later."})
	case errors.As(err, &unavailable):
		c.Header("Retry-After", strconv.Itoa(int(math.Ceil(unavailable.RetryAfter.Seconds()))))
		writeProblem(c, problem{Status: http.StatusServiceUnavailable, Detail: "Open Library cannot be called right now. Try again later."})
	case errors.Is(err, openlibrary.ErrTimeout):
		h.requestLogger(c).Warn("open library timeout", "error", err)
		writeProblem(c, problem{Status: http.StatusGatewayTimeout, Detail: "Open Library did not answer in time."})
	case errors.Is(err, openlibrary.ErrUpstream):
		h.requestLogger(c).Warn("open library error", "error", err)
		writeProblem(c, problem{Status: http.StatusBadGateway, Detail: "Open Library returned an error."})
	case errors.Is(err, storage.ErrUnavailable):
		h.requestLogger(c).Error("database unavailable", "error", err)
		writeProblem(c, problem{Status: http.StatusServiceUnavailable, Detail: "The service is temporarily unavailable. Try again later."})
	default:
		h.requestLogger(c).Error("unexpected error", "error", err)
		writeProblem(c, problem{Status: http.StatusInternalServerError, Detail: "An unexpected error occurred."})
	}
}

// bindJSON decodes a JSON body. Field values are checked later, by the validation rules.
func bindJSON(c *gin.Context, dst any) bool {
	body := http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)
	err := json.NewDecoder(body).Decode(dst)

	var tooLarge *http.MaxBytesError
	var wrongType *json.UnmarshalTypeError
	switch {
	case err == nil:
		return true
	case errors.As(err, &tooLarge):
		writeProblem(c, problem{Status: http.StatusRequestEntityTooLarge, Detail: "The request body is too large."})
	case errors.As(err, &wrongType):
		writeProblem(c, problem{
			Status: http.StatusBadRequest,
			Detail: "The request body contains a value of the wrong type.",
			Errors: []fieldError{{Field: wrongType.Field, Message: "has the wrong type"}},
		})
	default:
		writeProblem(c, problem{Status: http.StatusBadRequest, Detail: "The request body is not valid JSON."})
	}
	return false
}
