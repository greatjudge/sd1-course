package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

func main() {
	runSumSimplified()
}

func runSum() {
	const (
		size    = 1000000
		threads = 4
	)

	var (
		data [size]int = [size]int{}
		sum  int       = 0
	)

	chunkSize := size / threads

	for i := range size {
		data[i] = rand.IntN(100)
	}

	wg := sync.WaitGroup{}
	mu := sync.Mutex{}
	start := time.Now()

	for i := range threads {
		start := i * chunkSize
		end := (i + 1) * chunkSize

		wg.Go(func() {
			localSum := 0
			for j := start; j < end; j++ {
				localSum += data[j]
			}

			mu.Lock()
			sum += localSum
			mu.Unlock()
		})
	}

	wg.Wait()

	elapsed := time.Since(start)
	fmt.Println(sum)
	fmt.Println("Elapsed:", elapsed)
}
