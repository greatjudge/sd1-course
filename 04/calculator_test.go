package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAverageCalculator_calculateAverage(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		in        []int
		expect    float64
		expectErr error
	}{
		{name: "nil", in: nil, expect: 0},
		{name: "пустой массив", in: []int{}, expect: 0},
		{name: "одно число в массиве", in: []int{5}, expect: 5},
		{name: "несколько чисел в массиве", in: []int{1, 2, 2, 4, 5}, expect: 2.8},
		{name: "массив нулей", in: []int{0, 0, 0, 0}, expect: 0},
		{name: "с отрицательными числами", in: []int{1, -1, 1, -1}, expectErr: ErrInvalidLowGrade},
		{name: "с минимальной и максимальной оценкой", in: []int{0, 100, 50}, expect: 50},
		{name: "слишком большое числа для оценки", in: []int{1000, 0, 1}, expectErr: ErrInvalidHighGrade},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			calculator := NewGradeCalculator()
			result, err := calculator.calculateAverage(tc.in)
			if tc.expectErr != nil {
				assert.ErrorIs(t, err, tc.expectErr)
				return
			}

			assert.NoError(t, err)
			assert.Equal(t, tc.expect, result)
		})
	}
}
