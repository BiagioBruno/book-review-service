#!/bin/sh
# Runs after a load test. Waits until the enricher has processed every
# accepted review, checks the outcome and writes it to result.txt. For the
# stress test it also measures each step against the criteria of
# stress-test.conf.
set -eu
cd "$RESULTS"
drain=300
stress=false
case "$SCENARIO" in
    stress-test-*)
        stress=true
        # shellcheck disable=SC1091 # mounted in the container, next to this script
        . /load/stress-test.conf
        profile "${SCENARIO#stress-test-}"
        drain=$DRAIN_SECONDS
        ;;
esac

db() {
    docker exec "$PROJECT-mariadb-1" sh -c 'MYSQL_PWD="$MARIADB_PASSWORD" mariadb -u"$MARIADB_USER" "$MARIADB_DATABASE" -N -e "$0"' "$1"
}
# Reviews of new books wait for Open Library, which allows one call every two
# seconds: they are counted apart, and not waited for.
waiting_sql="FROM book_reviews r JOIN cached_books b USING (openlibrary_work_id)
    WHERE r.status = 'PROCESSING' AND b.enriched_at IS NULL"
pending() {
    db "SELECT (SELECT COUNT(*) FROM book_reviews WHERE status = 'PROCESSING')
        - (SELECT COUNT(*) $waiting_sql) + (SELECT COUNT(*) FROM outbox_messages)"
}

left=$(pending)
waited=0
while [ "$(pending)" -gt 0 ] && [ "$waited" -lt "$drain" ]; do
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

# In the JMeter results a failure message may contain commas and span several
# lines: only lines that start with a time are read, without the quoted text.
load=$(awk -F, '/^[0-9]+,/ {
        gsub(/"[^"]*"/, "")
        if (!first || $1 < first) first = $1
        if ($1 > last) last = $1
    }
    END { printf "%d %d", first / 1000, last / 1000 }' results.jtl)
start=${load% *}
end=${load#* }

# Memory in MiB: average of the first and of the last 5 minutes, the highest
# and the limit. CPU in CPUs: average, highest and limit, and the share of
# periods in which the limit held the container back.
resources() {
    awk -F, 'NR > 1 {
            v = $4 + 0
            if ($4 ~ /GiB/) v *= 1024; else if ($4 ~ /KiB/) v /= 1024; else if ($4 ~ /[0-9]B$/) v /= 1048576
            c = $2; n[c]++; mem[c, n[c]] = v; if (v > top[c]) top[c] = v
            cpu[c] += $3; if ($3 + 0 > peak[c]) peak[c] = $3 + 0
            limit[c] = $7; cpus[c] = $6
            if (!(c in p0)) { p0[c] = $8; t0[c] = $9 }
            p1[c] = $8; t1[c] = $9
            if (!(c in seen)) { seen[c] = 1; order[++count] = c }
        }
        END {
            printf "  %-22s %-35s   %s\n", "", "memory (MiB)", "CPU (CPUs)"
            printf "  %-22s %8s %8s %8s %8s   %8s %8s %8s %10s\n", "",
                "first 5m", "last 5m", "highest", "limit", "average", "highest", "limit", "throttled"
            for (i = 1; i <= count; i++) {
                c = order[i]; k = (n[c] < 30 ? n[c] : 30); a = 0; b = 0
                for (j = 1; j <= k; j++) { a += mem[c, j]; b += mem[c, n[c] - k + j] }
                l = limit[c]; sub(/MiB$/, "", l); if (l ~ /GiB$/) { sub(/GiB$/, "", l); l *= 1024 }
                throttled = (p1[c] > p0[c] ? sprintf("%.1f%%", 100 * (t1[c] - t0[c]) / (p1[c] - p0[c])) : "-")
                printf "  %-22s %8.0f %8.0f %8.0f %8.0f   %8.2f %8.2f %8s %10s\n", c, a / k, b / k, top[c], l,
                    cpu[c] / n[c] / 100, peak[c] / 100, (cpus[c] > 0 ? sprintf("%.2f", cpus[c] / 100) : "none"), throttled
            }
        }' docker-stats.csv
}

