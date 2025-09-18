package demos

import (
	"fmt"
	"math/rand"
	"time"
)

var names = []string{"🍕 PizzaBot", "👾 VirusBot", "💜 LoveBot", "🍻 DrunkBot", "🤖 RealBot"}

func start(id int, finish chan<- string) {
	name := fmt.Sprintf("Bot[%d]", id)
	if id < len(names) {
		name = names[id]
	}
	fmt.Printf("Starting %s\n", name)

	steps := rand.Intn(10) + 5 // random steps to simulate race
	for i := 1; i <= steps; i++ {
		fmt.Printf("%s: step %d\n", name, i)
		if rand.Float32() < 0.2 { // 20% chance for extra comment
			fmt.Printf("💨 %s is pushing forward!\n", name)
		}
		time.Sleep(time.Duration(rand.Intn(300)) * time.Millisecond)
	}

	finish <- name
}

func RunRace(num int) {
	fmt.Println("🏁 Run Bot Race")
	ch := make(chan string, num)

	for i := range num {
		go start(i, ch)
	}

	var ranking []string
	for range num {
		racer := <-ch
		ranking = append(ranking, racer)
	}

	fmt.Println("\n🏆 Final Ranking:")
	for i, racer := range ranking {
		fmt.Printf("%d. %s\n", i+1, racer)
	}
	close(ch)
}
