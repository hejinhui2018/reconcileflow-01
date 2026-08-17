# ReconcileFlow

ReconcileFlow is a deterministic Go service for importing settlement records
from payment providers and reconciling them against merchant orders. It runs
entirely locally with the Go standard library — no external services, databases
or third-party packages are required.

## Architecture

The project is organised into focused packages under `internal/`, each owning a
single responsibility. The `importer` package orchestrates the rest.

```
cmd/reconcileflow      CLI entry point
internal/
  domain               Core business types: Record, Order, Money, Classification, Reason, Scope
  parser               CSV/JSON parsing into raw, untyped records
  normalizer           Raw-record → domain.Record conversion (currency, amount, time, ref)
  currency             ISO 4217 validation and minor-unit amount parsing/formatting
  validator            Business rules: known currency, positive amount, order ref, future date
  quarantine           Append-only store for malformed rows with actionable reasons
  dedup                Per-(merchant, provider, record_id) deduplication of committed records
  paging               Stable (occurred_at, record_id) cursor paging and sorting
  checkpoint           Per-scope resume cursor so interrupted imports continue without loss
  matcher              Reconciliation: matched, missing, duplicated, amount_mismatch, unmatched
  review               Manual-review cases for unresolved differences
  audit                Append-only, sequenced audit trail of every import action
  summary              Deterministic per-call summary counts and net amount
  store                In-memory order repository
  clock                Clock abstraction (system + fake) for deterministic tests
  importer             Orchestrator tying the pipeline together
```

### Import workflow

1. **Parse** — `parser.Select` picks a CSV or JSON parser; raw records preserve
   every original field.
2. **Scope** — the first record with both `merchant_id` and `provider`
   determines the batch scope. All dedup, checkpoint and quarantine keys are
   scoped to `(merchant, provider)` so retries never cross boundaries.
3. **Normalize & validate** — `normalizer` converts raw fields to typed
   `domain.Record` values (UTC timestamps, uppercased currency/ref, minor-unit
   amounts). `validator` applies business rules. Malformed rows are quarantined
   with a machine-readable `Reason` code.
4. **Quarantine dedup** — a fingerprint keyed by `(scope, record_id)` (or a
   sorted field map when the id is missing) ensures the same malformed row is
   recorded exactly once across retries.
5. **Sort & page** — valid records are sorted by `(occurred_at, record_id)`.
   `paging.Page` returns records strictly after the resume cursor, up to
   `PageSize`. A zero `PageSize` commits all records in one call.
6. **Dedup & commit** — each record in the page is checked against the dedup
   store. New records are committed; duplicates increment the deduplicated
   counter and are skipped.
7. **Match** — committed records are matched against the merchant's orders by
   `order_ref`, classifying each as matched, missing, duplicated,
   amount_mismatch or unmatched.
8. **Review** — unresolved classifications (amount_mismatch, unmatched,
   duplicated) become review cases with stable IDs.
9. **Checkpoint** — the cursor advances to the last record of the committed
   page (including deduped records) so progress is monotonic and resumable.
10. **Audit & summary** — every action is appended to the sequenced audit
    trail; a deterministic summary is rendered with counts and net amount.

### Key design properties

- **Merchant/provider isolation** — dedup keys, checkpoint keys and quarantine
  fingerprints all include `(merchant, provider)`.
- **Stable cursor** — `(occurred_at, record_id)` ordering makes paging
  deterministic and resumable.
- **Idempotent retry** — the dedup store prevents double-counting even if a
  checkpoint is lost.
- **Deterministic output** — injected clocks, sorted results and sequenced
  audit entries make every run reproducible.

## CLI

```
go build -o reconcileflow ./cmd/reconcileflow
```

### Import a CSV batch

```
./reconcileflow \
  --format csv \
  --input fixtures/settlements.csv \
  --orders fixtures/orders.json \
  --time 2026-08-01T12:00:00Z \
  --audit audit.log
```

### Import a JSON batch

```
./reconcileflow \
  --format json \
  --input fixtures/settlements.json \
  --orders fixtures/orders.json \
  --time 2026-08-01T12:00:00Z
```

| Flag       | Description                                      | Default |
|------------|--------------------------------------------------|---------|
| `--format` | Input format: `csv` or `json`                    | `csv`   |
| `--input`  | Path to the settlement batch file (required)     | —       |
| `--orders` | Path to merchant orders JSON (optional)          | —       |
| `--audit`  | Path to write the audit trail TSV (optional)     | —       |
| `--time`   | Fixed import time (RFC3339) for determinism      | now     |

## Fixtures

| File                     | Description                                                        |
|--------------------------|--------------------------------------------------------------------|
| `fixtures/settlements.csv`  | Stripe batch for `m_acme`: matched, duplicated, mismatched, unmatched and quarantined rows |
| `fixtures/settlements.json` | Adyen batch for `m_acme`: three records against the same order set |
| `fixtures/orders.json`      | Five `m_acme` orders referenced by both settlement fixtures       |

The CSV fixture exercises every classification path:

| Record      | Outcome                                                   |
|-------------|-----------------------------------------------------------|
| TXN-0001    | matched (25.00 USD vs order 2500)                         |
| TXN-0002    | matched (19.99 USD vs order 1999)                         |
| TXN-0003 ×2 | first committed, second deduplicated (same record id)     |
| TXN-0004    | amount_mismatch (12.50 vs order 12.00)                    |
| TXN-0005    | unmatched (no order for ref-a1006)                        |
| (empty id)  | quarantined — missing_record_id                           |
| TXN-0008    | quarantined — invalid_amount                              |
| ORD-1005    | missing (order has no settlement)                         |

## Testing

```
go test ./...
go vet ./...
go build ./...
gofmt -l .
```

All four must exit 0.

### Test coverage by package

| Package        | Test file              | Focus                                                |
|----------------|------------------------|------------------------------------------------------|
| importer       | `importer_test.go`     | End-to-end workflow, paging resume, idempotent retry, quarantine dedup, merchant/provider isolation, audit fidelity |
| paging         | `pager_test.go`        | Cursor comparison, sort, page limits, last cursor    |
| matcher        | `matcher_test.go`      | All classification paths, deterministic ordering     |
| parser         | `parser_test.go`       | CSV/JSON parsing, case-insensitive headers, errors   |
| normalizer     | `normalizer_test.go`   | Normalization and all rejection reasons              |
| validator      | `validator_test.go`    | Each business rule and nil-clock behaviour           |
| currency       | `currency_test.go`     | Parsing, formatting, validation, decimal places      |
| dedup          | `dedup_test.go`        | Mark/seen, scope isolation, reset                    |
| checkpoint     | `store_test.go`        | Save/load, clear, scope isolation                    |
| quarantine     | `store_test.go`        | Append, copy semantics                               |
| review         | `store_test.go`        | FromResults, store add/all                           |
| audit          | `store_test.go`        | Sequencing, by-action, copy semantics                |
| summary        | `report_test.go`       | Counts, net amount, render                           |
| store          | `orders_test.go`       | By-merchant lookup, copy semantics                   |
| clock          | `fake_test.go`         | Fake now/advance/set, system clock                   |
| domain         | `domain_test.go`       | Money arithmetic, reason, classification, batch      |
