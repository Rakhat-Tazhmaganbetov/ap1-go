# Week 3 — Concurrency in Go

Run the commands from `week03`. The sample contains 1,000 books with years from 1950 to 2025. We count only years strictly greater than 2000.

For the race detector on Windows, use a terminal with MinGW-w64 GCC on PATH and set `$env:CGO_ENABLED = "1"` in PowerShell.

## How the three counts work

The producer closes `jobs` because it is the only sender and knows when it has finished sending books. The coordinator waits for every worker with `wg.Wait()` before closing `results`, so the receiver can finish its loop safely. In the mutex version, the lock covers the entire `total++` operation because two workers could otherwise read the same count and overwrite each other’s changes. Cancellation closes `ctx.Done()`, which lets the producer and workers stop sending, and workers waiting for another book stop when the producer closes `jobs`.

## Three sample runs

### 1. Compare the counts

`go run .` and `go run -race .` produced the same counts.

```text
sequential: 325
channels:   325 <nil>
mutex:      325
all equal:  true
```

### 2. Detect an unsafe increment

`go run -race . -mode=racy` deliberately runs an unprotected counter. The following run stopped on the first reported race. Line numbers and goroutine IDs can vary.

```text
==================
WARNING: DATA RACE
Read at 0x00c000153f28 by goroutine 8:
  main.countRacy.func1()
      main.go:26 +0x115
  main.countRacy.gowrap1()
      main.go:29 +0x57

Previous write at 0x00c000153f28 by goroutine 7:
  main.countRacy.func1()
      main.go:26 +0x12a
  main.countRacy.gowrap1()
      main.go:29 +0x57

Goroutine 8 (running) created at:
  main.countRacy()
      main.go:22 +0xe4
  main.main()
      main.go:42 +0x29c

Goroutine 7 (finished) created at:
  main.countRacy()
      main.go:22 +0xe4
  main.main()
      main.go:42 +0x29c
==================
exit status 66
```

### 3. Cancel the pool

`go run . -mode=cancel`

```text
counted before stop: true
error: context canceled
all workers exited: true
```
