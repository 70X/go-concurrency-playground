package demos

import (
	"fmt"
	"math/rand"
	"os"
	"sync"
	"time"
)

type progressRace struct {
	ranking *[]string
	mu      *sync.Mutex
	wg      *sync.WaitGroup
	f       *os.File
}

var podium = []string{"🥇", "🥈", "🥉"}

func startWg(id int, p progressRace) {
	defer p.wg.Done()

	name := fmt.Sprintf("Bot[%d]", id)
	if id < len(names) {
		name = names[id]
	}

	fmt.Printf("🚀 %s joined the race!\n", name)

	steps := rand.Intn(5) + 5 // simulate race with random steps and delays
	for i := 1; i <= steps; i++ {
		time.Sleep(time.Duration(rand.Intn(200)+100) * time.Millisecond)
		p.mu.Lock()
		if rand.Float32() < 0.2 { // 20% chance for extra comment
			fmt.Fprintf(p.f, "💨 %s is pushing forward!\n", name)
		}
		fmt.Fprintf(p.f, "%s: step %d\n", name, i)
		p.mu.Unlock()
	}

	fmt.Printf("🏁 %s crossed the finish line!\n", name)

	p.mu.Lock()
	*p.ranking = append(*p.ranking, name)
	p.mu.Unlock()
}

func RunRaceWg(num int) {
	if num > len(names) {
		num = len(names)
	}

	fmt.Printf("🎉 Starting race with %d bots\n\n", num)

	var wg sync.WaitGroup
	var mu sync.Mutex
	var ranking []string
	f, _ := os.Create("race.log")
	p := progressRace{
		ranking: &ranking,
		mu:      &mu,
		wg:      &wg,
		f:       f,
	}
	defer f.Close()

	wg.Add(num)
	for i := 0; i < num; i++ {
		go startWg(i, p)
	}

	wg.Wait()

	fmt.Println("\n🏆 Final Ranking:")
	for i, racer := range ranking {
		emoji := ""
		if i < len(podium) {
			emoji = podium[i]
		}
		fmt.Printf("%s %d. %s\n", emoji, i+1, racer)
	}
}
