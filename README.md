# github-actions-demo

A deliberately tiny Go project used as the running example in **BrevFeed's Git & GitHub course** — specifically the *GitHub Actions — CI Fundamentals* module. It's small enough to read in two minutes, but real enough to build, lint, and test in continuous integration.

## What it does

A command-line tool that prints simple statistics for the numbers you give it:

```console
$ go run . 3 7 1 9 4
count: 5
sum:   24
mean:  4.8
max:   9
```

## The code (3 files)

| File | Purpose |
|------|---------|
| `stats.go` | `Sum`, `Mean`, `Max` over `[]float64`; returns `ErrNoData` on empty input instead of dividing by zero |
| `main.go` | Parses CLI args into numbers and prints the stats; logic lives in `run()` so it's testable |
| `stats_test.go` | Table-driven tests for every function, including the error paths |

## Continuous integration

Every push and pull request runs [`.github/workflows/ci.yml`](.github/workflows/ci.yml), which:

1. **Builds** the code (`go build ./...`)
2. **Vets** it (`go vet ./...`)
3. **Lints** it with [golangci-lint](https://golangci-lint.run/) (config in `.golangci.yml`)
4. **Tests** it with the race detector and coverage (`go test -race -coverprofile=coverage.out ./...`)

The job runs as a **matrix** across two Go versions, so a change that breaks on one version is caught immediately. A red check blocks the merge; the goal of the lesson is to watch it go from red to green.

## Run it locally

```bash
go build ./...
go vet ./...
go test -race ./...
go run . 3 7 1 9 4
```
