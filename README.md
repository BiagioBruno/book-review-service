# Book review service

A small backend service for reviewing books. It searches books on Open
Library, lets clients create, read, update and delete reviews, and enriches
each review in the background with the book data: title, authors, subjects,
description and cover.

It is my solution to the assignment in docs/assignment.md.

## Documentation

- [docs/requirements.md](docs/requirements.md): what the service does, the known limitations and what I left for later.
- [docs/architecture.md](docs/architecture.md): how the system works and what happens when something fails.
- [docs/design-choices.md](docs/design-choices.md): the main choices, the alternatives and why.
- [docs/testing.md](docs/testing.md): the tests, how to run them and what the load tests showed.
- [docs/test_results.md](docs/test_results.md): the results of my last run, with an analysis of the load tests.
- [docs/openapi.yaml](docs/openapi.yaml): the API specification.

## How it works

    Client --> nginx --> book-review-api --> MariaDB <-- book-review-enricher --> Open Library
                               |                                ^
                               +----------> RabbitMQ -----------+

- nginx receives the requests and limits how many each client can send.
- book-review-api validates a new review, saves it and answers at once with
  '202 Accepted' and the ID of the review.
- book-review-enricher fetches the book data from Open Library in the
  background and completes the review.

While a review is being processed, 'GET /review/{id}' answers '202'; once it
is ready it answers '200' with the book data. The two services share a
MariaDB database and pass tasks through RabbitMQ, using a transactional
outbox so that no accepted review is lost.

## Running it

You only need Docker, with Docker Compose. On macOS or Linux:

    ./run.sh up

On Windows, from PowerShell ('run.ps1' has the same commands as 'run.sh'):

    .\run.ps1 up

I could not try it on Windows itself: I ran every command with PowerShell 7 on
Linux. If it gives problems, 'docker compose up -d --build --wait' starts the
system as well.

When it is ready, the API is at http://localhost:8080 and the RabbitMQ console
at http://localhost:15672 (user 'admin', password in '.env').

    ./run.sh up                 build and start everything
    ./run.sh down               stop everything, keeping the data
    ./run.sh reset              stop everything and delete the data
    ./run.sh seed               load sample books and reviews
    ./run.sh clean              empty the tables and the queues
    ./run.sh help               all the commands

## Docker Compose files

There are three files. The script picks the right ones for each command, so
knowing them matters only to run Docker Compose by hand.

- docker-compose.yaml is the whole system: nginx, the two services, MariaDB
  and RabbitMQ. Only nginx (port 8080) and the RabbitMQ console (port 15672)
  are published, and only on localhost. It is the file used by './run.sh up'
  and by a plain 'docker compose up'.

- docker-compose.e2e.yaml is added on top of it for the end-to-end tests. It
  adds WireMock, which takes the place of Open Library, and the Robot
  Framework container that runs the tests, and points the two services to
  WireMock.

- docker-compose.load.yaml does the same for the load tests, with JMeter
  instead of Robot Framework and a small container that records CPU and
  memory and, in one scenario, stops RabbitMQ.

The two test files run as separate Compose projects, with their own
containers and data, and publish no port, so the tests never touch the
system you are using. The end-to-end tests can run while it is up; for the
load tests it is better to stop it first, since they need a lot of memory. In
short, this is what './run.sh e2e' does:

    docker compose -p book-review-e2e -f docker-compose.yaml -f docker-compose.e2e.yaml up -d --build --wait
    docker compose -p book-review-e2e -f docker-compose.yaml -f docker-compose.e2e.yaml run --rm robot
    docker compose -p book-review-e2e -f docker-compose.yaml -f docker-compose.e2e.yaml down -v

## Trying it out

With the system running, load the sample data and start the client:

    ./run.sh seed
    ./client.sh

On Windows, '.\client.ps1'. The client lists the actions (search, create,
read, update and delete a review, check the health), asks for what each one
needs and prints the whole answer: status, headers and body. It remembers the
ID of the last review created, so reading, updating and deleting it only takes
Enter.

