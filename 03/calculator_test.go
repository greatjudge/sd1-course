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

		{name: "empty", in: []int{}, expect: 0},
		{name: "one number", in: []int{5}, expect: 5},
		{name: "six numbers", in: []int{1, 2, 2, 4, 5}, expect: 2.8},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			calculator := AverageCalculator{}

			assert.Equal(t, tc.expect, calculator.calculateAverage(tc.in))
		})
	}
}
