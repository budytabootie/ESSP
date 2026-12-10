#!/bin/sh
set -e

# Wait for PostgreSQL to be ready
until pg_isready -h "${ESSP_DB_HOST}" -p "${ESSP_DB_PORT}" -U "${ESSP_DB_USER}" -d "${ESSP_DB_NAME}"; do
  echo "Waiting for PostgreSQL..."
  sleep 2
done

echo "PostgreSQL is ready. Running migrations..."

# Run goose migrations
goose -dir /app/migrations postgres "postgres://${ESSP_DB_USER}:${ESSP_DB_PASSWORD}@${ESSP_DB_HOST}:${ESSP_DB_PORT}/${ESSP_DB_NAME}?sslmode=disable" up

echo "Migrations completed successfully!"