'seed' adds ten well-known books and fifteen reviews, with IDs from
'01934b00-0000-7000-8000-000000000001' to '01934b00-0000-7000-8000-000000000015'.
The last one is a review of a book that no longer exists, to show a failed
review. The book data was copied from Open Library, so new reviews of these
books are completed almost at once.

Every search result has an 'id', such as 'OL262421W', to use when creating a
review. A new review answers '202'; reading it gives '202' while the book data
is being fetched, then '200'. More than ten new reviews in a row show the
limit set by nginx: the answer becomes '429'. Searches are slower to show it,
since each one waits its turn towards Open Library, about two seconds.

The complete API, with every field and error, is in docs/openapi.yaml, which
can be opened in https://editor.swagger.io or imported into Postman.

## Configuration

Everything is in the '.env' file, with a comment for each value. The most
useful ones:

- OPENLIBRARY_USER_AGENT: with a contact in it, Open Library allows three
  requests per second instead of one, and the rate limits can be raised.
- The limits for each client in nginx, and the limits, timeouts and circuit
  breaker settings for the calls to Open Library.
- ENRICHER_BOOK_CACHE_TTL: how long a stored book is used before it is fetched
  again (7 days).
- API_MAX_PENDING_BOOKS: how many new books can wait to be checked in the
  background when Open Library is too busy to be asked at once (1000). Beyond
  that, reviews of new books get '503'.
- API_MAX_REQUESTS_IN_PROGRESS: how many requests the API handles at once
  (500). Beyond that it answers '503' at once instead of running out of
  memory.
- The CPU and memory limits of the containers.

RabbitMQ has one user for each service, which can only do what that service
needs, and an administrator used only by the console and the tests. The
credentials in '.env' are only meant for running the project locally.

## Resource limits

Each container has a CPU and a memory limit, and Docker restarts a container
that stops. I chose the limits after measuring the containers under load: at
the load the service can keep up with they use a small part of their memory,
and the API comes close to its limit only when overloaded, with 500 requests
in progress. Two details make the limits work well:

- GOMEMLIMIT tells the Go garbage collector the memory limit, so it works
  harder near the limit instead of the process being killed.
- 'rabbitmq/rabbitmq.conf' tells RabbitMQ the limit of its container, so it
  stops accepting messages at 60% of it instead of being killed.

I set only limits, not reservations: on a single machine a reservation does
not work like a Kubernetes request, it only becomes a soft limit.

## Tests

    ./run.sh test                unit tests
    ./run.sh test-integration    unit and integration tests, against real MariaDB and RabbitMQ
    ./run.sh e2e                 end-to-end tests of the whole system (Robot Framework)
    ./run.sh load <scenario>     load tests with JMeter: stress-test [mixed|reads|writes], one-hour or rabbitmq-outage
    ./run.sh lint                golangci-lint

Everything runs in containers. The end-to-end and load tests start their own
copy of the system, with Open Library replaced by WireMock, so no test calls
the real Open Library. All the tests pass: how they work is in
docs/testing.md, and the results of my last run in docs/test_results.md. With
its current limits the service takes about 1600 requests per second of mixed
traffic.

## Project structure

    book-review-api/          the HTTP API and the outbox relay (Go), with the database schema
    book-review-enricher/     the background enricher (Go)
    nginx/                    nginx configuration: the limits for each client
    rabbitmq/                 the queues RabbitMQ creates at start-up, and its memory setting
    tests/e2e/                end-to-end tests (Robot Framework)
    tests/load/               load tests (JMeter)
    tests/sample-data.sql     the sample data loaded by './run.sh seed'
    docs/                     documentation
    docker-compose*.yaml      the system, plus the additions for the end-to-end and load tests
    .env                      configuration
    run.sh, run.ps1           start the system and run the tests
    client.sh, client.ps1     an interactive client to try the API

The Go unit and integration tests are next to the code, in the '_test.go'
files, as usual in Go: they are never compiled into the services.
