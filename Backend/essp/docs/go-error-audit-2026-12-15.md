# Go Error Handling Audit — Backend/essp

**Date:** 2026-12-15
**Skill:** `golang-error-handling` v1.3.1 (samber/cc-skills-golang)
**Mode:** audit, then fixed the same day.
**Scope:** `Backend/essp` — 76 `.go` files (non-test), all five categories.

---

## Resolution (2026-12-15)

All 7 findings fixed:

| # | Finding | Fix |
|---|---|---|
| 1 | Request logger middleware disabled | Re-enabled `router.Use(mw.Logger)` in `cmd/api/main.go`; verified `request completed` log lines appear. |
| 2 | 45 handlers leak `err.Error()` | `Handler.writeInternalError` (admin, 34 sites) and `handler.WriteInternalError` (modules, 13 sites) log the technical error and return "The request could not be completed". 0 raw 500-level leaks remain. |
| 3 | Scenario engine discards 4 lookup errors | Errors returned (wrapped `%w`); only `pgx.ErrNoRows` still falls through, as "not published yet" is expected. |
| 4 | `uuid.Parse` discarded in 3 handlers | Helper `parseUUID` was dead code and removed. |
| 5 | `context.Background()` in 3 handlers | Three handlers migrated to the existing `handler.ModuleProviderResolver` (which uses `r.Context()` and caches); the duplicated `getModuleProvider` was deleted. |
| 6 | Dead `MustParseUUID` panic helper | Removed (zero callers). |
| 7 | Webhook response read/marshal errors discarded | Now logged as warnings; comment states both steps are best-effort diagnostics. |

Verification: `go build ./internal/... ./cmd/...` and `go vet` clean; Go unit tests pass
(3 payment integration tests fail only because testcontainers needs Docker, which this
machine does not have); `npm run verify:ui` 22/22.

---

## Summary

| Category | Verdict | Findings |
|---|---|---|
| 1. Discarded errors (`_`) | FAIL | 3 real, 17 benign |
| 2. Wrapping & inspection | PASS | 47/47 `%w`; 7 `errors.Is`/`As` uses |
| 3. Single handling rule | PASS | 0 log-and-return pairs |
| 4. Panic / recover | PASS | 4 sites, all defensible; one dead helper to remove |
| 5. Structured logging | PARTIAL | slog used; request logger middleware disabled; 45 sites leak `err.Error()` to clients |

One new finding outside the five categories but under rule 14: **45 handlers return raw `err.Error()` to the HTTP client**.

---

## Category 1 — Discarded errors (`_`)

Rule 1: "Returned errors MUST always be checked — NEVER discard with `_`."

### 1. Scenario engine silently ignores version lookup failures — HIGH

`internal/core/scenario/engine.go:112,114,130,144`

```go
version, _ = e.repo.GetScenarioVersion(ctx, *tenantConfig.PinnedVersionID)
version, _ = e.repo.GetPublishedScenarioVersion(ctx, sc.ID)
```

Four lookups discard the error. If the repository fails (DB down, missing
version), `version` is nil and the engine proceeds with whatever the next
branch does — a simulation may run against the wrong or a nil scenario
definition instead of failing. This is the one place in the codebase where a
discarded error changes the outcome of a request.

**Why it matters:** a payment/shipping simulation returning a default response
because the scenario lookup failed is indistinguishable from a legitimate
simulation. The caller gets a 200 with the wrong behavior.

**Fix:** check the error; either return it (the engine can fail the
transaction with a clear reason) or, if "no version" is an expected case, use
`errors.Is(err, ErrNotFound)` to distinguish it from an infrastructure error.

### 2. Webhook response body read and marshal — LOW

`internal/core/webhook/engine.go:175,183`

```go
body, _ := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
encoded, _ := json.Marshal(string(body))
```

Both are best-effort recording of a webhook response. A read failure loses
diagnostic data but does not change delivery status. Acceptable if the intent
is "record what we can"; should be a comment saying so, not a bare `_`.

### 3. UUID parse in three module handlers — MEDIUM

`internal/modules/compliance/handler.go:176`, `internal/modules/customs/handler.go:176`,
`internal/modules/shipping/handler.go:177`

```go
id, _ := uuid.Parse(s)
```

A malformed UUID becomes the zero UUID, and the subsequent query silently
looks up `00000000-...`. The handler then returns "not found" instead of a
400 for a bad ID. Same code duplicated in three files (see DRY note below).

**Fix:** return 400 `INVALID_ID` on parse error, as `admin/handler.go` already
does everywhere else.

### Benign discards (not findings)

`_, _ = w.Write(...)` (adyen ×2, standard for HTTP writes),
`strconv.Atoi` on query params (`page`, `limit` default to 0 and are
normalized), `_ = h.service.RevokeAdminToken(...)` in logout (logout must
succeed regardless), `_, _ = db.Exec(...)` in `apply_rls` (idempotent DDL),
`_, _ = s.db.Exec(context.Background(), ...)` in `auth/service.go:89`
(unclear intent — worth a comment, not a defect).

