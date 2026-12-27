#!/bin/sh
set -e

./app migrate --force

if [ "${REVERB_ENABLED:-true}" = "true" ]; then
    ./app reverb:start &
fi

if [ "${QUEUE_WORKER_ENABLED:-true}" = "true" ]; then
    ./app queue:work &
fi

exec ./app serve
