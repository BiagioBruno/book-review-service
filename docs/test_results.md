# Test results

These are the results of the last time I ran every test, on 6 December 2026,
on my Mac with Docker Desktop (8 CPUs and 4 GB of memory). How each kind of
test works and how to run it is in docs/testing.md.

In short:

- unit tests: 67 passed out of 67;
- integration tests: 21 passed out of 21;
- end-to-end tests: 22 passed out of 22, both with run.sh and with run.ps1
  (PowerShell 7 on Linux);
- load tests: the three scenarios passed;
- golangci-lint and shellcheck: no issues.

## Unit and integration tests

    ./run.sh test
    ./run.sh test-integration

All 67 unit tests and 21 integration tests passed, with the race detector on.
They take a few seconds and need only Docker, so the quickest way to see their
result is to run them. 'go test -v' lists each test, if more detail is wanted.

## End-to-end tests

    ./run.sh e2e

All 22 tests passed, with run.sh and with run.ps1. Robot Framework writes its
own reports, and the ones of my last run are in the project:

- 'tests/e2e/results/report.html': the summary, with each test, its tags,
  its result and how long it took;
- 'tests/e2e/results/log.html': every step of every test, with the requests
  sent and the answers received. It is the place to look when a test fails.

Running the tests again replaces them.

## Load tests

    ./run.sh load ramp-up
    ./run.sh load rabbitmq-outage
    ./run.sh load one-hour

All three scenarios passed. Every request got the expected answer, every
accepted review was completed, nothing was left in the outbox or in the
dead-letter queue, and no container was restarted. Each scenario has its
results in 'tests/load/results/<scenario>': 'result.txt' with the checks and
the numbers, and 'report/index.html', the JMeter report with charts over time.

Two things help reading the numbers. JMeter's users pause between requests,
like real clients, so the number of requests per second depends on the
number of users. And WireMock, which takes the place of Open Library, answers
after 50 to 250 milliseconds on purpose, roughly like the real Open Library on
a good day: every request that calls it takes at least that long.

### Ramp-up: from 0 to 100 users

50,797 requests in 7 minutes. This is how the system answered as the users
grew, minute by minute:

    minute   users   requests/s   mean (ms)   95% (ms)   99% (ms)
    1           21           18          85        254        370
    2           41           55          63        247        368
    3           61           93          42        249        353
    4           81          133          31        238        374
    5          100          172          29        232        369
    6          100          189          29        230        365
    7          100          188          28        233        372

The requests per second grew with the users, while the answer times did not
grow at all: the limit was the number of users, not the service. At 100
users the API used about 17% of a CPU, and at most 18 MiB of memory, out of a
limit of one CPU and 256 MiB.

The answer times even went down, because of the cache. In the first minute
most books were new, and a new review had to check its book on Open Library:
it took 143 milliseconds on average. By the end almost every book was already
stored, and a new review took 8 to 10 milliseconds.

By kind of request, over the whole run:

- reading, updating and deleting a review took 1 to 2 milliseconds on
  average, and 12 at most for 99% of them;
- a new review took 22 milliseconds on average, with the slow ones being the
  first reviews of a book;
- a search took 253 milliseconds on average: searches are never stored, so
  each one waits for WireMock;
- a review of a book that does not exist took 152 milliseconds, the time for
  WireMock to answer that it does not know the book.

The bulkhead answered '503' only twice, out of 50,797 requests, when ten calls
to Open Library happened to be in progress at the same moment.

### RabbitMQ outage

30 users for 6 minutes, 19,019 requests. RabbitMQ was stopped from minute 2
to minute 3. These are the answer times every 30 seconds:

    from      requests/s   mean (ms)   errors
    0:00              27          91        0
    0:30              52          74        0
    1:00              54          61        0
    1:30              54          50        0
    2:00              56          44        0    RabbitMQ stopped
    2:30              55          46        0    RabbitMQ stopped
    3:00              56          38        0
    3:30              56          36        0
    4:00              56          29        0
    4:30              56          30        0
    5:00              57          29        0
    5:30              56          29        0

While RabbitMQ was stopped, nothing changed for the clients: no error, the
same answer times, the same number of requests. New reviews were saved with
their task in the outbox table, and the API sent the tasks once RabbitMQ was
back. In the end all 7,536 reviews were completed, and the outbox was empty.
The answer times go down over the run for the same reason as in the ramp-up:
more and more books are already stored.

### One hour at a steady load

30 users for one hour, 202,105 requests, about 56 per second, and 80,006
reviews completed. The point of this scenario is to see whether something
drifts over time: answer times that slowly grow, or memory that is never
given back. These are the averages of every ten minutes:

    from      requests/s   mean (ms)   99% (ms)   API (MiB)   enricher (MiB)   MariaDB (MiB)   RabbitMQ (MiB)
    0 min             53          37        367          15               10             153              217
    10 min            57          27        369          16               11             156              226
    20 min            57          27        366          15               11             158              226
    30 min            57          27        369          16               11             161              227
    40 min            57          27        369          16               11             165              230
    50 min            57          27        368          16               11             168              235

After the first ten minutes, when most books are still new, nothing moved:
the same requests per second and the same answer times, to the millisecond.
The two Go services kept the same memory from the start to the end, so
nothing is kept in memory request after request.

MariaDB and RabbitMQ grew a little, and both for a good reason. MariaDB keeps
the most used data in memory, and the tables grew by 80,000 reviews in the
hour. RabbitMQ grew by about 18 MiB; in an earlier run I looked at this in
detail, and the memory of the RabbitMQ process itself stays flat: what grows
is the cache of the files it writes to disk, which the operating system frees
when it needs the memory. Both are far from their limit of 1 GiB.

A new review took 9 milliseconds on average, and 5 after the first ten
minutes, since almost every book was already stored. The bulkhead answered
'503' twice in the whole hour, both in the first ten minutes.

### What the numbers do not say

The load ran on one machine, together with JMeter, WireMock and the
databases, so the numbers show how the service behaves, not the most it can
take. And the real Open Library allows one call per second, while WireMock
had no limit: with the real one, reviews of new books would wait their turn in
the queue, as described in docs/architecture.md, while the answers to the
clients would stay as fast.

## Code checks

    ./run.sh lint

golangci-lint found no issues in either service, and shellcheck found none in
run.sh, client.sh and the load test scripts.
