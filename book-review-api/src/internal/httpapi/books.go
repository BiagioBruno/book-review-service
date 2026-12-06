package httpapi

import (
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"book-review-api/internal/openlibrary"
)

const maxQueryLength = 200

type searchResponse struct {
	Count   int            `json:"count"`
	Page    int            `json:"page"`
	HasNext bool           `json:"has_next"`
	Results []searchResult `json:"results"`
}

type searchResult struct {
	ID               string   `json:"id"`
	Title            string   `json:"title"`
	Authors          []string `json:"authors"`
	CoverURL         string   `json:"cover_url,omitempty"`
	FirstPublishYear int      `json:"first_publish_year,omitempty"`
}

func (h *handler) searchBooks(c *gin.Context) {
	query := strings.TrimSpace(c.Query("q"))
	page := 1
	var invalid []fieldError
	switch {
	case query == "":
		invalid = append(invalid, fieldError{"q", "must not be empty"})
	case utf8.RuneCountInString(query) > maxQueryLength:
		invalid = append(invalid, fieldError{"q", "must be at most 200 characters"})
	}
	if raw, given := c.GetQuery("page"); given {
		var err error
		if page, err = strconv.Atoi(raw); err != nil || page < 1 {
			invalid = append(invalid, fieldError{"page", "must be an integer of at least 1"})
		}
	}
	if len(invalid) > 0 {
		writeProblem(c, problem{Status: http.StatusBadRequest, Detail: "The query parameters are not valid.", Errors: invalid})
		return
	}

	result, err := h.books.Search(c.Request.Context(), query, page)
	if err != nil {
		h.respondError(c, err)
		return
	}

	pages := (result.Total + openlibrary.PageSize - 1) / openlibrary.PageSize
	resp := searchResponse{Count: result.Total, Page: page, HasNext: page < pages, Results: []searchResult{}}
	for _, b := range result.Books {
		authors := b.Authors
		if authors == nil {
			authors = []string{}
		}
		resp.Results = append(resp.Results, searchResult{
			ID:               b.ID,
			Title:            b.Title,
			Authors:          authors,
			CoverURL:         b.CoverURL,
			FirstPublishYear: b.FirstPublishYear,
		})
	}
	c.JSON(http.StatusOK, resp)
}
