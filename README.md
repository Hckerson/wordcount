# wordcount

Counts word frequencies across many files concurrently and prints the most common words.

```
wordcount -workers 8 -top 10 ./books ./notes/a.txt
```

Go ladder project 2. The requirements and the done-when list are in [docs/brief.md](docs/brief.md).

## Commands

| Task      | Command                                                                 |
| --------- | ----------------------------------------------------------------------- |
| Run       | `go run . -workers 8 -top 10 <paths>`                                   |
| Test      | `go test ./...`                                                         |
| Benchmark | `go test -bench . -benchmem ./...`                                      |
| Lint      | `go tool -modfile=tools.mod golangci-lint run` · `go run ./tools/lint`  |
| Format    | `go tool -modfile=tools.mod golangci-lint fmt`                          |

Dev tools are pinned in `tools.mod`, so they never touch the program's `go.mod`.
