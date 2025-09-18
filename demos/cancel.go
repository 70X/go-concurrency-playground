package demos

import (
	"fmt"
	"sync"
	"time"
)

func RunCancel() {
	ch := make(chan struct{})
	var wg sync.WaitGroup

	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for {
				select {
				case <-ch: // listen for stop signal
					fmt.Printf("Goroutine %d stopped\n", id)
					return
				default:
					fmt.Printf("Goroutine %d working...\n", id)
					time.Sleep(500 * time.Millisecond)
				}
			}
		}(i)
	}

	time.Sleep(2 * time.Second)

	close(ch)

	wg.Wait()
	fmt.Println("All goroutines stopped")
}
