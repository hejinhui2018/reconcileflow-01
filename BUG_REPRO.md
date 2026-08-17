# Bug Reproduction

## Branch State

The `test_model_fix` branch contains the tested model repair. To reproduce the
original defect, check out the fixed parent SHA below; do not expect the current
branch head to retain the red-light behavior.

- Repository: `https://github.com/hejinhui2018/reconcileflow-01.git`
- Bug baseline SHA: `5516e722dbff0907e202295a93e90916d8dc7f2d`
- Affected package: `internal/checkpoint`

## Symptom

Checkpoint saves are scoped by merchant and provider, but a late worker can
unconditionally overwrite a newer checkpoint for the same scope. A cursor at
`record-003` regresses to `record-002`, and a repeated save at the same cursor
can reduce the processed count from 10 to 9. Subsequent imports may replay
already completed pages.

## Reproduction

```bash
git clone -- https://github.com/hejinhui2018/reconcileflow-01.git bug-repro
cd bug-repro
git checkout --detach 5516e722dbff0907e202295a93e90916d8dc7f2d
go test ./internal/checkpoint -run '^TestStoreSave(KeepsFurthestCursorWhenWorkersFinishOutOfOrder|DoesNotReduceCountAtSameCursor)$' -count=1 -v
```

Expected Bug-baseline result: exit code 1. Both checkpoint regression tests
fail. The model-repaired branch must pass the same tests for 20 runs and keep
the full test suite green.

## Behavioral Requirements

- A save with a later `(occurred_at, record_id)` cursor advances the checkpoint.
- A save with an earlier cursor never replaces the stored checkpoint.
- At the same cursor, a lower processed count does not replace the stored
  value.
- Merchant/provider scope isolation and mutex-protected concurrency remain
  unchanged.
- Existing tests are not modified.

## Dual-Architecture Evidence

Both Bug-baseline images were built successfully with `golang:1.23.12`. The
target and full test commands exited 1, while `go vet ./...` and
`go build ./...` exited 0 on both architectures.

### linux/amd64

```text
x86_64
go version go1.23.12 linux/amd64
=== RUN   TestStoreSaveKeepsFurthestCursorWhenWorkersFinishOutOfOrder
    store_test.go:92: checkpoint regressed to {MerchantID:merchant-a Provider:stripe Cursor:{OccurredAt:2026-08-17 09:30:00 +0000 UTC RecordID:record-002} Count:2 SavedAt:0001-01-01 00:00:00 +0000 UTC}
--- FAIL: TestStoreSaveKeepsFurthestCursorWhenWorkersFinishOutOfOrder (0.00s)
=== RUN   TestStoreSaveDoesNotReduceCountAtSameCursor
    store_test.go:110: checkpoint count regressed to 9
--- FAIL: TestStoreSaveDoesNotReduceCountAtSameCursor (0.00s)
FAIL
FAIL    reconcileflow/internal/checkpoint
```

### linux/arm64

```text
aarch64
go version go1.23.12 linux/arm64
=== RUN   TestStoreSaveKeepsFurthestCursorWhenWorkersFinishOutOfOrder
    store_test.go:92: checkpoint regressed to {MerchantID:merchant-a Provider:stripe Cursor:{OccurredAt:2026-08-17 09:30:00 +0000 UTC RecordID:record-002} Count:2 SavedAt:0001-01-01 00:00:00 +0000 UTC}
--- FAIL: TestStoreSaveKeepsFurthestCursorWhenWorkersFinishOutOfOrder
=== RUN   TestStoreSaveDoesNotReduceCountAtSameCursor
    store_test.go:110: checkpoint count regressed to 9
--- FAIL: TestStoreSaveDoesNotReduceCountAtSameCursor
FAIL
FAIL    reconcileflow/internal/checkpoint
```

On the model-repaired branch, the target test command passed for 20 runs and
the full test, vet, and build commands exited 0 on both architectures.
