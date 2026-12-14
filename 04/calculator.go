package main

type GradeCalculator struct {
}

func NewGradeCalculator() GradeCalculator {
	return GradeCalculator{}
}

func (a GradeCalculator) calculateAverage(nums []int) float64 {
	if len(nums) == 0 {
		return 0
	}

	s := 0
	for _, v := range nums {
		s += v
	}

	return float64(s) / float64(len(nums))
}
