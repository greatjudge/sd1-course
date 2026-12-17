package main

import (
	"fmt"
	"sync"
	"time"
)

/*
Пример вывода:
Process 1 acquired lock 1
Process 2 acquired lock 2

Возникает взаимная блокировка:
Процесс 1 ждет, когда Процесс 2 освободит блокировку 2
Процесс 2 ждет, когда Процесс 1 освободит блокировку 1

Почему так происходит, пример:
1. Процесс 1 начинает работу, берет блокировку 1. Засыпает.
2. Процесс 2 начинает работу (параллельно или асинхронно) и берет блокировку 2.
3. Процесс 1 просыпается и доходит до строки с блокировкой 2 и начинает ждать, когда Процесс 2 освободит блокировку 2.
4. Процесс 2 доходит до строки с блокировкой 1 и начинает ждать, когда процесс 1 освободит блокировку 1.
*/
func deadlock() {
	wg := sync.WaitGroup{}
	mu1 := sync.Mutex{}
	mu2 := sync.Mutex{}

	process1 := func() {
		defer wg.Done()

		mu1.Lock()

		fmt.Println("Process 1 acquired lock 1")

		time.Sleep(50 * time.Millisecond)

		mu2.Lock()
		fmt.Println("Process 1 acquired lock 2")
		mu2.Unlock()

		mu1.Unlock()
	}

	process2 := func() {
		defer wg.Done()

		mu2.Lock()

		fmt.Println("Process 2 acquired lock 2")

		time.Sleep(50 * time.Millisecond)

		mu1.Lock()
		fmt.Println("Process 2 acquired lock 1")
		mu1.Unlock()

		mu2.Unlock()
	}

	wg.Add(2)
	go process1()
	go process2()

	wg.Wait()

	fmt.Println("Finished")
}

/*
Возможное решение: брать блокировку в одинаковом поряде, например
сначала блокировка 1 затем 2.

Пример вывода:
Process 2 acquired lock 1
Process 2 acquired lock 2
Process 1 acquired lock 1
Process 1 acquired lock 2
Finished
*/
func deadlockFixed() {
	wg := sync.WaitGroup{}
	mu1 := sync.Mutex{}
	mu2 := sync.Mutex{}

	process1 := func() {
		defer wg.Done()

		mu1.Lock()

		fmt.Println("Process 1 acquired lock 1")

		time.Sleep(50 * time.Millisecond)

		mu2.Lock()
		fmt.Println("Process 1 acquired lock 2")
		mu2.Unlock()

		mu1.Unlock()
	}

	process2 := func() {
		defer wg.Done()

		mu1.Lock()

		fmt.Println("Process 2 acquired lock 1")

		time.Sleep(50 * time.Millisecond)

		mu2.Lock()
		fmt.Println("Process 2 acquired lock 2")
		mu2.Unlock()

		mu1.Unlock()
	}

	wg.Add(2)
	go process1()
	go process2()

	wg.Wait()

	fmt.Println("Finished")
}
