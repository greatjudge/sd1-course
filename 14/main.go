package main

import "fmt"

func main() {
	arr := []int{1}

	fmt.Println(arr[0:0]) // check
	fmt.Println(arr[1:])
}

/*
	{true} sort(arr) {
			для любого i: 0 <= i < len(arr) - 1 выполнено arr[i] <= arr[i+1]
	}

Докажем, используя принцип полной индукции (утверждение Q, n = len(arr)):
для массива с числом элементов 0 или 1 постусловие выполняется так как пустое множество для значений i (0 <= i < -1, 0 <= i < 0 соответственно).

	для p := partition(arr) предусловие выполнено, поэтому выполнено постусловие, обозначим Qp = {
			0 <= p < len(arr) and
			для любого l: 0 <= l < p выполнено arr[l] <= arr[p]
			для любого r: p + 1 <= r < len(arr) выполнено arr[r] > arr[p]
	}

По предположению индукции тройка функции QuickSort выполняется для массивов меньшей длины.

n1 = len(arr[0:p]) = p, 0 <= n1 < len(arr) = n
n2 = len(arr[p+1:]) = len(arr) - p - 1, -1 < n2 <= len(arr) - 1

Значит для обоих подмассивом выполнено постусловие.

Тогда с учетом сдвига индекса от среза слайса:

	первый вызов даст выполнение {
		для любого i: 0 <= i < p-1 arr[i] <= arr[i+1]
	}, обозначим Q1

	второй {
		для любого i: p+1 <= i < len(arr) - 1 выполнено arr[i] <= arr[i+1]
	}, обозначим Q2

рассмотрим элементы получившегося массива
 1. для 0 <= i < p - 1 В силу Q1 arr[i] <= arr[i+1].
 2. для i = p - 1. В Qp возьмем l = p - 1 тогда верно arr[p - 1] <= arr[p] или оно же arr[i] <= [i+1].
 3. для i = p.
    3.1. Если p = len(arr) - 1, то доказали постусловие основной функции.
    3.2. Если p < len(arr) - 1, то p + 1 < len(arr).  В Qp возьмем r = p + 1 и будет верно arr[p+1] > arr[p] или оно же arr[i+1] > arr[i]. А значит и верно arr[i+1] >= arr[i].
 4. для p + 1 <= i < len(arr) - 1 в силу Q2 выполнено arr[i] <= arr[i+1].
*/
func QuickSort(arr []int) {
	if len(arr) < 2 {
		return
	}

	p := partition(arr)

	QuickSort(arr[0:p])
	QuickSort(arr[p+1:])
}

/*
	{len(arr) > 1?} p := partition(arr) {
		0 <= p < len(arr) and
		для любого l: 0 <= l < p выполнено arr[l] <= arr[p]
		для любого r: p + 1 <= r < len(arr) выполнено arr[r] > arr[p]
	}
*/
func partition(arr []int) int {
	return 0
}
