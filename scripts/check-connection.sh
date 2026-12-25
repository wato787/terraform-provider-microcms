#!/bin/sh
# Read literal KEY=value lines. Never execute the contents of .env.
set -eu
cd "$(dirname "$0")/.."
if [ -f .env ]; then
  while IFS= read -r line || [ -n "$line" ]; do
    case "$line" in
      MICROCMS_SERVICE_ID=*) : "${MICROCMS_SERVICE_ID:=${line#*=}}" ;;
      MICROCMS_API_KEY=*) : "${MICROCMS_API_KEY:=${line#*=}}" ;;
    esac
  done < .env
fi
: "${MICROCMS_SERVICE_ID:?set MICROCMS_SERVICE_ID in .env or environment}"
: "${MICROCMS_API_KEY:?set MICROCMS_API_KEY in .env or environment}"
export MICROCMS_SERVICE_ID MICROCMS_API_KEY
exec go test -tags live -count=1 -v -run '^TestLiveReadOnly$' ./internal/client