# Stress test: one line per step with what was asked, what the service
# did and whether the step met the criteria, then the capacity.
steps() {
    t0=$(awk -F, '/^[0-9]+,/ { gsub(/"[^"]*"/, ""); if (!t || $1 < t) t = $1 } END { printf "%d", t / 1000 }' results.jtl)
    # Each request as "step, answer time, unexpected, 503, calls Open Library",
    # sorted by step and time.
    awk -F, -v t0="$t0" -v warmup="$WARMUP_SECONDS" -v span="$STEP_SECONDS" -v count="$(echo "$STEPS" | wc -w)" '/^[0-9]+,/ {
            gsub(/"[^"]*"/, "")
            x = $1 / 1000 - t0 - warmup
            if (x < 0) next
            s = int(x / span) + 1
            if (s > count) s = count
            print s, $2, ($8 == "false"), ($4 == 503), ($3 == "GET /book/search" || $3 == "POST /review new book")
        }' results.jtl | sort -n -k1,1 -k2,2 |
    awk -F'[ ,]' -v t0="$t0" -v warmup="$WARMUP_SECONDS" -v span="$STEP_SECONDS" -v steps="$STEPS" \
        -v min_rate="$MIN_RATE_PERCENT" -v max_p99="$MAX_P99_MS" -v max_errors="$MAX_ERROR_PERCENT" -v max_cpu="$MAX_CPU_PERCENT" \
        -v max_backlog="$MAX_BACKLOG" '
        function step_of(epoch) { return (epoch < t0 + warmup ? 0 : int((epoch - t0 - warmup) / span) + 1) }
        BEGIN { n = split(steps, asked, " ") }
        FILENAME == "-" {
            # The answer times of searches and new books depend on Open Library: not in the p99.
            s = $1; got[s]++; unexpected[s] += $3; busy[s] += $4
            if (!$5) { own[s]++; time[s, own[s]] = $2 }
            next
        }
        FILENAME == "docker-stats.csv" {
            if (FNR == 1) next
            s = step_of($5); if (s < 1 || s > n) next
            c = $2; sum[s, c] += $3; samples[s, c]++; limit[c] = $6; names[c] = 1
            if (!((s, c) in p0)) { p0[s, c] = $8; t0c[s, c] = $9 }
            p1[s, c] = $8; t1[s, c] = $9
            next
        }
        FILENAME == "backlog.csv" {
            if (FNR == 1) next
            s = step_of($2); if (s >= 1 && s <= n) backlog[s] = $3 + $4
        }
        END {
            printf "  %4s %6s %6s %7s %7s %6s %7s   %-26s %-26s %s\n", "step", "asked", "got", "p99 ms", "errors",
                "503", "backlog", "busiest container (CPU)", "most throttled", "result"
            capacity = 0; failed = 0
            for (s = 1; s <= n; s++) {
                if (!got[s]) { printf "  %4d %6d   no requests\n", s, asked[s]; continue }
                rate = got[s] / span
                p99 = (own[s] ? time[s, int(own[s] * 0.99 + 0.99)] : 0)
                errors = 100 * unexpected[s] / got[s] # a 503 is unexpected too
                top = "-"; top_pct = 0; tool = ""; thr = "-"; thr_pct = 0
                for (c in names) {
                    if (!samples[s, c] || limit[c] == 0) continue
                    pct = 100 * sum[s, c] / samples[s, c] / limit[c]
                    if (c == "jmeter" || c == "wiremock") { if (pct > max_cpu) tool = tool " " c; continue }
                    if (pct > top_pct) { top_pct = pct; top = c }
                    if (p1[s, c] > p0[s, c]) {
                        t = 100 * (t1[s, c] - t0c[s, c]) / (p1[s, c] - p0[s, c])
                        if (t > thr_pct) { thr_pct = t; thr = c }
                    }
                }
                why = ""
                if (rate < asked[s] * min_rate / 100) why = why ", rate"
                if (p99 > max_p99) why = why ", p99"
                if (errors > max_errors) why = why ", errors"
                if (top_pct > max_cpu) why = why ", CPU of " top
                if (backlog[s] > max_backlog) why = why ", backlog"
                result = (why == "" ? "ok" : "failed: " substr(why, 3))
                if (tool != "") result = result " (busy test tool:" tool ")"
                if (why == "" && !failed) capacity = asked[s]
                if (why != "" && !failed) { failed = s; failed_why = substr(why, 3) }
                printf "  %4d %6d %6.0f %7d %6.1f%% %5.1f%% %7s   %-26s %-26s %s\n", s, asked[s], rate, p99, errors,
                    100 * busy[s] / got[s], backlog[s], sprintf("%s %.0f%%", top, top_pct),
                    (thr == "-" ? "-" : sprintf("%s %.1f%%", thr, thr_pct)), result
            }
            print ""
            if (capacity) printf "Capacity: %d requests per second, the last step that met every criterion.\n", capacity
            else print "Capacity: below the first step, which did not meet the criteria."
            if (failed) printf "The first step that failed asked for %d requests per second: %s.\n", asked[failed], failed_why
            else print "Every step met the criteria: the limit is above the last one."
        }' - docker-stats.csv backlog.csv
}

