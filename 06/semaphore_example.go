package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	"golang.org/x/sync/semaphore"
)

/*
Допустим при обработке сетевого запроса нужно сделать запрос к внешнемну ресурсу (например api).
Входящие запросы обрабатываются в отдельных горутинах.
Число параельных запросов к внешнему ресурсу должно быть ограничено.
*/

// Запрос к внешнему ресурсу
func externalRequest() {
	fmt.Println("Do external request")
	time.Sleep(100 * time.Millisecond)
}

// Обработка входящего запроса
func handle(sem *semaphore.Weighted) error {
	ctx := context.Background()

	if err := sem.Acquire(ctx, 1); err != nil {
		return err
	}
	defer sem.Release(1)

	externalRequest()

	return nil
}

func runSemaphoreExample() {
	wg := sync.WaitGroup{}
	sem := semaphore.NewWeighted(5)

	start := time.Now()

	for range 100 {
		wg.Go(func() { handle(sem) })
	}

	wg.Wait()

	elapsed := time.Since(start)

	fmt.Println(elapsed)
}
