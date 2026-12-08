package openlibrary

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

const PageSize = 20

type SearchResult struct {
	Total int
	Books []BookSummary
}

type BookSummary struct {
	ID               string
	Title            string
	Authors          []string
	CoverURL         string
	FirstPublishYear int
}

// Search returns one page of works matching the query. It waits for its turn
// under the rate limit, as long as the turn comes within half the timeout.
func (c *Client) Search(ctx context.Context, query string, page int) (SearchResult, error) {
	params := url.Values{
		"q":      {query},
		"page":   {strconv.Itoa(page)},
		"limit":  {strconv.Itoa(PageSize)},
		"fields": {"key,title,author_name,cover_i,first_publish_year"},
	}
	resp, err := c.get(ctx, "/search.json", params, true)
	if err != nil {
		return SearchResult{}, err
	}
	if resp.status != http.StatusOK {
		return SearchResult{}, fmt.Errorf("%w: search answered %d", ErrUpstream, resp.status)
	}

	var body struct {
		NumFound int `json:"numFound"`
		Docs     []struct {
			Key              string   `json:"key"`
			Title            string   `json:"title"`
			AuthorName       []string `json:"author_name"`
			CoverID          int      `json:"cover_i"`
			FirstPublishYear int      `json:"first_publish_year"`
		} `json:"docs"`
	}
	if err := json.Unmarshal(resp.body, &body); err != nil {
		return SearchResult{}, fmt.Errorf("%w: unreadable search response: %w", ErrUpstream, err)
	}

	result := SearchResult{Total: body.NumFound, Books: []BookSummary{}}
	for _, doc := range body.Docs {
		id, isWork := strings.CutPrefix(doc.Key, "/works/")
		if !isWork {
			continue
		}
		result.Books = append(result.Books, BookSummary{
			ID:               id,
			Title:            doc.Title,
			Authors:          doc.AuthorName,
			CoverURL:         CoverURL(doc.CoverID),
			FirstPublishYear: doc.FirstPublishYear,
		})
	}
	return result, nil
}

// WorkExists tells whether Open Library has a work with this ID. It never waits
// under the rate limit: when no call is free it returns a busy error at once,
// so searches get the calls first and the caller can check the work later.
func (c *Client) WorkExists(ctx context.Context, workID string) (bool, error) {
	resp, err := c.get(ctx, "/works/"+url.PathEscape(workID)+".json", nil, false)
	if err != nil {
		return false, err
	}
	switch {
	case resp.status == http.StatusNotFound, resp.status >= 300 && resp.status < 400:
		return false, nil
	case resp.status != http.StatusOK:
		return false, fmt.Errorf("%w: work lookup answered %d", ErrUpstream, resp.status)
	}

	// Merged or deleted works still answer 200, with a different type.
	var body struct {
		Type struct {
			Key string `json:"key"`
		} `json:"type"`
	}
	if err := json.Unmarshal(resp.body, &body); err != nil {
		return false, fmt.Errorf("%w: unreadable work response: %w", ErrUpstream, err)
	}
	return body.Type.Key == "/type/work", nil
}

// CoverURL builds the URL of a medium-size cover, or returns "" when there is none.
func CoverURL(coverID int) string {
	if coverID <= 0 {
		return ""
	}
	return fmt.Sprintf("https://covers.openlibrary.org/b/id/%d-M.jpg", coverID)
}
