package main

/*
пример mutext - mutex_example.go потокобезопасный кеш
пример semaphore - semaphore_example.go ограничение числа паралельных обращений к внешнему ресурсу
пример atomic - atomic_example.go инкремент метрик
пример executors - tasks_example.go worker pool для обработки массива url
пример events - event_example.go graceful shutdown
*/

func main() {
	// runSemaphoreExample()
	// runAtomicExample()

	/*
		urls := []string{
			"url1",
			"url2",
			"url3",
			"url4",
			"url5",
			"url6",
			"url7",
			"url8",
			"url9",
			"url10",
			"url11",
			"url12",
		}
		 processUrls(urls, 3)
	*/

	runWithShutdown()
}
