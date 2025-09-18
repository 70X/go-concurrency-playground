# Go Concurrency Playground

A fun, hands-on Go playground to explore goroutines, channels, WaitGroups, and concurrency patterns with interactive demos.

## About

Go Concurrency Playground is designed for developers who want to deepen their understanding of concurrency in Go. This repository features practical demos and code snippets to visualize and experiment with common concurrency patterns using goroutines, channels, and synchronization primitives. Ideal for both beginners and seasoned developers looking to practice or teach Go concurrency concepts.

## Features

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

All demo executions use Go's -race flag to check for race conditions, so you get instant feedback on concurrency bugs.
