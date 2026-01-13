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
	if steps <= 0 {
		return 0, errors.New("only positive steps allowed")
	}

	if duration <= 0 {
		return 0, errors.New("only positive duration allowed")
	}

	if weight <= 0 {
		return 0, errors.New("only positive weight allowed")
	}

	if height <= 0 {
		return 0, errors.New("only positive height allowed")
	}

	calories, err := RunningSpentCalories(steps, weight, height, duration)

	return calories * walkingCaloriesCoefficient, err
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("only positive steps allowed")
	}

	if duration <= 0 {
		return 0, errors.New("only positive duration allowed")
	}

	if weight <= 0 {
		return 0, errors.New("only positive weight allowed")
	}

	if height <= 0 {
		return 0, errors.New("only positive height allowed")
	}

	meanSpeed := MeanSpeed(steps, height, duration)

	return (duration.Minutes() * weight * meanSpeed) / float64(minInH), nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps < 0 {
		return 0
	}

	if duration <= 0 {
		return 0
	}

	distance := Distance(steps, height)

	return distance / duration.Hours()
}

func Distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	return stepLength * float64(steps) / float64(mInKm)
}
