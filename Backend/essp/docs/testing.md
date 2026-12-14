# Running integration tests

Some tests (`internal/modules/payment/integration_test.go`) need a real
PostgreSQL. There are two ways to provide one.

## Default: testcontainers (needs Docker on this machine)

```bash
go test ./internal/...
```

The payment integration tests start a `postgres:16-alpine` container through
testcontainers. On a machine without Docker (for example stock Windows without
a Docker engine) they fail with `rootless Docker is not supported on Windows`.

## Without Docker: point at a migrated PostgreSQL

Use any reachable PostgreSQL where you can create one database. The test
creates its own schema? No: the schema must already exist, so apply the goose
migrations once.

1. Create the test database on the server (owner must match the user in
   `ESSP_TEST_DB_USER`):

   ```bash
   docker exec postgres psql -U postgres -c "CREATE DATABASE essp_test OWNER essp;"
   ```

2. Apply migrations to it once:

   ```bash
   goose -dir migrations postgres \
     "postgresql://essp:PASSWORD@HOST:5432/essp_test?sslmode=disable" up
   ```

3. Run the tests with the external DB variables:

   ```bash
   ESSP_TEST_DB_HOST=192.168.1.100 \
   ESSP_TEST_DB_PORT=5432 \
   ESSP_TEST_DB_USER=essp \
   ESSP_TEST_DB_PASSWORD=... \
   ESSP_TEST_DB_NAME=essp_test \
     go test ./internal/...
   ```

   On PowerShell:

   ```powershell
   $env:ESSP_TEST_DB_HOST="192.168.1.100"
   $env:ESSP_TEST_DB_USER="essp"
   $env:ESSP_TEST_DB_PASSWORD="..."
   $env:ESSP_TEST_DB_NAME="essp_test"
   go test ./internal/...
   ```

Each test run truncates `payment_transactions`, `transaction_events` and
`transactions` (with `CASCADE`) before and after, so runs do not interfere.

If `ESSP_TEST_DB_HOST` is set without `ESSP_TEST_DB_NAME`, the tests skip with a
message rather than guessing a database.