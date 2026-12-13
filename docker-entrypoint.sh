#!/bin/sh
# Single-container supervisor: HTTP server + queue worker + scheduler + Reverb.
# Cloud Run routes traffic to $PORT (8080); Reverb stays on REVERB_PORT.
set -e

./app migrate --force

./app queue:work &
# Align runs to minute boundaries: schedule:run only starts tasks due in the
# current minute, so a fixed sleep 60 slowly drifts and eventually skips one.
(while true; do
    ./app schedule:run
    now=$(date +%s)
    sleep $(( (60 - now % 60) % 60 + 1 ))
done) &

if [ "${REVERB_ENABLED:-true}" = "true" ]; then
    ./app reverb:start &
fi

exec ./app serve
