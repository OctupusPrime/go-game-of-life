package main

import (
	"fmt"
	"runtime"
	"time"
)

func printMemUsage() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	fmt.Printf("Alloc = %d KB", m.Alloc/1024)
	fmt.Printf(", TotalAlloc = %d KB", m.TotalAlloc/1024)
	fmt.Printf(", Sys = %d KB", m.Sys/1024)
	fmt.Printf(", NumGC = %v\n", m.NumGC)
}

func main() {
	game := Game{}
	game.Initialize(50, 50, time.Now().UnixNano(), 30)

	for {
		game.Tick()

		fmt.Print("\033[H\033[2J")
		fmt.Println()
		fmt.Printf("Conway's Game of Life | Iteration: %d\n", game.iterations)
		printMemUsage()
		fmt.Println()
		fmt.Println(game)

		time.Sleep(400 * time.Millisecond)
	}
}
