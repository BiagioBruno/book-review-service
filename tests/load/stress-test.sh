#!/bin/sh
# Runs the stress test inside the JMeter container: turns the rates of
# stress-test.conf into a JMeter schedule and starts stress-test.jmx.
# The first argument is the kind of traffic; the others go to JMeter.
set -eu
# shellcheck disable=SC1091 # read from the working directory, /load
. ./stress-test.conf
profile "$1"
shift

# Each client sends this many requests, so the clients per minute are the
# requests per second times 60, divided by it.
per_client=10

# A constant rate of requests for some seconds.
constant() {
    clients=$(($1 * 60 / per_client))
    echo "rate($clients/min) random_arrivals($2 sec) rate($clients/min)"
}

schedule=""
if [ "$WARMUP_SECONDS" -gt 0 ]; then
    schedule=$(constant "$WARMUP_REQUESTS_PER_SECOND" "$WARMUP_SECONDS")
fi
for rate in $STEPS; do
    schedule="$schedule $(constant "$rate" "$STEP_SECONDS")"
done
# No new clients for the last seconds: the requests still in progress finish
# before JMeter stops.
schedule="$schedule pause(30 sec)"
echo "Schedule: $schedule"

# shellcheck disable=SC2086 # SHARES is a list of arguments
exec jmeter -n -t stress-test.jmx $SHARES -Jrequests_per_client="$per_client" -Jschedule="$schedule" "$@"
