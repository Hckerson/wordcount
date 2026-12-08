# Brief: concurrent word count

Go ladder project 2. Expected time: one to two days.

## What it does

```
wordcount -workers 8 -top 10 ./books ./notes/a.txt
```

It counts word frequencies across every file it's given (walking into folders) and prints the top N words.

## Requirements

1. **Worker pool.** Exactly `-workers` goroutines read file paths from one channel. Never more than that many files open at once.
2. **Fan-in.** Each worker counts one file and sends its result to a single aggregator that merges everything.
3. **Streaming.** Read with `bufio.Scanner` and never load a whole file into memory. A word is a run of letters (`unicode.IsLetter`), lowercased.
4. **Cancellation.** Ctrl-C stops the run promptly through `signal.NotifyContext`. Every goroutine exits, and nothing hangs.
5. **Errors don't kill the run.** An unreadable file is recorded and the rest carry on. At the end, print all errors together (`errors.Join`) and exit with code 1.
6. **Deterministic output.** Sort by count from high to low, then alphabetically. Same input, same output, whatever the worker count.

## Done when

- [ ] Table-driven tests cover the word splitting: punctuation, capitals, accented letters, empty files.
- [ ] A test proves `-workers 1` and `-workers 16` give identical results.
- [ ] A `goleak` test proves cancelling mid-run leaks no goroutines.
- [ ] A benchmark compares 1, 4 and 8 workers on files generated in `t.TempDir()`, so nothing needs downloading.
- [ ] `go test -race` passes in CI.
- [ ] The README gives the benchmark numbers and explains one design choice.

## What you should be able to explain afterwards

These come up in interviews.

- Why a fixed worker pool instead of one goroutine per file.
- Who closes each channel, and why closing it in the wrong place panics or deadlocks.
- Why the `WaitGroup` + `close` pattern works.
- Sending to one aggregator vs. sharing a map behind a mutex. Measure both.
- How cancellation travels through the program.
- How `errgroup` with `SetLimit` would replace your pool.

## Stretch goals

- Keep the top N with `container/heap` instead of sorting everything.
- Rewrite the pool with `errgroup` and compare it with your version.
