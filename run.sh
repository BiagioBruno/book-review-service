#!/usr/bin/env bash
# One entry point for the common tasks. Run './run.sh help' for the list.
# Only Docker is needed: tests and lint run in containers too.
set -euo pipefail
cd "$(dirname "$0")"

projects=(book-review-api book-review-enricher)
queues=(enrich-review enrich-review.fetch enrich-review.retry.30s enrich-review.retry.2m enrich-review.retry.10m enrich-review.retry.1h enrich-review.dlq)
go_image=golang:1.27.4
lint_image=golangci/golangci-lint:v2.15.0
e2e=(docker compose -p book-review-e2e -f docker-compose.yaml -f docker-compose.e2e.yaml)
load=(docker compose -p book-review-load -f docker-compose.yaml -f docker-compose.load.yaml)

up() {
    docker compose up -d --build --wait
    echo
    echo "API:              http://localhost:8080 (try it with ./client.sh)"
    echo "RabbitMQ console: http://localhost:15672 (credentials in .env)"
}

# Runs SQL from stdin in the running MariaDB container, as the application user.
db() {
    docker compose exec -T mariadb sh -c 'MYSQL_PWD="$MARIADB_PASSWORD" mariadb -u"$MARIADB_USER" "$MARIADB_DATABASE"'
}

seed() {
    db < tests/sample-data.sql
    echo "Sample data loaded: 10 books, 15 reviews. Try ./client.sh, review 01934b00-0000-7000-8000-000000000001"
}

clean() {
    db <<'SQL'
DELETE FROM book_reviews;
DELETE FROM outbox_messages;
DELETE FROM cached_books;
SQL
    for queue in "${queues[@]}"; do
        docker compose exec -T rabbitmq rabbitmqctl -q purge_queue "$queue" >/dev/null
    done
    echo "Database tables and RabbitMQ queues emptied."
}

# Runs a command in a Go container, in the src folder of a project. Named
# volumes keep downloaded modules and build results between runs.
in_go_container() {
    local image=$1 project=$2
    shift 2
    docker run --rm \
        -v "$PWD":/work -v book-review-go-modules:/go -v book-review-go-build:/root/.cache \
        -v /var/run/docker.sock:/var/run/docker.sock \
        -w "/work/$project/src" "$image" "$@"
}

test_unit() {
    for project in "${projects[@]}"; do
        echo "== $project: unit tests"
        in_go_container "$go_image" "$project" go test -race ./...
    done
}

# Integration tests start their own MariaDB and RabbitMQ (testcontainers),
# through the Docker socket. They always run: cached results would hide a
# problem with those containers.
test_integration() {
    for project in "${projects[@]}"; do
        echo "== $project: unit and integration tests"
        in_go_container "$go_image" "$project" go test -race -count=1 -tags integration ./...
    done
}

lint() {
    for project in "${projects[@]}"; do
        echo "== $project: golangci-lint"
        in_go_container "$lint_image" "$project" golangci-lint run ./...
    done
}

