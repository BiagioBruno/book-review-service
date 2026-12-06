# Testing

This document explains how I tested the service: what each kind of test
covers, how to run it and where to find the results. Every command runs in
Docker, so nothing else needs to be installed.

## Overview

I test at four levels, from the smallest piece of code to the whole system
under load:

- unit tests check the logic of each service on its own, in milliseconds;
- integration tests check the code that talks to MariaDB and RabbitMQ,
  against real ones;
- end-to-end tests use the whole system from the outside, as a client would;
- load tests send many requests for several minutes, to see how fast the
  system answers, whether it stays stable over time and how it behaves when
  RabbitMQ goes down under load.

On top of that, the code is checked with golangci-lint, and an interactive
client makes manual tests quick. The results of my last run are in
docs/test_results.md.

No test calls the real Open Library. It is slow and sometimes unreachable, and
its usage rules allow only one request per second, so tests would be slow,
unreliable and impolite.

## Unit tests

    ./run.sh test

They live next to the code, as usual in Go, and run with the race detector.
Everything outside the code under test (database, RabbitMQ, Open Library) is
replaced by small hand-written fakes.

The most important ones are:

- the validation rules of a review;
- the HTTP handlers: every status code, the error format and the headers;
- the Open Library client, against a fake HTTP server: timeouts, errors,
  the circuit breaker opening and closing, the rate limiter, and concurrent
  requests for the same book sharing one call;
- the enrichment logic, with one case for each situation: book already
  stored, stored copy too old, book missing on Open Library, Open Library
  down, review deleted in the meantime;
- the enricher's message handling: which messages are acknowledged, which go
  to a wait queue and which go to the dead-letter queue, including a panic.

## Integration tests

    ./run.sh test-integration

These run the unit tests too, plus the tests of the code that talks to MariaDB
and RabbitMQ. Each run starts fresh MariaDB and RabbitMQ containers with
testcontainers, loaded with the real schema and queue definitions, and removes
them at the end.

They prove what a fake cannot: that the review and its task are saved in one
transaction, that two outbox relays never send the same message, that a
message nobody can receive stays in the outbox, that a review deleted during
processing is not brought back, and that the enricher routes each message to
the right queue and finishes its work when it is stopped.

## End-to-end tests

    ./run.sh e2e

The end-to-end tests are written with Robot Framework. The script starts a
separate copy of the whole system, with Open Library replaced by WireMock,
runs the tests and removes everything at the end. The copy publishes no port
and uses its own data, so it can run while the normal system is up.

The tests only use the HTTP API, like a real client. Before each test, they
tell WireMock how Open Library should answer: for example, that it knows the
book when the API checks it, and no longer has it when the enricher fetches
it. WireMock also counts the calls it receives, which shows when the stored
copy of a book is used instead of calling Open Library.

All 22 tests are in one suite, 'tests/e2e/test_suite.robot'. Each test is
tagged with its area:

- environment checks that the test system is ready;
- reviews covers the normal flow: a review completed with the book data, the
  stored copy used for the second review of a book, unknown books and
  edition IDs rejected, invalid fields and malformed requests, deletion;
- search covers search results, pagination and invalid queries;
- concurrency covers an update and a deletion while a review is being
  processed, and a book that disappears from Open Library in the meantime;
- resilience covers the circuit breaker, a temporary error retried after 30
  seconds, RabbitMQ stopped while reviews keep arriving, and a corrupt message
  moved to the dead-letter queue;
- limits covers nginx in front of the API: requests pass through it, and a
  client sending too many new reviews gets '429'.

Most tests call the API directly, so the limits of nginx do not get in the
way; only the limits tests go through nginx. Every test has a short description of what it checks and why. The whole run
takes about a minute, half of it waiting for the 30-second retry.

The results are in 'tests/e2e/results': 'report.html' is the summary, and 'log.html'
shows every step of every test, with the requests and the answers.

To run only some tests, add the Robot Framework options, for example one
area or one test:

    ./run.sh e2e --include resilience
    ./run.sh e2e --test "Review Can Be Deleted"

