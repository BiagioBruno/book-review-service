package openlibrary

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"book-review-enricher/internal/enrichment"
)

// Open Library is crowd-sourced: some works list hundreds of subjects or authors.
const (
	maxSubjects = 10
	maxAuthors  = 10
)

// FetchBook returns the work and its authors. Concurrent calls for the same
// work share one fetch. A missing work gives enrichment.ErrBookNotFound.
func (c *Client) FetchBook(ctx context.Context, workID string) (enrichment.Book, error) {
	book, err, _ := c.fetches.Do(workID, func() (any, error) {
		return c.fetchBook(ctx, workID)
	})
	if err != nil {
		return enrichment.Book{}, err
	}
	return book.(enrichment.Book), nil
}

func (c *Client) fetchBook(ctx context.Context, workID string) (enrichment.Book, error) {
	resp, err := c.get(ctx, "/works/"+url.PathEscape(workID)+".json")
	if err != nil {
		return enrichment.Book{}, err
	}
	switch {
	case resp.status == http.StatusNotFound, resp.status >= 300 && resp.status < 400:
		return enrichment.Book{}, enrichment.ErrBookNotFound
	case resp.status != http.StatusOK:
		return enrichment.Book{}, fmt.Errorf("%w: work lookup answered %d", ErrUpstream, resp.status)
	}

	var work struct {
		Type struct {
			Key string `json:"key"`
		} `json:"type"`
		Title       string          `json:"title"`
		Subjects    []string        `json:"subjects"`
		Description json.RawMessage `json:"description"`
		Covers      []int           `json:"covers"`
		Authors     []struct {
			Author struct {
				Key string `json:"key"`
			} `json:"author"`
		} `json:"authors"`
	}
	if err := json.Unmarshal(resp.body, &work); err != nil {
		return enrichment.Book{}, fmt.Errorf("%w: unreadable work response: %w", ErrUpstream, err)
	}
	// Merged or deleted works still answer 200, with a different type.
	if work.Type.Key != "/type/work" {
		return enrichment.Book{}, enrichment.ErrBookNotFound
	}

	book := enrichment.Book{
		Title:       work.Title,
		Subjects:    work.Subjects[:min(len(work.Subjects), maxSubjects)],
		Description: text(work.Description),
		Authors:     []enrichment.Author{},
	}
	if book.Subjects == nil {
		book.Subjects = []string{}
	}
	for _, id := range work.Covers {
		if id > 0 {
			book.CoverURL = fmt.Sprintf("https://covers.openlibrary.org/b/id/%d-M.jpg", id)
			break
		}
	}
	for _, a := range work.Authors[:min(len(work.Authors), maxAuthors)] {
		authorID, ok := strings.CutPrefix(a.Author.Key, "/authors/")
		if !ok {
			continue
		}
		author, found, err := c.fetchAuthor(ctx, authorID)
		if err != nil {
			return enrichment.Book{}, err
		}
		if found {
			book.Authors = append(book.Authors, author)
		}
	}
	return book, nil
}

// fetchAuthor reports found=false for an author Open Library does not have:
// that author is skipped instead of failing the whole book.
func (c *Client) fetchAuthor(ctx context.Context, authorID string) (enrichment.Author, bool, error) {
	resp, err := c.get(ctx, "/authors/"+url.PathEscape(authorID)+".json")
	if err != nil {
		return enrichment.Author{}, false, err
	}
	switch {
	case resp.status == http.StatusNotFound, resp.status >= 300 && resp.status < 400:
		return enrichment.Author{}, false, nil
	case resp.status != http.StatusOK:
		return enrichment.Author{}, false, fmt.Errorf("%w: author lookup answered %d", ErrUpstream, resp.status)
	}

	var author struct {
		Name      string `json:"name"`
		BirthDate string `json:"birth_date"`
		DeathDate string `json:"death_date"`
	}
	if err := json.Unmarshal(resp.body, &author); err != nil {
		return enrichment.Author{}, false, fmt.Errorf("%w: unreadable author response: %w", ErrUpstream, err)
	}
	if author.Name == "" {
		return enrichment.Author{}, false, nil
	}
	return enrichment.Author(author), true, nil
}

// text reads a description, which is either a string or {"type": ..., "value": "..."}.
func text(raw json.RawMessage) string {
	var plain string
	if json.Unmarshal(raw, &plain) == nil {
		return plain
	}
	var typed struct {
		Value string `json:"value"`
	}
	if json.Unmarshal(raw, &typed) == nil {
		return typed.Value
	}
	return ""
}
