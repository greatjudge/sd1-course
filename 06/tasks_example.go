package main

import (
	"fmt"
	"sync"
)

/*
Есть массив урлов - нужно сделать запросы по этим урлам.
Сделаем врокер пул
*/

func processUrl(url string) {
	fmt.Println("process url:", url)
}

func work(taskChan <-chan string) {
	for task := range taskChan {
		processUrl(task)
	}
}

func processUrls(urls []string, workersCount int) {
	var (
		taskChan = make(chan string)
		wg       = sync.WaitGroup{}
	)

	for range workersCount {
		wg.Go(func() {
			work(taskChan)
		})
	}

	go func() {
		for _, u := range urls {
			taskChan <- u
		}

		close(taskChan)
	}()

	wg.Wait()
}
