#!/bin/sh
set -e

./app migrate --force

./app queue:work &
./app schedule:work &

if [ "${REVERB_ENABLED:-true}" = "true" ]; then
    ./app reverb:start &
fi

exec ./app serve
