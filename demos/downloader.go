package demos

import (
	"fmt"
	"io"
	"math/rand"
	"sync"
	"time"
)

var files = []string{
	"report.pdf",
	"photo.png",
	"music.mp3",
	"video.mp4",
	"archive.zip",
}

type RandSource interface {
	Intn(n int) int
}
type RealRand struct {
	mu sync.Mutex
	r  *rand.Rand
}

func NewRealRand() *RealRand {
	return &RealRand{
		r: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (rr *RealRand) Intn(n int) int {
	rr.mu.Lock()
	defer rr.mu.Unlock()
	return rr.r.Intn(n)
}

type DownloaderConfig struct {
	Num    int
	Logger io.Writer
	Rand   RandSource
}

func download(id int, cfg DownloaderConfig, progressCh chan<- string, finishCh chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()

	name := fmt.Sprintf("File[%d]", id)
	if id < len(files) {
		name = files[id]
	}

	progressCh <- fmt.Sprintf("🚀 Starting download: %s", name)

	// simulate steps with injected randomness
	steps := cfg.Rand.Intn(5) + 5
	for i := 1; i <= steps; i++ {
		progressCh <- fmt.Sprintf("%s: downloading chunk %d/%d", name, i, steps)
		time.Sleep(time.Duration(cfg.Rand.Intn(300)+200) * time.Millisecond)
	}

	progressCh <- fmt.Sprintf("🏁 Finished downloading: %s", name)
	finishCh <- name
}

func RunDownloader(cfg DownloaderConfig) []string {
	if cfg.Num > len(files) {
		cfg.Num = len(files)
	}

	progressCh := make(chan string, cfg.Num*10)
	finishCh := make(chan string, cfg.Num)

	var wg sync.WaitGroup
	var logWg sync.WaitGroup

	// Writer goroutine
	logWg.Add(1)
	go func() {
		defer logWg.Done()
		for msg := range progressCh {
			fmt.Fprintln(cfg.Logger, msg)
		}
	}()

	// Start downloaders
	wg.Add(cfg.Num)
	for i := 0; i < cfg.Num; i++ {
		go download(i, cfg, progressCh, finishCh, &wg)
	}

	// Collect results in separate goroutine
	var ranking []string
	resultCh := make(chan []string, 1)
	go func() {
		var results []string
		for i := 0; i < cfg.Num; i++ {
			results = append(results, <-finishCh)
		}
		resultCh <- results
	}()

	// Wait for all downloads to complete, then close progress channel
	wg.Wait()
	close(progressCh)

	// Wait for logger to finish
	logWg.Wait()

	// Get results
	ranking = <-resultCh
	return ranking
}
