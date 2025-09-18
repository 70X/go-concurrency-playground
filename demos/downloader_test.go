package demos

import (
	"bytes"
	"strings"
	"sync"
	"testing"
)

type FakeRand struct {
	mu     sync.Mutex
	values []int
	idx    int
}

func (f *FakeRand) Intn(n int) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	v := f.values[f.idx%len(f.values)]
	f.idx++
	return v % n
}

// Test all downloads finish and ranking length matches
func TestDownloaderCompletesAll(t *testing.T) {
	var buf bytes.Buffer
	cfg := DownloaderConfig{
		Num:    3,
		Logger: &buf,
		Rand:   &FakeRand{values: []int{1, 2, 3}},
	}

	ranking := RunDownloader(cfg)

	if len(ranking) != 3 {
		t.Fatalf("expected 3 files in ranking, got %d", len(ranking))
	}
}

func TestDownloaderRankingUnique(t *testing.T) {
	var buf bytes.Buffer
	cfg := DownloaderConfig{
		Num:    3,
		Logger: &buf,
		Rand:   &FakeRand{values: []int{2, 4, 1}},
	}

	ranking := RunDownloader(cfg)

	seen := make(map[string]bool)
	for _, f := range ranking {
		if seen[f] {
			t.Errorf("duplicate file in ranking: %s", f)
		}
		seen[f] = true
	}
	if len(seen) != 3 {
		t.Errorf("expected 3 unique files, got %d", len(seen))
	}
}

func TestDownloaderLogsStartAndFinish(t *testing.T) {
	var buf bytes.Buffer
	cfg := DownloaderConfig{
		Num:    2,
		Logger: &buf,
		Rand:   &FakeRand{values: []int{1, 1, 1}},
	}

	ranking := RunDownloader(cfg)
	logs := buf.String()

	for _, f := range ranking {
		if !strings.Contains(logs, "Starting download: "+f) {
			t.Errorf("missing start log for %s", f)
		}
		if !strings.Contains(logs, "Finished downloading: "+f) {
			t.Errorf("missing finish log for %s", f)
		}
	}
}

func TestConcurrentRuns(t *testing.T) {
	var buf1, buf2 bytes.Buffer
	cfg1 := DownloaderConfig{
		Num:    2,
		Logger: &buf1,
		Rand:   &FakeRand{values: []int{1, 2, 3}},
	}
	cfg2 := DownloaderConfig{
		Num:    2,
		Logger: &buf2,
		Rand:   &FakeRand{values: []int{3, 2, 1}},
	}

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		RunDownloader(cfg1)
	}()
	go func() {
		defer wg.Done()
		RunDownloader(cfg2)
	}()

	wg.Wait()

	if buf1.Len() == 0 || buf2.Len() == 0 {
		t.Errorf("expected both runs to produce logs")
	}
}

func TestDownloaderZero(t *testing.T) {
	var buf bytes.Buffer
	cfg := DownloaderConfig{
		Num:    0,
		Logger: &buf,
		Rand:   &FakeRand{values: []int{1}},
	}

	ranking := RunDownloader(cfg)
	if len(ranking) != 0 {
		t.Errorf("expected 0 ranking entries, got %d", len(ranking))
	}
}

func TestDownloaderTooMany(t *testing.T) {
	var buf bytes.Buffer
	cfg := DownloaderConfig{
		Num:    len(files) + 5,
		Logger: &buf,
		Rand:   &FakeRand{values: []int{1, 2, 3}},
	}

	ranking := RunDownloader(cfg)
	if len(ranking) != len(files) {
		t.Errorf("expected %d downloads, got %d", len(files), len(ranking))
	}
}

func BenchmarkDownloader(b *testing.B) {
	for i := 0; i < b.N; i++ {
		var buf bytes.Buffer
		cfg := DownloaderConfig{
			Num:    5,
			Logger: &buf,
			Rand:   &FakeRand{values: []int{1, 2, 3, 4, 5}},
		}
		RunDownloader(cfg)
	}
}