# Starts a separate stack with WireMock in place of Open Library, runs the
# Robot Framework tests, and removes the stack. Extra arguments go to Robot,
# e.g. ./run.sh e2e --include search
e2e() {
    # robot is not started by up, so up --build would not build it.
    "${e2e[@]}" build robot
    "${e2e[@]}" up -d --build --wait
    local status=0
    if [ $# -gt 0 ]; then
        "${e2e[@]}" run --rm robot "$@" /e2e/test_suite.robot || status=$?
    else
        "${e2e[@]}" run --rm robot || status=$?
    fi
    "${e2e[@]}" down -v
    echo "Reports: tests/e2e/results/report.html and tests/e2e/results/log.html"
    return $status
}

# Starts a separate stack with WireMock in place of Open Library, runs one
# JMeter scenario against it, checks that every accepted review was processed,
# and removes the stack. Extra arguments go to JMeter, e.g. -Jschedule=...
load() {
    local scenario=${1:-} granularity=10000 outage=0 jmeter
    [ $# -gt 0 ] && shift
    case "$scenario" in
        one-hour) jmeter=(jmeter -n -t one-hour.jmx); granularity=60000 ;;
        rabbitmq-outage) jmeter=(jmeter -n -t rabbitmq-outage.jmx); outage=120 ;;
        # The kind of traffic comes next, mixed by default. The steps and the
        # criteria are in tests/load/stress-test.conf.
        stress-test)
            local traffic=mixed
            case "${1:-}" in mixed | reads | writes) traffic=$1; shift ;; esac
            scenario=stress-test-$traffic
            jmeter=(--entrypoint sh jmeter stress-test.sh "$traffic")
            ;;
        *)
            echo "Usage: ./run.sh load one-hour|rabbitmq-outage|stress-test [mixed|reads|writes] [jmeter args]" >&2
            return 1
            ;;
    esac
    local results=results/$scenario
    rm -rf "tests/load/$results"
    mkdir -p "tests/load/$results"
    export LOAD_SCENARIO=$scenario RABBITMQ_OUTAGE_AT=$outage

    # jmeter is not started by up, so up --build would not build it.
    "${load[@]}" build jmeter
    "${load[@]}" up -d --build --wait
    # Books and reviews stored before the test, as if the service had been running for a while.
    "${load[@]}" exec -T mariadb sh -c 'MYSQL_PWD="$MARIADB_PASSWORD" mariadb -u"$MARIADB_USER" "$MARIADB_DATABASE"' \
        < tests/load/load-data.sql
    "${load[@]}" up -d observer
    local status=0
    "${load[@]}" run --rm "${jmeter[@]}" "$@" \
        -Jjmeter.reportgenerator.overall_granularity="$granularity" \
        -l "$results/results.jtl" -j "$results/jmeter.log" -e -o "$results/report" || status=$?
    "${load[@]}" stop observer
    "${load[@]}" run --rm --entrypoint sh -e SCENARIO="$scenario" observer /load/check.sh || status=$?
    "${load[@]}" --profile load down -v
    echo "Result: tests/load/$results/result.txt, JMeter report: tests/load/$results/report/index.html"
    return $status
}

help() {
    cat <<'EOF'
Usage: ./run.sh <command>

  up                 build and start everything (API on http://localhost:8080)
  down               stop everything, keeping the data
  reset              stop everything and delete the data (the schema is created again on the next up)
  seed               load sample books and reviews into the running stack (no Open Library calls)
  clean              empty the database tables and the RabbitMQ queues; containers keep running
  test               unit tests of both services
  test-integration   unit and integration tests (they start their own MariaDB and RabbitMQ)
  e2e [robot args]   end-to-end tests with Robot Framework, Open Library replaced by WireMock
  load <scenario>    load test with JMeter, Open Library replaced by WireMock; scenarios:
                       stress-test [mixed|reads|writes]
                                         a fixed rate of requests, raised in steps until the service cannot
                                         keep up (settings in tests/load/stress-test.conf, about 10 minutes)
                       one-hour          1100 requests per second of mixed traffic for one hour
                       rabbitmq-outage   the same for 6 minutes, RabbitMQ stopped for 1 minute after 2
  lint               golangci-lint on both services
  help               show this list

Only Docker is needed. To try the API, use ./client.sh.
EOF
}

command=${1:-help}
[ $# -gt 0 ] && shift
case "$command" in
    up) up ;;
    down) docker compose down ;;
    reset) docker compose down -v ;;
    seed) seed ;;
    clean) clean ;;
    test) test_unit ;;
    test-integration) test_integration ;;
    e2e) e2e "$@" ;;
    load) load "$@" ;;
    lint) lint ;;
    help | -h | --help) help ;;
    *)
        echo "Unknown command: $command" >&2
        help >&2
        exit 1
        ;;
esac
