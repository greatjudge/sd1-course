package main

import (
	"fmt"
	"sync"
)

/*
Возникает состояние гонки.
увеличение counter - не является атомарной операцией, а состоит как минимум из двух:
1) прочитать текущее значение counter
2) записать counter + 1


Например два потока A и B и одно ядро.
1. A читает текущее значени counter = 0. Ресурс выполнения переходит к потоку B.
2. B читает текущее значение counter = 0 и записывает 1. Ресурс выполнения переходит к потоку A.
3. A продолжает выполнение с уже прочитанным counter = 0 и записывает 1.

В итоге в counter лежит 1, а не 2.
При большем числе ядер и параллельно выполняющимся потоков ситуация только ухудшается
*/

func main() {
	// counter()
	counterFixed()
}

func counter() {
	numOfGorutines := 10
	counter := 0
	wg := sync.WaitGroup{}

	for range numOfGorutines {
		wg.Add(1)
		go func() {
			defer wg.Done()

			for range 100000 {
				counter++
			}
		}()
	}

	wg.Wait()

	fmt.Println("Final value", counter)

}

/*
Решение - например использовать блокировку (mutex).
Поток берет блокировку на ресурс, делает необходимые действия, и отпускает блокировку.
Пока ресурс заблокирован, другие потоки не могут продолжить работу с ним и встают в ожидание освобождения ресурса.
*/

func counterFixed() {
	numOfGorutines := 10
	counter := 0
	wg := sync.WaitGroup{}
	mu := sync.Mutex{}

	for range numOfGorutines {
		wg.Add(1)
		go func() {
			defer wg.Done()

			for range 100000 {
				mu.Lock()
				counter++
				mu.Unlock()
			}
		}()
	}

	wg.Wait()

	fmt.Println("Final value", counter)

}
