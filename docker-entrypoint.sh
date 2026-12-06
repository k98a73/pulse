#!/bin/sh
# Single-container supervisor: HTTP server + queue worker + scheduler + Reverb.
# Cloud Run routes traffic to $PORT (8080); Reverb stays on REVERB_PORT.
set -e

./app migrate --force

./app queue:work &
(while true; do ./app schedule:run; sleep 60; done) &

if [ "${REVERB_ENABLED:-true}" = "true" ]; then
    ./app reverb:start &
fi

exec ./app serve
