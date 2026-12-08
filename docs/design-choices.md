# Design choices

This document explains the most important choices I made while designing the
service, what I considered instead, and why I went the way I did. How the
system works is described in architecture.md.

## Go, mostly with the standard library

I wrote both services in Go because it is the language I use most in my work,
and it also fits this kind of service well: concurrency is part of the language
and each service compiles to a single binary that runs in a very small Docker image.

For the HTTP layer of book-review-api I used Gin. With only five endpoints the
standard router would have been enough, but Gin is the framework I know best,
and it gives a clear way to organise routes, middleware (request IDs, panic
recovery, logging, the cap on requests in progress) and JSON handling, which
keeps the handlers short. The
enricher has no API apart from a health check, so it uses the standard library
only. For everything else I added an external library only when it brought
something the standard library does not have: the MariaDB driver, the RabbitMQ
client, UUIDs, the circuit breaker and the rate limiter.

## Open Library instead of Gutendex

The assignment suggested two book APIs: Open Library, marked as "currently
unreachable", and Gutendex. I first chose Gutendex, because it was the one
suggested without reservations and its data is simple to use.

While designing the service I kept measuring it, and for three days in a row
it was degraded. Requests that had already been made by someone answered in
0.2 seconds, but only because they came from a cache in front of Gutendex.
New requests took around 16 seconds, or failed with a 503, or got no answer at
all. With that behaviour, creating a review for a book nobody had looked up
before would almost always fail. In the same days Open Library answered in
about one second.

Since I had not written any code yet, switching cost very little: only the
client for the external API and the format of the book ID changed, the rest of
the design stayed the same. Open Library also has a much larger catalogue,
including modern books, while Gutendex only covers public domain books.

## RabbitMQ instead of Kafka

The slow part of the work, fetching book data, has to happen in the
background. What I need is a job queue: each review produces one task, the
task is done once and then it is no longer needed.

RabbitMQ is built exactly for this. Each message is acknowledged on its own,
so a task that fails can be retried without blocking the others, and delayed
retries and dead-letter queues can be built from features it already has.

Kafka is built for something else: streams of events that are kept for a long
time and read, sometimes more than once, by several consumers. Here it would
add work without adding anything: retrying a single failed message is awkward,
because consumers move forward through a log, and none of its strengths would
be used.

I also considered using the database itself as a queue, with the enricher
reading pending reviews directly from MariaDB. It is a valid and simpler
solution, and I would consider it for a small system. I chose RabbitMQ it 
keeps the two services clearly separated.

## MariaDB

MariaDB was already in the provided Docker Compose file, and the data is
simple: three tables, read and written almost only by primary key. I looked at
PostgreSQL as well, but none of its advantages (richer JSON support, more
advanced indexes and query planning) would make a difference here.

Performance was not a deciding factor either. Reading or writing a review takes
well under a millisecond, while a call to the external book API takes from
about a second to much longer. The database is not where time is spent.

## Saving the review first, adding the book data later

When a review arrives, I save it straight away and fetch the book data in the
background, instead of doing everything before answering. There are two
reasons.

The first is speed. Completing a review can take several calls to Open
Library (the book, then each of its authors), and Open Library allows only one
request per second to anonymous clients. Doing it all while the client waits
would make every review slow, and a slow or unavailable Open Library would
make reviews fail. With the work split in two, the client gets an answer in a
few milliseconds.

The second is that the review is never lost. Once the client has its answer,
the review is safely in the database, whatever happens to Open Library
afterwards. If fetching the book data fails, it is simply retried later.

I save the review itself immediately, and only the book data is added later.
If the review were also saved in the background, a client asking for it right
after creating it could get a 404, as if it did not exist.

## Retrying temporary errors without a limit

If Open Library is down while a review is being processed, the review is
retried with growing delays, and in the end once an hour, until it works. A
review fails only when Open Library says the book does not exist.

I wondered whether, after a while, it would be better to give up. I decided
not to, for two reasons. Marking the review as failed would throw away a valid
review because of a problem that has nothing to do with it, and there is no
honest status code for that: '422' would claim the book does not exist.
Completing the review without book data would break the rule that '200'
comes with the book data.

Retrying forever is also cheaper than it sounds. During an outage, reviews of
books the service has never seen are refused, because the book cannot be
checked, and reviews of books it already knows are completed with the stored
copy. So only the few reviews accepted just before the outage keep waiting,
their number does not grow, and they complete by themselves once Open Library
is back.

## Checking a new book later when Open Library is busy

The assignment asks to check the book ID when the review is submitted. When
Open Library is failing, I cannot, so the review is refused. But often Open
Library is fine and only my own limits stop the call: too many calls in
progress, or the rate limit reached. Sending the client away for that felt
wrong, so in that case I save the review and let the enricher check the book a
few seconds later. For the same reason the check never waits for a free call:
a search has no other way to get its answer, so it goes first.

To stop that queue from growing without end, the API counts the new books
waiting to be checked and, above 1000, answers '503'. The limit has to be in
the API: RabbitMQ's memory limit would only move the backlog to the outbox
table. 1000 books are about an hour of work for the enricher.

## A separate queue for books to fetch

Fetching a new book is slow, since Open Library allows one call every two
seconds, while completing a review of a stored book takes a few milliseconds.
In one queue, a burst of new books would keep every worker waiting for Open
Library and hold up all the other reviews; the load tests showed exactly
that. So the enricher completes reviews from the stored copy in the main
queue and moves the others to a second queue, read by two goroutines at the
pace Open Library allows.

I also considered letting the API complete the review itself when the book is
already stored. It would be faster, but it would skip the asynchronous
processing the assignment asks for, and the rule on how old a stored copy may
be would live in both services.

## JSON columns for authors and subjects

A book can have several authors and several subjects. The textbook solution
is a separate table for each, linked to the book. I stored them as JSON arrays
in the book row instead.

This breaks first normal form, and I did it on purpose. These lists are always
written all at once, when a book is fetched, and always read all at once, when
a review is shown. Nothing ever searches or filters by author or subject. A
separate table would add joins and more complicated writes and give nothing
back.

If searching reviews by author or subject is ever needed, the arrays can be
moved to their own tables at that point.

## nginx for the limits for each client

Without a limit, one client could send requests as fast as it likes, slowing
the service down for everyone and using up the one call per second Open
Library allows. I considered a middleware in the API, with a counter for each
IP address. It is little code, but it would have to be written and tested,
and each instance of the API would count on its own.

I put nginx in front of the API instead. Its rate limiting is well known and
needs only a few lines of configuration, the Go code stays as it is, and in
production the same nginx is where TLS would go. The price is one more
container, and the error answers written in the nginx configuration to keep
the same format as the API's.

## Robot Framework for the end-to-end tests

The unit and integration tests are written in Go, next to the code, as usual.
For the end-to-end tests I used Robot Framework instead.

These tests use the system from the outside, through its HTTP API, so they do
not need to share anything with the code. With Robot Framework each test
reads almost like the description of a scenario, which is what these tests
really are: a list of things the system promises to do. It also produces an
HTML report and a log of every request and answer, which makes a failing test
quick to understand. And it is a tool I already know well.

Robot Framework runs in its own Docker image, like everything else, so it
needs nothing installed. How the tests work is described in testing.md.
