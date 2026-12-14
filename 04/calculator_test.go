package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAverageCalculator_calculateAverage(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		in     []int
		expect float64
	}{
		{name: "nil", in: nil, expect: 0},
		{name: "пустой массив", in: []int{}, expect: 0},
		{name: "одно число в массиве", in: []int{5}, expect: 5},
		{name: "несколько чисел в массиве", in: []int{1, 2, 2, 4, 5}, expect: 2.8},
		{name: "массив нулей", in: []int{0, 0, 0, 0}, expect: 0},
		{name: "с отрицательными числами", in: []int{1, -1, 1, -1}, expect: 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			calculator := NewGradeCalculator()

			assert.Equal(t, tc.expect, calculator.calculateAverage(tc.in))
		})
	}
}
