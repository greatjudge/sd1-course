package main

import "errors"

var (
	ErrInvalidLowGrade  = errors.New("grade is less then minimum grade")
	ErrInvalidHighGrade = errors.New("grade is greater then maximum grade")
)

type GradeCalculator struct {
}

func NewGradeCalculator() GradeCalculator {
	return GradeCalculator{}
}

func (a GradeCalculator) calculateAverage(nums []int) (float64, error) {
	if len(nums) == 0 {
		return 0, nil
	}

	// оценки имеют допустимые значения, поэтому нужно проверить, что оценки валидны
	minGrade := 0
	maxGrade := 100
	s := 0
	for _, v := range nums {
		if v < minGrade {
			return 0, ErrInvalidLowGrade
		}

		if v > maxGrade {
			return 0, ErrInvalidHighGrade
		}

		s += v
	}

	return float64(s) / float64(len(nums)), nil
}
