# trim-1 (`caveman-ai/trim-1`)

Public Apache-2.0 pure-Go library and CLI (`cmd/trim`) embedding the 3.6 MB
`trim-2` two-stage gradient-boosted tree model (`model.bin`; it replaced
`trim-1` here) that keeps the exact lines
of a context an AI agent needs for its current query and drops the rest.

`CLAUDE.md` is a symlink to this file.

## Layout

| Path | Role |
|---|---|
| `trim.go` | Public Go API (`Compress`, `Score`, `Options`), operating points, shape classification, fail-closed guards, CRLF preservation |
| `units.go`, `semantic.go` | Code, diff, and prose unit pooling; query-concept affinity and decoy resistance |
| `annotate.go` | Checked summaries on removal markers (`Options.AnnotateOmitted`) |
| `features.go` | Per-line feature extraction |
| `bm25.go` | Pure-Go BM25 lexical scoring |
| `model.go`, `stage2.go`, `model.bin` | Embedded evaluator: 701 stage-1 trees over 134 features, 641 stage-2 trees over 174 (includes BSD `math.Exp`, see `LICENSE-go`) |
| `cmd/trim/main.go` | `trim` CLI (`--query`, `--point conservative\|balanced\|aggressive`) |
| `*_test.go`, `testdata/` | `TestPredictionParity` (bit-exact vs training library), `TestGolden`, shape and unit tests |
| `docs/assets/` | Repository banner and social preview assets |

## Checks

```bash
go vet ./...
go test -race ./...
go build ./cmd/trim
```

## Invariants

- **Zero external dependencies.** Standard library only (`go.mod` must have no third-party `require` entries).
- **Deterministic and lossless on kept lines.** Same `(context, query, point)` always returns identical bytes; kept lines are never rewritten or summarized; CRLF line endings are preserved.
- **Fail closed.** Return context unchanged when the query is blank, vague, or exhaustive; input is under the point's `MinChars` (512 bytes) or `MinCodeChars` for code, or over 8 MiB / 200,000 lines; input already contains a trim marker; or savings are under 5%.
- **Bit-exact parity.** `TestPredictionParity` and `TestGolden` must stay green on every change.
- **Public repo.** Never reference private Caveman repositories or unpublished training pipelines.
