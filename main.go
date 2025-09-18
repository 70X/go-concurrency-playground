package main

import (
	"fmt"
	"os"

	"github.com/70X/concurrency-playground/demos"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		return
	}

	cmd := os.Args[1]

	switch cmd {
	case "race":
		demos.RunRace(5)
	case "race-wg":
		demos.RunRaceWg(5)
	case "multi-thread":
		demos.RunMultiThread()
	case "downloader":
		cfg := demos.DownloaderConfig{
			Num:    10,
			Logger: os.Stdout,
			Rand:   demos.NewRealRand(),
		}
		demos.RunDownloader(cfg)
	case "cancel":
		demos.RunCancel()
	case "cancel-ctx":
		demos.RunCancelCtx()
	default:
		fmt.Println("Unknown command:", cmd)
		printUsage()
	}
}

func printUsage() {
	fmt.Println("Usage:")
	fmt.Println("  go run main.go <command>")
	fmt.Println()
	fmt.Println("Available commands:")
	fmt.Println("  race     - Goroutine race demo")
	fmt.Println("  bank     - Simulated bank transfers")
	fmt.Println("  worker   - Worker pool example")
	fmt.Println("  cancel   - Context cancellation demo")
}
