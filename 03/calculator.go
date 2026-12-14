package main

import (
	"fmt"
	"math"
)

type AverageCalculator struct {
}

func NewAverageCalculator() AverageCalculator {
	return AverageCalculator{}
}

func (a AverageCalculator) calculateAverage(nums []int) float64 {
	if len(nums) == 0 {
		return 0
	}

	s := 0
	for _, v := range nums {
		s += v
	}

	return float64(s) / float64(len(nums))
}

func main() {
	// тесты прошли, но не учли, что может быть массив с большим числом больших чисел,
	// в результате чего это приведет к переполнению и ответ получится неверным.

	largeNums := []int{math.MaxInt / 3, math.MaxInt / 3, math.MaxInt / 3, math.MaxInt / 3}

	result := NewAverageCalculator().calculateAverage(largeNums)

	fmt.Printf("result=%v, expected=%v\n", result, math.MaxInt/3)
}
