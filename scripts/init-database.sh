#!/bin/bash

set -e

echo "Waiting for PostgreSQL to be ready..."

MAX_WAIT=30
WAIT_COUNT=0

while ! ping -c 1 -W 1 postgres &> /dev/null; do
    WAIT_COUNT=$((WAIT_COUNT+1))
    if [ $WAIT_COUNT -ge $MAX_WAIT ]; then
        echo "PostgreSQL not reachable after $MAX_WAIT seconds, exiting"
        exit 1
    fi
    echo "Waiting for PostgreSQL... ($WAIT_COUNT/$MAX_WAIT)"
    sleep 1
done

echo "PostgreSQL is reachable!"

echo "Checking if database 'subscriptions' exists..."
if !PGPASSWORD=password psql -h postgres -U postgres -lqt | cut -d \| -f 1 | grep -qw subscriptions; then
    echo "Creating database 'subscriptions'..."
    PGPASSWORD=password psql -h postgres -U postgres -c "CREATE DATABASE subscriptions WITH OWNER = postgres"
    echo "DATABASE 'subscriptions' created successfully."
else
    echo "Database 'subscriptions' already exists."
fi

echo "Database initialization completed!"