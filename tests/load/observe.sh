#!/bin/sh
# Runs next to JMeter during a load test. Every 10 seconds it records CPU and
# memory of the containers in docker-stats.csv. If RABBITMQ_OUTAGE_AT is set, it
# stops RabbitMQ that many seconds after the start, for RABBITMQ_OUTAGE_SECONDS.
set -eu
mkdir -p "$RESULTS"
stats="$RESULTS/docker-stats.csv"
events="$RESULTS/events.log"
echo "time,container,cpu,memory" > "$stats"
: > "$events"

log() { echo "$(date -u +%H:%M:%S) $*" >> "$events"; }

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
    docker stats --no-stream --format '{{.Name}},{{.CPUPerc}},{{.MemUsage}}' |
        grep "^$PROJECT-" | grep -v observer |
        sed "s/ \/ .*//; s/^$PROJECT-//; s/-1,/,/; s/-run-[0-9a-f]*,/,/; s/^/$now,/" >> "$stats" || true
    sleep 10
done
