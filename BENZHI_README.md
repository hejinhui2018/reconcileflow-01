# BENZHI_README

## Project

- Repository: `hejinhui2018/reconcileflow-01`
- Purpose: ReconcileFlow imports provider settlement batches, normalizes and
  validates records, resumes work through scoped checkpoints, reconciles
  records with merchant orders, and emits review, audit, and summary output.
- Go toolchain: `golang:1.23.12`
- Frontend toolchain: none

## Standard Commands

Run these commands from `/app` inside the evaluation container:

```bash
GOTOOLCHAIN=local CGO_ENABLED=0 go build ./...
GOTOOLCHAIN=local CGO_ENABLED=0 go run ./cmd/reconcileflow \
  --format csv \
  --input fixtures/settlements.csv \
  --orders fixtures/orders.json \
  --time 2026-08-01T12:00:00Z
GOTOOLCHAIN=local CGO_ENABLED=0 go test ./...
```

## Docker Build And Shell

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh reconcileflow-benzhi-amd64 linux/amd64
./build_benzhi_docker.sh reconcileflow-benzhi-arm64 linux/arm64
docker run --rm -it --platform linux/amd64 reconcileflow-benzhi-amd64:latest
docker run --rm -it --platform linux/arm64 reconcileflow-benzhi-arm64:latest
```

## Task Verification

```bash
go test ./internal/checkpoint -run '^TestStoreSave(KeepsFurthestCursorWhenWorkersFinishOutOfOrder|DoesNotReduceCountAtSameCursor)$' -count=20
go test ./... -count=1
go vet ./...
go build ./...
```

The target tests must pass repeatedly, the full suite must pass, and vet/build
must exit 0. See `BUG_REPRO.md` for the fixed Bug parent and red-light output.
