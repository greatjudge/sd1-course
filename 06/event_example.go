package main

import (
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

/*
Graceful Shutdown
После получения сигнала
Перестаем принимать новые задачи
Завершаем текущие, освобождаем ресурсы
Останавливаем работу.

Получение сигнала - событие, на которое должны отреагировать несколько горутин.
*/

func backgroundProcess1(doneChan <-chan struct{}) {
	for {
		select {
		case <-doneChan:
			fmt.Println("Close process 1")
			return
		default:
			fmt.Println("process 1 work for 5 sec")
			time.Sleep(5 * time.Second)
		}
	}
}

func backgroundProcess2(doneChan <-chan struct{}) {
	for {
		select {
		case <-doneChan:
			fmt.Println("Close process 2")
			return
		default:
			fmt.Println("process 2 work for 5 sec")
			time.Sleep(5 * time.Second)
		}
	}
}

func runWithShutdown() {
	var (
		signals  = make(chan os.Signal, 1)
		doneChan = make(chan struct{})
		wg       = sync.WaitGroup{}
	)

	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(signals)

	go func() {
		sig := <-signals
		fmt.Println("Recieved signal:", sig)
		close(doneChan)
	}()

	wg.Go(func() {
		backgroundProcess1(doneChan)
	})

	wg.Go(func() {
		backgroundProcess2(doneChan)
	})

	wg.Wait()

	fmt.Println("app closed")

}