The test that stops RabbitMQ needs the Robot Framework container to control
Docker, so it gets access to the Docker socket. This gives it control of
Docker on the machine, which is acceptable for a local test container but
would not be in a shared environment.

## Load tests

    ./run.sh load ramp-up
    ./run.sh load one-hour
    ./run.sh load rabbitmq-outage

The load tests use Apache JMeter, in a Docker image built from 'tests/load/Dockerfile'.
Like the end-to-end tests, they run against a separate copy of the system,
with Open Library replaced by WireMock and removed at the end. WireMock answers
every book with made-up data after 50 to 250 milliseconds, roughly like the
real Open Library on a good day, and its rate limit is lifted in this copy:
the point is to measure this service, not Open Library's usage rules. The
containers keep the same CPU and memory limits as the normal system. JMeter
calls the API directly, not through nginx: all its users come from one IP
address, and nginx would limit them as a single client.

The test plan is 'tests/load/book-reviews.jmx'. Every virtual user repeats what a
client does, with a short pause between requests:

- in one iteration out of five, a search;
- a new review of one of 2000 books, read back at once;
- one review out of ten is then updated, and one out of twenty deleted;
- in one iteration out of twenty, a review of a book that does not exist.

At first, most books are new, so many reviews need a call to Open Library to
check the book. Later almost every book is already stored, which is what a
real service would see most of the time.

There are three scenarios:

- ramp-up: from 0 to 100 users over 5 minutes, then 2 minutes at 100. It
  shows how answer times change as the load grows.
- one-hour: 30 users for one hour. It shows whether memory or answer times
  drift over time.
- rabbitmq-outage: 30 users for 6 minutes, with RabbitMQ stopped for one
  minute after two. It shows that reviews keep being accepted during the
  outage, thanks to the outbox, and are completed once RabbitMQ is back.

Each request checks the status code. The requests that call Open Library
can also get a '503' when ten calls are already in progress: that is the
bulkhead protecting the API, so it is accepted, and counted in the result.

Next to JMeter, a small container records the CPU and memory of every
container every ten seconds, and in the outage scenario it is the one that
stops and starts RabbitMQ. At the end, the script waits until every accepted
review has been processed and checks the outcome. A run passes when no answer
was unexpected, the reviews were completed, nothing is left in the outbox, in
processing or in the dead-letter queue, and no container was restarted.

The results of each scenario are in 'tests/load/results/<scenario>':

- 'result.txt': whether the run passed, each check with its outcome, the
  answer times of each kind of request, the reviews in each status at the
  end, and the memory and CPU of each container;
- 'report/index.html': the JMeter report, with answer times, throughput and
  errors over time and for each request;
- 'docker-stats.csv': CPU and memory of each container every ten seconds;
- 'events.log': when RabbitMQ was stopped and started.

The length and the number of users can be changed with JMeter properties,
for example for a quick run of one minute:

    ./run.sh load ramp-up -Jthreads=10 -Jrampup=10 -Jduration=60

### What the load tests showed

All three scenarios passed. The answer times stayed flat as the users grew
and over the whole hour, and RabbitMQ going down made no difference to the
clients. The numbers, minute by minute, and what they mean are in
docs/test_results.md.

## Code checks

    ./run.sh lint

golangci-lint checks both services with the usual linters plus a few that
catch common mistakes: unclosed HTTP bodies and SQL rows, wrong error
comparisons, requests without a context, and the security checks of gosec.

## Manual tests

With the system running ('./run.sh up'):

- './run.sh seed' loads ten real books and fifteen reviews, from
  'tests/sample-data.sql', with IDs from '01934b00-0000-7000-8000-000000000001'
  to '...000000000015'; the last one is a failed review.
- './client.sh' (or '.\client.ps1') lists the actions, asks for what each
  one needs, calls the API through nginx and prints the whole answer.
- './run.sh clean' empties the tables and the queues, while the containers
  keep running.
