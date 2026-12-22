package main

import (
	"fmt"
	"math/rand/v2"
)

func runSumSimplified() {
	const (
		size    = 1000000
		threads = 4
	)

	data := initData(size)

	localSumChan := make(chan int)
	chunkSize := size / threads
	for i := range threads {
		go calculateSum(data[i*chunkSize:(i+1)*chunkSize], localSumChan)
	}

	sum := 0
	for range threads {
		sum += <-localSumChan
	}

	fmt.Println(sum)
}

func initData(size int) []int {
	data := make([]int, size)
	for i := range size {
		data[i] = rand.IntN(100)
	}

	return data
}

func calculateSum(data []int, sumChan chan<- int) {
	sum := 0
	for _, v := range data {
		sum += v
	}

	sumChan <- sum
}
