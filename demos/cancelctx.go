package demos

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func RunCancelCtx() {
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup

	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go func(id int, ctx context.Context) {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done(): // listen for cancellation
					fmt.Printf("Goroutine %d stopped\n", id)
					return
				default:
					fmt.Printf("Goroutine %d working...\n", id)
					time.Sleep(500 * time.Millisecond)
				}
			}
		}(i, ctx)
	}

	time.Sleep(2 * time.Second)

	cancel()

	wg.Wait()
	fmt.Println("All goroutines stopped")
}
