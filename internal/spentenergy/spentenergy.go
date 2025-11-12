package spentenergy

import (
	"errors"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, errors.New("не верное значение для бега")
	}
	if weight <= 0 {
		return 0, errors.New("не верное значение для бега")
	}
	if height <= 0 {
		return 0, errors.New("не верное значение для бега")
	}
	if duration <= 0 {
		return 0, errors.New("не верное значение для бега")
	}

	avgSpeed := MeanSpeed(steps, height, duration)
	caloreis := (weight * avgSpeed * duration.Minutes()) / minInH

	caloriesWalking := caloreis * walkingCaloriesCoefficient

	return caloriesWalking, nil

}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, errors.New("значение не верно")
	}
	if weight <= 0 {
		return 0, errors.New("значение не верно")
	}
	if height <= 0 {
		return 0, errors.New("значение не верно")
	}
	if duration <= 0 {
		return 0, errors.New("значение не верно")
	}

	avgSpeed := MeanSpeed(steps, height, duration)

	calories := (weight * avgSpeed * duration.Minutes()) / minInH

	return calories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0
	}
	if duration <= 0 {
		return 0
	}

	resultDistance := Distance(steps, height)

	avgSpeed := resultDistance / duration.Hours()

	return avgSpeed
}

func Distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	lenSteps := height * stepLengthCoefficient
	multStep := float64(steps) * lenSteps

	resultStep := multStep / mInKm

	return float64(resultStep)
}