---

## Category 2 — Wrapping and inspection — PASS

- **47 of 47** `fmt.Errorf` calls use `%w`; **0** use `%v` with an error
  argument. No concatenation losing the chain.
- **7** `errors.Is`/`errors.As` uses; **0** direct `err == ErrX` comparisons;
  **0** bare type assertions on errors.
- **2** sentinel errors (`ErrInvalidTransition`, `ErrTransactionNotFound`).
- Error strings are lowercase, no trailing punctuation — checked, none found
  starting with a capital.

Nothing to fix here.

---

## Category 3 — Single handling rule — PASS

Rule 7: "Errors MUST be either logged OR returned, NEVER both."

**0** log-and-return pairs found. The admin handlers that do
`h.log.Error(...)` followed by `writeError(...)` are *not* violations: the
handler is the top boundary, it logs the technical detail and writes a
client-facing response; it does not also return the error upward.

---

## Category 4 — Panic / recover — PASS

4 `panic(` sites, all defensible:

| Site | Assessment |
|---|---|
| `cmd/api/main.go:65`, `cmd/worker/main.go:22` | Startup config failure; no meaningful way to continue. Acceptable. |
| `internal/infrastructure/database/database.go:107` | Re-panic inside a recover that rolls back the tx first. Correct pattern. |
| `internal/api/handler/response.go:20` | `MustParseUUID` panics on a bad UUID. **Checked: zero callers** — it is dead code. Remove it; dead panic helpers invite misuse later. |

No caller passes user input through `MustParseUUID`; the exported `ParseUUID`
returns an error and is what handlers use.

---

## Category 5 — Structured logging — PARTIAL

**Good:** `slog` via `internal/infrastructure/logger`; JSON/Text handler
selected by config; no `log.Printf` or `fmt.Println` in production paths.

### 5a. Request logging middleware is disabled — HIGH

`cmd/api/main.go:194`

```go
// router.Use(mw.Logger)  // Temporarily disabled for debugging
```

The middleware exists (`middleware.go:101`) and logs method, path, status,
duration and request_id exactly as rule 12 requires — it is just switched off,
with a comment that says "temporarily". Every request currently produces no
structured completion log. Re-enable it, or delete it and stop claiming it.

### 5b. 45 handlers return raw `err.Error()` to the HTTP client — HIGH

Rule 14: "Never expose technical errors to users — translate internal errors
to user-friendly messages, log technical details separately."

`grep -c 'err.Error()' internal/platform/admin/handler.go` → **47** occurrences;
**45** of them go straight into `writeError(w, ..., err.Error())` or
`INTERNAL_ERROR, err.Error()`. Example (`handler.go:184`):

```go
writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
```

A database error like `pq: duplicate key value violates unique constraint
"tenants_slug_key"` is returned to the browser as the error message. That
leaks schema details and gives the operator an unreadable message instead of
"a tenant with this slug already exists".

**Fix:** log the technical error with `slog`, return a stable code and a
human message. Where the error is a validation error the client can act on,
map it to a specific code/message rather than forwarding raw text.

### 5c. `context.Background()` in three module handlers — MEDIUM

`compliance/handler.go:170-171`, `customs/handler.go:170-171`,
`shipping/handler.go:171-172`:

```go
h.db.QueryRow(context.Background(), `SELECT id FROM modules WHERE code = $1 ...`)
```

Using `context.Background()` drops the request context: a cancelled or
timed-out request keeps running its query, and the query has no deadline.
Should be `r.Context()`. Same block duplicated across three modules (DRY).

---

## DRY note (pairs with the `dry` skill)

The module→provider resolution block above appears verbatim in three
handlers. It encodes the same knowledge (how to resolve a module code and a
provider code to IDs) in three places; a change to that rule must be made
three times. Extracting one helper fixes the duplication and the
`context.Background()` issue in one edit.

---

## Prioritized list

| # | Finding | Severity | Rule |
|---|---|---|---|
| 1 | Request logger middleware disabled with "temporarily" comment | HIGH | 12 |
| 2 | 45 handlers leak raw `err.Error()` to HTTP clients | HIGH | 14 |
| 3 | Scenario engine discards 4 version-lookup errors | HIGH | 1 |
| 4 | `uuid.Parse` error discarded in 3 module handlers → zero UUID | MEDIUM | 1 |
| 5 | `context.Background()` in 3 module handlers drops request context | MEDIUM | (design) |
| 6 | `MustParseUUID` panics on bad input — zero callers, dead code | LOW | 9 |
| 7 | Webhook response read/marshal errors discarded without comment | LOW | 1 |

Findings 1–4 are small fixes. Finding 5 and the DRY note collapse into one
helper if done together. Finding 2 is the largest (touches every admin
handler) and benefits from a shared `writeInternalError(log, w, err)` helper.

No files were changed during this audit. Tell me which numbers to fix.
