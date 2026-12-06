#!/bin/sh
# Runs after a load test. Waits until the enricher has processed every
# accepted review, checks the outcome and writes it to result.txt.
set -eu
cd "$RESULTS"

db() {
    docker exec "$PROJECT-mariadb-1" sh -c 'MYSQL_PWD="$MARIADB_PASSWORD" mariadb -u"$MARIADB_USER" "$MARIADB_DATABASE" -N -e "$0"' "$1"
}
pending() {
    db "SELECT (SELECT COUNT(*) FROM book_reviews WHERE status = 'PROCESSING') + (SELECT COUNT(*) FROM outbox_messages)"
}

waited=0
while [ "$(pending)" -gt 0 ] && [ "$waited" -lt 300 ]; do
    sleep 5
    waited=$((waited + 5))
done

# The JMeter report has one value per line, grouped by request.
requests() {
    awk -F' : ' '
        /"transaction"/ { gsub(/[",]/, "", $2); name = $2 }
        /"(sampleCount|errorCount|meanResTime|pct2ResTime|pct3ResTime|maxResTime|throughput)"/ {
            gsub(/[" ,]/, "", $1); gsub(/,/, "", $2); value[name, $1] = $2
            if (!(name in seen) && name != "Total") { seen[name] = 1; order[++n] = name }
        }
        END {
            printf "  %-26s %8s %7s %8s %8s %8s %8s\n", "", "count", "errors", "mean", "95%", "99%", "max"
            order[++n] = "Total"
            for (i = 1; i <= n; i++) {
                k = order[i]
                printf "  %-26s %8d %7d %8.0f %8.0f %8.0f %8.0f\n", (k == "Total" ? "all requests" : k),
                    value[k, "sampleCount"], value[k, "errorCount"], value[k, "meanResTime"],
                    value[k, "pct2ResTime"], value[k, "pct3ResTime"], value[k, "maxResTime"]
            }
        }' report/statistics.json
}
total() {
    sed -n '/"Total"/,/}/p' report/statistics.json | sed -n "s/.*\"$1\" *: *\([0-9.]*\).*/\1/p"
}

# Users, start and end come from the JMeter results. Lines with quoted text
# (failure messages) are skipped: they may contain commas.
load=$(awk -F, 'NR > 1 && !/"/ {
        if (!first || $1 < first) first = $1
        if ($1 > last) last = $1
        if ($13 > users) users = $13
    }
    END { printf "%d %d %d", users, first / 1000, last / 1000 }' results.jtl)
users=${load%% *}
start=$(echo "$load" | cut -d' ' -f2)
end=$(echo "$load" | cut -d' ' -f3)

# Memory in MiB: average of the first and of the last 5 minutes, and the highest.
memory() {
    awk -F, 'NR > 1 {
            v = $4 + 0
            if ($4 ~ /GiB/) v *= 1024; else if ($4 ~ /KiB/) v /= 1024; else if ($4 ~ /[0-9]B$/) v /= 1048576
            n[$2]++; mem[$2, n[$2]] = v; if (v > top[$2]) top[$2] = v; cpu[$2] += $3
            if (!($2 in seen)) { seen[$2] = 1; order[++count] = $2 }
        }
        END {
            printf "  %-22s %12s %12s %9s %9s\n", "", "first 5 min", "last 5 min", "highest", "CPU"
            for (i = 1; i <= count; i++) {
                c = order[i]; k = (n[c] < 30 ? n[c] : 30); a = 0; b = 0
                for (j = 1; j <= k; j++) { a += mem[c, j]; b += mem[c, n[c] - k + j] }
                printf "  %-22s %8.0f MiB %8.0f MiB %5.0f MiB %8.1f%%\n", c, a / k, b / k, top[c], cpu[c] / n[c]
            }
        }' docker-stats.csv
}

errors=$(total errorCount)
busy=$(grep -c ',503,Service Unavailable,' results.jtl || true)
completed=$(db "SELECT COUNT(*) FROM book_reviews WHERE status = 'COMPLETED'")
failed=$(db "SELECT COUNT(*) FROM book_reviews WHERE status = 'FAILED'")
processing=$(db "SELECT COUNT(*) FROM book_reviews WHERE status = 'PROCESSING'")
outbox=$(db "SELECT COUNT(*) FROM outbox_messages")
dead=$(docker exec "$PROJECT-rabbitmq-1" rabbitmqctl -q list_queues name messages | awk '$1 == "enrich-review.dlq" {print $2}')
restarts=$(for name in book-review-api book-review-enricher mariadb rabbitmq; do
    docker inspect -f "{{.RestartCount}} {{.State.OOMKilled}} $name" "$PROJECT-$name-1"
done | awk '$1 != 0 || $2 != "false" {printf "%s ", $3}')

check() {
    if [ "$1" = true ]; then echo "  ok      $2"; else echo "  FAILED  $2"; fi
}
checks=$(
    check "$([ "$errors" = 0 ] && echo true)" "every request got the expected answer ($errors unexpected)"
    check "$([ "$completed" -gt 0 ] && echo true)" "reviews were completed ($completed)"
    check "$([ "$processing" = 0 ] && [ "$outbox" = 0 ] && echo true)" "no review left in processing and no message left in the outbox ($processing, $outbox)"
    check "$([ "$dead" = 0 ] && echo true)" "no message in the dead-letter queue ($dead)"
    check "$([ -z "$restarts" ] && echo true)" "no container restarted or killed for lack of memory${restarts:+ ($restarts)}"
)
case "$checks" in *FAILED*) outcome=FAILED ;; *) outcome=PASSED ;; esac

{
    echo "Load test: $SCENARIO"
    echo "Result: $outcome"
    echo
    echo "$users users for $(( (end - start + 30) / 60 )) minutes, from $(date -u -d "@$start" +%H:%M) to $(date -u -d "@$end" +%H:%M) UTC."
    echo "$(total sampleCount) requests, $(total throughput | cut -d. -f1) per second."
    echo
    echo "Checks:"
    echo "$checks"
    echo
    echo "Answer times in milliseconds, for each kind of request:"
    requests
    echo
    echo "Answers 503 because ten calls to Open Library were already in progress: $busy."
    echo "They are expected under load and are not counted as unexpected."
    echo
    echo "Reviews when all the work was done ($waited seconds after the end of the load):"
    echo "  completed $completed, failed $failed, still processing $processing"
    echo "  messages left in the outbox $outbox, messages in the dead-letter queue $dead"
    echo
    echo "Memory and average CPU of each container (one CPU = 100%):"
    memory
} > result.txt
cat result.txt
[ "$outcome" = PASSED ]
