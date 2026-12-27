#!/bin/sh
set -e

./app migrate --force

if [ "${REVERB_ENABLED:-true}" = "true" ]; then
    ./app reverb:start &
fi

exec ./app serve
