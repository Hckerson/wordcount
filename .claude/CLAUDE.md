# wordcount

Go ladder project 2: count word frequencies across many files with a bounded worker pool. The requirements and the done-when list are in `docs/brief.md`. The full ladder is in `../../setup/docs/go-ladder.md`.

## How we work

- I'm learning. I write the code; you review it like a senior engineer reviewing a pull request.
- When I'm stuck, give a hint that points at the concept. Write code only when I ask for it.
- Review against `docs/brief.md`: every requirement, every done-when item, and the "explain afterwards" questions.
- When a done-when item is met, tick its box in `docs/brief.md`.

## Rules

1. **No comments.** Code reads on its own; if it doesn't, rename or restructure. Only machine-read directives survive (`//go:build`, `//nolint`). `go run ./tools/lint` enforces it.
2. **No `any` or `interface{}`** as a value, field, parameter or result type. An unconstrained type parameter (`[T any]`) is fine. Type assertions are always the checked `v, ok :=` form.
3. **Every goroutine has an owner and an exit.** Whoever starts a goroutine decides how it stops; whoever sends on a channel closes it.
4. **Errors are wrapped with context** (`fmt.Errorf("read %s: %w", path, err)`), never swallowed.
5. **No magic values.** Defaults, limits and messages are named constants.

## Before you commit

No git hooks run. Gate manually, in this order:

1. `go tool -modfile=tools.mod golangci-lint fmt`
2. `go vet ./...`
3. `go tool -modfile=tools.mod golangci-lint run`
4. `go run ./tools/lint`
5. `go test ./...`

CI runs steps 2–5 on every push, with `go test -race`. The race detector needs cgo, which this Windows machine doesn't have, so CI is where `-race` runs.
