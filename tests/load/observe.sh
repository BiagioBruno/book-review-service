#!/bin/sh
# Runs next to JMeter during a load test. Every 10 seconds it records:
# - in docker-stats.csv, CPU and memory of each container with its limits,
#   and the counters of the periods in which its CPU limit held it back;
# - in backlog.csv, the tasks waiting in the outbox table, in the main queue
#   and in the fetch queue (books to fetch from Open Library).
# If RABBITMQ_OUTAGE_AT is set, it stops RabbitMQ that many seconds after the
# start, for RABBITMQ_OUTAGE_SECONDS.
set -eu
mkdir -p "$RESULTS"
stats="$RESULTS/docker-stats.csv"
backlog="$RESULTS/backlog.csv"
events="$RESULTS/events.log"
echo "time,container,cpu,memory,epoch,cpu_limit,memory_limit,periods,throttled" > "$stats"
echo "time,epoch,queue,outbox,fetch" > "$backlog"
: > "$events"

log() { echo "$(date -u +%H:%M:%S) $*" >> "$events"; }

db() {
    docker exec "$PROJECT-mariadb-1" sh -c 'MYSQL_PWD="$MARIADB_PASSWORD" mariadb -u"$MARIADB_USER" "$MARIADB_DATABASE" -N -e "$0"' "$1"
}

# Through the management API: rabbitmqctl would start a whole Erlang VM in the
# RabbitMQ container and show up in its CPU.
queue() {
    wget -qO- "http://$RABBITMQ_ADMIN_USER:$RABBITMQ_ADMIN_PASSWORD@rabbitmq:15672/api/queues/%2F/$1" |
        grep -o '"messages":[0-9]*' | head -n 1 | cut -d: -f2
}

if [ "$RABBITMQ_OUTAGE_AT" -gt 0 ]; then
    (
        sleep "$RABBITMQ_OUTAGE_AT"
        log "stopping RabbitMQ"
        docker stop "$PROJECT-rabbitmq-1" > /dev/null
        sleep "$RABBITMQ_OUTAGE_SECONDS"
        log "starting RabbitMQ"
        docker start "$PROJECT-rabbitmq-1" > /dev/null
    ) &
fi

log "observer started"
while true; do
    now=$(date -u +%H:%M:%S)
    epoch=$(date +%s)
    docker stats --no-stream --format '{{.Name}},{{.CPUPerc}},{{.MemUsage}}' |
        grep "^$PROJECT-" | grep -v observer |
        while IFS=, read -r name cpu memory; do
            cpus=$(docker inspect -f '{{.HostConfig.NanoCpus}}' "$name")
            throttling=$(docker exec "$name" cat /sys/fs/cgroup/cpu.stat 2> /dev/null |
                awk '$1 == "nr_periods" { p = $2 } $1 == "nr_throttled" { t = $2 } END { printf "%d,%d", p, t }')
            short=$(echo "$name" | sed "s/^$PROJECT-//; s/-1$//; s/-run-[0-9a-f]*$//")
            echo "$now,$short,$cpu,${memory%% / *},$epoch,$((cpus / 10000000)),${memory##* / },$throttling"
        done >> "$stats" || true
    echo "$now,$epoch,$(queue enrich-review || true),$(db 'SELECT COUNT(*) FROM outbox_messages' || true),$(queue enrich-review.fetch || true)" >> "$backlog"
    sleep 10
done
