package spentenergy

import (
	"fmt"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func validateParams(steps int, weight, height float64, duration time.Duration) error {
	if steps <= 0 {
		return fmt.Errorf("steps should be greater than zero, steps: %v", steps)
	}
	if height <= 0 || height > 3 {
		return fmt.Errorf("height should be greater than zero and less than 3, height: %v", height)
	}
	if weight <= 0 || weight > 700 {
		return fmt.Errorf("weight should be greater than zero and less than 700, weight: %v", weight)
	}
	if duration <= 0 {
		return fmt.Errorf("duration should be greater than zero, duration: %v", duration)
	}
	return nil
}

// WalkingSpentCalories применяет к расходу калорий при беге коэффициент ходьбы.
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	runningCalories, err := RunningSpentCalories(steps, weight, height, duration)
	if err != nil {
		return 0, err
	}
	return runningCalories * walkingCaloriesCoefficient, nil
}

// RunningSpentCalories возвращает расход в ккал за время бега.
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if err := validateParams(steps, weight, height, duration); err != nil {
		return 0, err
	}
	var meanSpeed float64 = MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	calories := (weight * meanSpeed * durationInMinutes) / minInH
	return calories, nil

}

// MeanSpeed возвращает среднюю скорость в км/ч.
func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 || steps < 0 {
		return 0
	}
	var distance float64 = Distance(steps, height)
	var speed float64 = distance / duration.Hours()
	return speed
}

// Distance возвращает дистанцию в километрах по числу шагов и росту в метрах.
func Distance(steps int, height float64) float64 {
	var distance float64 = height * stepLengthCoefficient * float64(steps) / mInKm
	return distance
}
