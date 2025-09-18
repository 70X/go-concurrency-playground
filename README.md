# Go Concurrency Playground

A fun, hands-on Go playground to explore goroutines, channels, WaitGroups, and concurrency patterns with interactive demos.

## About

Go Concurrency Playground is designed for developers who want to deepen their understanding of concurrency in Go. This repository features practical demos and code snippets to visualize and experiment with common concurrency patterns using goroutines, channels, and synchronization primitives. Ideal for both beginners and seasoned developers looking to practice or teach Go concurrency concepts.

## Key Concepts in Go Concurrency

### Channel vs WaitGroup

- The `race` demo shows that a `WaitGroup` is **not mandatory**, although it is considered a standard Go idiom. Using only channels can sometimes be more explicit.
- **Channels** are needed when you want to communicate between goroutines and the order of messages matters.
- **WaitGroups** only wait for all goroutines to finish; they do not handle communication.
- Both `race` and `race-wg` implement the same functionality in different ways:
  - `race`: uses channels.
  - `race-wg`: uses a WaitGroup and writes results to a shared file, using the `sync` package to lock/unlock access safely.

#### Run demos

```sh
make start arg=race
make start arg=race-wg
```

### Stopping Goroutines

- Goroutines **cannot stop themselves directly**; only the sender can signal them to stop.
- Two common ways to signal stopping are via a channel or via a context (`select` statement).
- The demos `cancel` and `cancel-ctx` implement the same behavior using these two approaches.
- To signal that no more values will be sent, you must use Go’s built-in `close` function. Without it, receivers cannot detect completion.

#### Run demos

```sh
make start arg=cancel
make start arg=cancel-ctx
```

### Parallel Computing

- Goroutines provide **concurrency**, not true parallelism by default.
- To utilize multiple CPU cores, use the `runtime` package.
- The `multi-thread` demo shows the difference in execution time for the same task: using only goroutines versus using multiple cores.

#### Run demos

```sh
make start arg=multi-thread
```

### Writing to Shared Resources

- Writing to a shared resource from multiple goroutines requires care.
- Two typical approaches:
  1. Use the `sync` package to lock/unlock resources (`race-wg` demo).
  2. Use a channel and a main worker goroutine that listens for messages and writes to the shared resource (`downloader` demo).
- The `downloader` demo also demonstrates **deterministic testing**, which is useful for production-ready code.

#### Run demos

```sh
make start arg=downloader
```

### Test & Benchmarking

- Go provides the `-bench` option to test the performance and response time of your algorithms.

```sh
make test-bench
```

## Features TL;DR

- Goroutines: Learn how lightweight threads work in Go.
- Channels: Explore synchronized communication between goroutines.
- WaitGroups: Manage goroutine lifecycles for robust synchronization.
- Common Patterns: See classic concurrency patterns implemented in simple, clear demos.
- Interactive Demos: Run and modify code to see real-time concurrency effects.

## Running the Playground

This project uses a Makefile for streamlined setup and demo execution. Here are the main commands you can use:

### List Available Demos

```sh
bash
make list
```

### Run a Specific Demo

```sh
bash
make start arg=<demo_name>
```

# Example:

```sh
make start arg=downloader
```

Replace <demo> with one of the available demo names. Run make list to see all options.

## Run All Demos

```sh
bash
make run-all
```

This command sequentially executes all included demos, applying Go's race detector to help spot concurrency issues.

## Run Tests (`downloader` only)

```sh
bash
make test
```

Runs all unit tests with the race detector enabled.

## Run Benchmarks (`downloader` only)

```sh
bash
make test-bench
```

Runs all tests and Go benchmarks.

## Run a Specific Test

```sh
bash
make test-specific name=<TestName>
```

## Clean and Manage Dependencies

```sh
bash
make clean
make deps
```

## Note:

All demo executions use Go's `-race` flag to check for race conditions, so you get instant feedback on concurrency bugs.
