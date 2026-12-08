# Requirements

This document describes what the book review service has to do. Most of it
comes from the assignment. Where the assignment leaves a point open, or where
the service would not work properly without something it does not mention, I
say so and explain the choice I made.

## Context

The service lets users review books. It does not keep its own catalogue: books
are looked up on Open Library (https://openlibrary.org/developers/api), a free
public API. The assignment suggested Open Library and Gutendex. I started with
Gutendex and moved to Open Library after measuring Gutendex for three days: in
that time most new requests took about 16 seconds or failed, which would have
made the service unusable.

A review is created in two steps. The service checks the request and saves the
review straight away, then fills in the book data (title, authors, cover and
so on) in the background. Clients poll the review until it is ready.

## Scope

In scope:

- searching books on Open Library;
- creating, reading, updating and deleting reviews;
- enriching each review in the background with book data from Open Library;
- keeping the book data reasonably fresh;
- running the whole system locally with one command;
- automated tests.

Out of scope:

- users, authentication and authorisation, which the assignment does not
  mention;
- a user interface;
- a book catalogue owned by the service: it only keeps a local copy of the
  books that have been reviewed.

## Functional requirements

### Book search

#### FR-01 Search books by keywords

'GET /book/search?q={keywords}' searches Open Library and returns the matching
books. Each result has the 'id' to use when creating a review, plus the title,
the author names, a cover URL and the year of first publication. The results
are always works (see FR-05), so every 'id' returned can be used as it is to
create a review.

#### FR-02 Paginated results

Results come in pages of 20. The optional 'page' parameter (default 1) picks
the page, and the response says how many matches there are in total and
whether there is a next page. The assignment does not mention pagination, but
returning every match at once is not realistic: a broad query such as "love"
matches thousands of books.

#### FR-03 Search validation

'q' is required, must not be blank and can be at most 200 characters long.
'page' must be an integer of at least 1. Asking for a page past the last one
returns an empty list rather than an error.

### Creating a review

#### FR-04 Submit a review

'POST /review' accepts the body shown in the assignment:

    { "id": "OL262421W", "review": "text", "score": 6 }

'id' is the Open Library ID of the book.

#### FR-05 Validate the request

- 'id' must be the Open Library ID of the book, as returned by the search,
  for example 'OL262421W'. Open Library has two kinds of book IDs: one for the
  work itself (ending in 'W') and one for each edition of it, such as a
  specific printing or translation (ending in 'M'). A review is about the
  book, not about one edition, so only work IDs are accepted. The format is
  checked before calling Open Library.
- 'score' must be an integer from 1 to 10.
- 'review' must be between 1 and 5000 characters long once surrounding
  whitespace is removed. Characters are counted, not bytes, so accented
  letters count as one.

#### FR-06 Check that the book exists

Before accepting a review, the service checks that the book exists on Open
Library. If the book has already been reviewed before, the local copy is proof
enough and Open Library is not called again.

If Open Library is only busy at that moment, the review is accepted and the
book is checked a little later in the background, up to 1000 books waiting.
If Open Library is failing, the review is refused (FR-15).

#### FR-07 Return a reference straight away

A valid request is saved and answered at once with '202 Accepted', the ID of
the new review and a 'Location' header pointing to '/review/{id}'. The book
data is not part of this response; it is added later.

#### FR-08 Enrich the review in the background

After answering, the service fetches the book data from Open Library: title,
authors with their birth and death dates, up to 10 subjects, the description
and a cover URL. The data is stored with the review.

#### FR-09 Keep the book data fresh

The local copy of a book is refreshed when it is older than 7 days
(configurable) and a new review of that book arrives. The new review is
completed with the refreshed data. If Open Library is temporarily unavailable,
the existing copy is used instead. There is no scheduled refresh: a book is
refreshed only when a new review of it arrives.

### Reading a review

#### FR-10 Review status through HTTP codes

'GET /review/{id}' answers according to the state of the review:

- '202' while the review is still being processed;
- '200' with the review and the book data once it is ready;
- '422' with the reason, if processing failed because the book turned out not to exist on Open Library;
- '404' if there is no review with that ID.

### Updating and deleting

#### FR-11 Update a review

'PUT /review/{id}' replaces the text and the score. Both are required and
follow the rules of FR-05. The book of a review cannot be changed.

#### FR-12 Update while processing

An update is accepted even while the review is still being processed. It is
applied at once and it is kept when the background work finishes.

#### FR-13 Delete a review

'DELETE /review/{id}' deletes the review and answers '204'. It works in any
state; if the review was still being processed, the background work notices
and stops.

### Errors

#### FR-14 Consistent error format

Errors use the Problem Details format defined in RFC 9457
('application/problem+json'). Validation errors list the problem for each
field.

#### FR-15 Report Open Library problems as such

When the service cannot get an answer from Open Library while a client is
waiting, the response says so: '502' when Open Library returns an error, '504'
when it does not answer in time, and '503' with a 'Retry-After' header when the
service is deliberately not calling Open Library for a while (too many failures
in a row, too many calls already in progress, or the rate limit reached). The
last two only apply to searches: a review of a new book is accepted instead,
and the book is checked later (FR-06).

#### FR-16 Unexpected errors

If something goes wrong in the service itself, the response is a '500' with a
generic message and a request ID. Internal details such as stack traces or
database messages never appear in responses; they go to the logs, tagged with
the same request ID, so a reported error can be traced. The request ID is
taken from the 'X-Request-ID' header when the client sends one, otherwise the
service generates it, and it is returned in every response.

#### FR-17 Service unavailable

If the database cannot be reached, requests are answered with '503', since
nothing can be read or saved. The same happens when the API is already
handling too many requests at once (NFR-06). The client can retry later.

## Non-functional requirements

#### NFR-01 No accepted review is lost

Once 'POST /review' has answered '202', the review gets processed, even if the
message broker is down at that moment or a process restarts. The review and
the task that processes it are saved in the same database transaction. If the
message broker is down, the API keeps working normally: new reviews are
accepted with '202' and processed as soon as the broker is back.

#### NFR-02 Temporary failures do not fail reviews

If Open Library is slow or down while a review is being processed, the work is
retried later with growing delays: 30 seconds, 2 minutes, 10 minutes, then
once an hour until Open Library answers. In the meantime the review stays in
processing. Only a permanent answer ("this book does not exist") makes a
review fail, because a temporary outage says nothing about the review itself.

#### NFR-03 Processing the same task twice has no effect

The same task can be delivered more than once. Running it again must not
change the result or overwrite a later update.

#### NFR-04 Fast responses

Calls to Open Library made while a client is waiting time out after 5 seconds.
When Open Library keeps failing, the service stops calling it for a short
while and answers immediately, instead of making every client wait for the
timeout.

#### NFR-05 Respect Open Library's usage rules

Open Library allows anonymous clients one request per second. The service
stays within that limit across all its processes, sends a configurable
'User-Agent', and keeps a local copy of every book so the same book is not
fetched again for each review.

#### NFR-06 Bounded resource use

The service never uses resources without limit, so a slow Open Library or a
burst of requests cannot bring it down. The API handles at most 500 requests
at once and answers '503' to the others at once. At most 10 calls to Open Library can
be in progress at once from the API; further requests get an immediate '503'
instead of piling up, except new reviews, which are checked later (FR-06).
The background worker completes at most 10 reviews and fetches at most 2 new
books at a time, from a queue of their own; the rest wait in the queues. Each
process uses a capped pool of database connections. All these limits can be changed in
the '.env' file.

#### NFR-07 Limits for each client

One client must not be able to slow the service down for everyone else, or
use up the one call per second allowed by Open Library. Each client, recognised
by its IP address, can send 20 requests per second. Searches and new reviews,
the requests that may call Open Library, are limited further to 30 a minute,
with a burst of 10. Beyond these limits the answer is '429' with a
'Retry-After' header. The assignment does not ask for this; I added it after
reviewing the service for security, and it is done by nginx in front of the
API, as is common in production.

#### NFR-08 Easy to run

The whole system (nginx, API, background worker, MariaDB and RabbitMQ) starts
with a single command and only needs Docker. A small interactive client is
included, to try the service by hand. The configuration lives in one '.env'
file.

#### NFR-09 Automated tests

Unit tests cover the logic, integration tests run against real MariaDB and
RabbitMQ, and end-to-end tests run against the whole system with Open Library
replaced by a stub. No test depends on the real Open Library.

#### NFR-10 Code quality checks

Tests run with the Go race detector, and the code is checked with
golangci-lint.

#### NFR-11 Graceful shutdown

On 'SIGTERM', each process stops taking new work, finishes what it is doing
within a time limit, and exits.

#### NFR-12 Health checks

Both processes expose a health endpoint. Each one reports as unhealthy only
when it cannot do its job: the API needs the database but not the message
broker (without the broker it still serves requests, and the endpoint
reports it as degraded), while the background worker needs both.

#### NFR-13 Capacity

The assignment sets no target, so I measured what the service takes with the
limits in '.env' (one CPU each for the API, MariaDB and RabbitMQ, half a CPU
for the background worker): about 1600 requests per second of mixed traffic,
4000 reads per second, or 500 new reviews per second, with 99% of the answers
well under half a second. Above that it answers '503' to the extra requests
instead of falling over. Searches and new books are limited by Open Library,
not by the service. The measurements are in docs/test_results.md.

## Known limitations

- Open Library's data is maintained by volunteers and can be incomplete or
  inconsistent: missing descriptions, very long subject lists, missing authors.
- Without a contact in the 'User-Agent', calls to Open Library are limited to
  one per second in total. Enriching a new book takes a few seconds, and a
  burst of new books is processed slowly.
- For the same reason, the whole service can make only about one search every
  two seconds on Open Library. Searches beyond that get '503' with
  'Retry-After'.
- When Open Library is busy, a review of a new book is accepted before the
  book is checked. If the ID turns out to be wrong, the client finds out a
  little later: the review fails, and 'GET /review/{id}' answers '422',
  instead of 'POST /review' refusing it at once.
- A book removed from Open Library is noticed only when someone reviews it
  again after its local copy has expired.
- If a background task fails because of a bug, its message is kept aside in a
  dead-letter queue and the review stays in processing until the message is
  moved back after the fix.
- The database schema is created when the database starts for the first time.
  Changing it means recreating the database, which deletes the data.
- Clients are recognised by their IP address, so clients behind the same
  address share one limit. Each nginx keeps its own counters: with more than
  one, the limits would need shared state.
- The credentials in '.env' are only meant for local use.

## Future improvements

These are things I left out on purpose, to keep the project focused on what
the assignment asks. Most of them came up while designing the service.

Features:

- A user interface for searching books and writing reviews.
- User accounts and login, so that each review belongs to someone and only
  its author can change or delete it.
- Book pages: all the reviews of a book and its average score. The data model
  already keeps books and reviews in separate tables, so this needs no change
  to the schema.
- Accepting edition IDs as well: look up the work an edition belongs to and
  attach the review to that work, possibly keeping the edition the reviewer
  read.
- Storing the languages of a book. Open Library attaches them to editions, so
  they need an extra call per book.
- A second book source, used when Open Library is down.

Data freshness and Open Library usage:

- A scheduled job that refreshes the most reviewed books ahead of time, so
  their data is already fresh when a new review arrives.
- Configuring a contact in the 'User-Agent'. Open Library then allows three
  requests per second instead of one.
- A cache of the most frequent searches, kept for a few minutes, so that the
  same search made by many clients calls Open Library only once.

Reliability and operations:

- Metrics and alerts: an alert when the dead-letter queue is not empty, and
  when reviews stay in processing for too long.
- A small tool to move messages back from the dead-letter queue after a fix,
  instead of doing it by hand in the RabbitMQ console.
- Reading database changes directly from the MariaDB binary log (change data
  capture, for example with Debezium) instead of polling the outbox table.
- Sharing the circuit breaker state and the de-duplication of Open Library
  calls between instances, which today work per process.

API:

- Optimistic locking for updates, with 'ETag' and 'If-Match', so that two
  clients updating the same review at the same time do not overwrite each
  other silently.
- Serving the OpenAPI documentation through Swagger UI.
- A version in the message format, once it needs to change.

Database and deployment:

- Versioned database migrations (for example with golang-migrate), run before
  the services start, so the schema can change without losing data.
- Separate tables for authors and subjects, if one day reviews need to be
  searched by author or subject. Today they are stored as JSON in the book
  row.
- Secrets read from the environment or a secret manager instead of a
  committed '.env' file.
- Testing the start-up script on Windows.