errors=$(total errorCount)
# The reviews stored before the test are dated 2000 and not counted.
completed=$(db "SELECT COUNT(*) FROM book_reviews WHERE status = 'COMPLETED' AND created_at > '2001-01-01'")
failed=$(db "SELECT COUNT(*) FROM book_reviews WHERE status = 'FAILED' AND created_at > '2001-01-01'")
waiting=$(db "SELECT COUNT(*) $waiting_sql")
books=$(db "SELECT COUNT(DISTINCT b.openlibrary_work_id) $waiting_sql")
processing=$(( $(db "SELECT COUNT(*) FROM book_reviews WHERE status = 'PROCESSING'") - waiting ))
outbox=$(db "SELECT COUNT(*) FROM outbox_messages")
dead=$(docker exec "$PROJECT-rabbitmq-1" rabbitmqctl -q list_queues name messages | awk '$1 == "enrich-review.dlq" {print $2}')
restarts=$(for name in book-review-api book-review-enricher mariadb rabbitmq nginx; do
    docker inspect -f "{{.RestartCount}} {{.State.OOMKilled}} $name" "$PROJECT-$name-1"
done | awk '$1 != 0 || $2 != "false" {printf "%s ", $3}')

check() {
    if [ "$1" = true ]; then echo "  ok      $2"; else echo "  FAILED  $2"; fi
}
checks=$(
    # Under the stress test, errors are expected in the last steps: they are measured per step.
    if [ "$stress" = false ]; then
        check "$([ "$errors" = 0 ] && echo true)" "every request got the expected answer ($errors unexpected)"
    fi
    # Read-only traffic creates no reviews.
    if [ "$(total sampleCount)" != "$(requests | awk '$1 == "GET" && $2 == "/review/{id}" { print $3 }')" ]; then
        check "$([ "$completed" -gt 0 ] && echo true)" "reviews were completed ($completed)"
    fi
    check "$([ "$processing" = 0 ] && [ "$outbox" = 0 ] && echo true)" "no review of a stored book left in processing and no message left in the outbox ($processing, $outbox)"
    check "$([ "$dead" = 0 ] && echo true)" "no message in the dead-letter queue ($dead)"
    check "$([ -z "$restarts" ] && echo true)" "no container restarted or killed for lack of memory${restarts:+ ($restarts)}"
)
case "$checks" in *FAILED*) outcome=FAILED ;; *) outcome=PASSED ;; esac

{
    echo "Load test: $SCENARIO"
    echo "Result: $outcome"
    echo
    if [ "$stress" = true ]; then
        echo "Steps of $STEPS requests per second, $STEP_SECONDS seconds each, after $WARMUP_SECONDS seconds of warm-up;"
        echo "from $(date -u -d "@$start" +%H:%M) to $(date -u -d "@$end" +%H:%M) UTC, $(total sampleCount) requests."
    else
        echo "$(( (end - start + 30) / 60 )) minutes, from $(date -u -d "@$start" +%H:%M) to $(date -u -d "@$end" +%H:%M) UTC."
        echo "$(total sampleCount) requests, $(total throughput | cut -d. -f1) per second."
    fi
    echo
    echo "Checks:"
    echo "$checks"
    echo
    if [ "$stress" = true ]; then
        echo "A step passes with at least $MIN_RATE_PERCENT% of the rate asked, p99 within $MAX_P99_MS ms, unexpected answers"
        echo "within $MAX_ERROR_PERCENT%, every container of the service within $MAX_CPU_PERCENT% of its CPU limit, and a"
        echo "backlog within $MAX_BACKLOG: reviews in the outbox or in the main queue at the end of the step."
        echo "The p99 leaves out searches and new books, which wait for Open Library; 503 is their expected answer"
        echo "when Open Library cannot be called, and the 503 column shows its share of all requests."
        steps
        echo
    fi
    echo "Answer times in milliseconds, for each kind of request:"
    requests
    echo
    echo "Reviews when all the work was done ($waited seconds after the end of the load):"
    echo "  completed $completed, failed $failed, still processing $processing"
    echo "  $waiting reviews of $books new books still waiting for Open Library, which allows one call every two seconds"
    echo "  messages left in the outbox $outbox, messages in the dead-letter queue $dead"
    if [ "$waited" -gt 0 ]; then
        echo "  the enricher processed the $left reviews of stored books left at the end of the load at about $(awk "BEGIN { printf \"%.1f\", ($left - $processing - $outbox) / $waited }") per second"
    fi
    echo
    echo "Memory and CPU of each container:"
    resources
} > result.txt
cat result.txt
[ "$outcome" = PASSED ]
