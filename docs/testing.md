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

They live next to the code, as usual in Go.
Everything outside the code under test (database, RabbitMQ, Open Library) is
replaced by small hand-written fakes. The checks use testify.

## Integration tests

    ./run.sh test-integration

These run the unit tests too, plus the tests of the code that talks to MariaDB
and RabbitMQ. Each run starts fresh MariaDB and RabbitMQ containers with
testcontainers, loaded with the real schema and queue definitions, and removes
them at the end.

They prove what a fake cannot: that the review and its task are saved in one
transaction, that the new books waiting for a check are counted once each,
that two outbox relays never send the same message, that a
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

All 26 tests are in one suite, 'tests/e2e/test_suite.robot'. Each test is
tagged with its area:

- environment checks that the test system is ready;
- reviews covers the normal flow: a review completed with the book data, the
  stored copy used for the second review of a book, unknown books and
  edition IDs rejected, invalid fields and malformed requests, deletion;
- search covers search results, pagination and invalid queries;
- concurrency covers an update and a deletion while a review is being
  processed, a book that disappears from Open Library in the meantime, and
  slow fetches of new books that must not hold up the reviews of stored
  books;
- resilience covers the circuit breaker, reviews of new books accepted when
  Open Library is busy (completed later, or failed if the book does not
  exist) and refused when it is failing, a temporary error retried after 30
  seconds, RabbitMQ stopped while reviews keep arriving, and a corrupt message
  moved to the dead-letter queue;
- limits covers nginx in front of the API: requests pass through it, and a
  client sending too many new reviews gets '429'.

Most tests call the API directly, so the limits of nginx do not get in the
way; only the limits tests go through nginx. Every test has a short
description of what it checks and why. The whole run takes about a minute,
half of it waiting for the 30-second retry.

The results are in 'tests/e2e/results': 'report.html' is the summary, and
'log.html' shows every step of every test, with the requests and the answers.

To run only some tests, add the Robot Framework options, for example one
area or one test:

    ./run.sh e2e --include resilience
    ./run.sh e2e --test "Review Can Be Deleted"

The test that stops RabbitMQ needs the Robot Framework container to control
Docker, so it gets access to the Docker socket. This gives it control of
Docker on the machine, which is acceptable for a local test container but
would not be in a shared environment.

## Load tests

    ./run.sh load stress-test            (mixed traffic)
    ./run.sh load stress-test reads
    ./run.sh load stress-test writes
    ./run.sh load one-hour
    ./run.sh load rabbitmq-outage

The load tests use Apache JMeter, in a Docker image built from
'tests/load/Dockerfile'. Like the end-to-end tests, they run against a
separate copy of the system, with Open Library replaced by WireMock, which
answers after 50 to 400 milliseconds with made-up data. The containers keep
the same CPU and memory limits as the normal system, and the limits towards
Open Library are the real ones. JMeter calls the API directly: through nginx,
all its requests would be limited as a single client.

Before each test, 2000 books and 100,000 completed reviews are stored in the
database. New clients arrive at a fixed rate, whatever the answer times, and
each sends ten requests picked at random (one per client would ask JMeter to
start more threads a second than it can). There are three kinds of traffic:

- mixed, the default: 80% reads of a review, 5% searches, 9% new reviews of
  a stored book, 1% new reviews of a book never seen before, 5% updates;
- reads: only reads;
- writes: only new reviews of a stored book.

Searches and new books depend on Open Library, which the service may call
only once every two seconds. Beyond that a search gets '503', and a review
of a new book is accepted and checked later, until 1000 books are waiting,
then it gets '503' too. For these two requests '503' is an expected answer.

There are three scenarios:

- stress-test: the rate goes up in steps of two minutes, for one kind of
  traffic. The last step where the service keeps up is its capacity: at
  least 95% of the rate asked, 99% of the answers under 500 milliseconds
  (searches and new books aside, since they wait for Open Library), less than
  1% unexpected answers, every container under 80% of its CPU limit, and at
  most 2000 reviews waiting in the outbox or in the queue. The settings are
  in 'tests/load/stress-test.conf'.
- one-hour: 1100 requests per second of mixed traffic, about 70% of the
  capacity, for one hour, to see whether memory or answer times drift.
- rabbitmq-outage: the same traffic for 6 minutes, with RabbitMQ stopped for
  one minute after two: reviews must keep being accepted, thanks to the
  outbox, and be completed once RabbitMQ is back.

Next to JMeter, a small container ('tests/load/observe.sh') records every ten
seconds the CPU and memory of each container and the reviews waiting in the
outbox and in the queues; in the outage scenario it also stops and starts
RabbitMQ. At the end, the script waits for the reviews of stored books to be
completed and checks the outcome: no unexpected answer (in the stress test,
step by step), nothing left in the outbox or in the dead-letter queue, no
container restarted. The reviews of new books still waiting for Open Library
are counted, not waited for.

The results are in 'tests/load/results/<scenario>' (for the stress test,
'stress-test-<kind>'):

- 'result.txt': the outcome, each check, the steps of the stress test, the
  answer times of each kind of request, the reviews in each status and the
  memory and CPU of each container;
- 'report/index.html': the JMeter report, with answer times, throughput and
  errors over time;
- 'docker-stats.csv', 'backlog.csv' and 'events.log': what the observer
  recorded.

The rate can be changed with a JMeter property, for example for one minute at
100 requests per second (600 clients a minute, ten requests each):

    ./run.sh load one-hour -Jschedule="rate(600/min) random_arrivals(60 sec) pause(30 sec)"

### What the load tests showed

All five runs passed. With its current limits the service takes about 1600
requests per second of mixed traffic, 4000 reads per second or 500 new
reviews per second; the first limits are the CPU of MariaDB, of the API and
of the enricher. Above that the API answers '503' to the extra requests and
stays up. RabbitMQ going down made no difference to the clients, and nothing
drifted in an hour at 1100 requests per second. The numbers are in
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
