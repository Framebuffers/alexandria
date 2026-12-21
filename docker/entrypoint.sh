#!/bin/sh
set -e

# compose already waits for Postgres to be healthy; migrations are idempotent.
./app migrate --force

exec "$@"
