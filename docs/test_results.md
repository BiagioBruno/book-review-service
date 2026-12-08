# Test results

These are the results of the last time I ran every test, on 8 December 2026,
on my Mac with Docker Desktop (8 CPUs and 4 GB of memory). How each kind of
test works and how to run it is in docs/testing.md.

In short:

- unit tests: 76 passed out of 76;
- integration tests: 23 passed out of 23;
- end-to-end tests: 26 passed out of 26;
- load tests: the five runs passed;
- golangci-lint and shellcheck: no issues.

With its current limits (one CPU each for the API, MariaDB and RabbitMQ, half
a CPU for the enricher), the service takes about 1600 requests per second of
mixed traffic, 4000 reads per second, or 500 new reviews per second. The
details are below.

## Unit and integration tests

    ./run.sh test
    ./run.sh test-integration

All 76 unit tests and 23 integration tests passed, with the race detector on.
They take a few seconds and need only Docker, so the quickest way to see their
result is to run them. 'go test -v' lists each test, if more detail is wanted.

## End-to-end tests

    ./run.sh e2e

All 26 tests passed. Robot Framework writes its own reports, and the ones of
my last run are in the project:

- 'tests/e2e/results/report.html': the summary, with each test, its tags,
  its result and how long it took;
- 'tests/e2e/results/log.html': every step of every test, with the requests
  sent and the answers received. It is the place to look when a test fails.

Running the tests again replaces them.

## Load tests

    ./run.sh load stress-test            (mixed traffic)
    ./run.sh load stress-test reads
    ./run.sh load stress-test writes
    ./run.sh load rabbitmq-outage
    ./run.sh load one-hour

All five runs passed. Each one has its results in
'tests/load/results/<scenario>': 'result.txt' with the checks and the
numbers, and 'report/index.html', the JMeter report with charts over time.

Two things help reading the numbers. The limits towards Open Library are the
real ones, so the service makes about one search every two seconds and
fetches about one new book every four: the other searches get '503', and new
books wait in their queue up to 1000, then get '503' too. Those answers are
expected, and the 99th percentile below leaves searches and new books out,
since their time depends on Open Library. And a step of the stress test
passes only if every container stays under 80% of its CPU, to keep a margin:
the step after the capacity is often still served, but with no room left.

### Stress test: mixed traffic

80% reads, 5% searches, 10% new reviews (one in ten of a book never seen
before) and 5% updates, with the rate going up every two minutes. 963,000
requests:

    requests/s asked   got    99% (ms)   unexpected   busiest container
    800                797           3         0.0%   MariaDB, 28% of CPU
    1200              1198          16         0.0%   MariaDB, 35% of CPU
    1600              1598          66         0.0%   MariaDB, 49% of CPU
    2000              1999         825         0.6%   MariaDB, 94% of CPU
    2400              2408         436         0.9%   MariaDB, 78% of CPU

The capacity is 1600 requests per second, and MariaDB is the first limit: at
2000 it ran out of CPU, answers slowed down and reviews started to wait. The
API then reached its cap of 500 requests in progress and answered '503' to
the extra ones, which kept it alive and the answers short; that is why the
last step looks better than the one before. No container was restarted, all
86,732 reviews of stored books were completed, and nothing was left in the
outbox.

### Stress test: reads

Only reads of stored reviews. 2,403,000 requests:

    requests/s asked   got    99% (ms)   unexpected   busiest container
    2000              1997           2         0.0%   API, 44% of CPU
    3000              2997           2         0.0%   API, 59% of CPU
    4000              3997           2         0.0%   API, 77% of CPU
    5000              4998          39         0.0%   API, 90% of CPU
    6000              6010         288         3.1%   MariaDB, 101% of CPU

The capacity is 4000 reads per second, with 99% of the answers in 2
milliseconds. Above it the API's CPU is the first limit, then MariaDB's. At
6000 the extra requests got a quick '503', and nothing broke.

### Stress test: writes

Only new reviews of stored books. 243,000 requests:

    requests/s asked   got    99% (ms)   waiting at the end   busiest container
    200                199          65                   51   enricher, 30% of CPU
    300                300          50                  101   enricher, 36% of CPU
    400                400          28                  260   enricher, 51% of CPU
    500                499          11                  300   enricher, 75% of CPU
    600                602           4                    2   enricher, 81% of CPU

The capacity is 500 new reviews per second, and the enricher, with half a
CPU, is the first limit. Every review was completed while the load was still
running: the reviews waiting in the outbox and in the queue stayed at a few
hundred, a second of work or less.

### RabbitMQ outage

1100 requests per second of mixed traffic for 6 minutes, 396,000 requests,
with RabbitMQ stopped from minute 2 to minute 3:

    from     requests/s   mean (ms)   unexpected
    0:00           1088           2            0
    1:00           1122           2            0
    2:00           1089           1            0    RabbitMQ stopped
    2:30           1068           1            0    RabbitMQ stopped
    3:00           1150           2            0
    4:00           1101           2            0
    5:00           1060           2            0

Nothing changed for the clients. New reviews were saved with their task in
the outbox, which grew to about 4,400 tasks, and the API sent them in about
30 seconds once RabbitMQ was back. All 35,827 reviews of stored books were
completed.

### One hour at a steady load

1100 requests per second of mixed traffic for one hour, about 70% of the
capacity: 3,960,000 requests and 357,127 reviews completed, with no
unexpected answer. These are the averages of every ten minutes:

    from      requests/s   99% (ms)   API (MiB)   enricher (MiB)   MariaDB (MiB)   RabbitMQ (MiB)
    0 min           1096         14          12               11             180              221
    10 min          1095         12          14               13             189              228
    20 min          1101         12          14               13             196              223
    30 min          1102         16          14               13             204              232
    40 min          1098         13          14               13             211              224
    50 min          1106         12          14               13             218              226

Nothing drifted: the same rate and the same answer times all along, and the
two Go services kept the same memory from the start to the end. MariaDB grew
a little because it keeps the most used data in memory and the tables grew by
about 357,000 reviews, still far from its limit.

### What the numbers do not say

The load ran on one machine, together with JMeter, WireMock and the
databases, so the numbers show how the service behaves on this machine, not
on a real server. JMeter also called the API directly: through nginx, a single
client would be limited to 20 requests per second.

## Code checks

    ./run.sh lint

golangci-lint found no issues in either service. I also ran shellcheck on
run.sh, client.sh and the load test scripts, with no issues.
