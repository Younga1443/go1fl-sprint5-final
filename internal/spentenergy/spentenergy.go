package spentenergy // расчет средней скорости, пройденной дистанции и потраченных каллорий при ходьбе и беге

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

// количество каллорий при ходьбе
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || height <= 0 || weight <= 0 || duration <= 0 {
		return 0, fmt.Errorf("parameters are zero or below zero")
	}
	return ((weight * MeanSpeed(steps, height, duration) * duration.Minutes()) / minInH) * walkingCaloriesCoefficient, nil
}

// количество каллорий при беге
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || height <= 0 || weight <= 0 || duration <= 0 {
		return 0, fmt.Errorf("parameters are zero or below zero")
	}
	MeanSpeed(steps, height, duration)
	return (weight * MeanSpeed(steps, height, duration) * duration.Minutes()) / minInH, nil
}

// средняя скорость
func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps <= 0 || height <= 0 || duration <= 0 {
		return 0
	}
	return Distance(steps, height) / duration.Hours()
}

// дистанция в километрах
func Distance(steps int, height float64) float64 {
	if steps <= 0 || height <= 0 {
		return 0
	}
	return ((height * stepLengthCoefficient) * float64(steps)) / float64(mInKm)
}
