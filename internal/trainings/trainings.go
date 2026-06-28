package trainings // парсинг строк с данными и формирование строки с информацией о тренировках

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

// парсит строку с данными в структуру
func (t *Training) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")
	if len(parts) != 3 {
		return fmt.Errorf("len slices are not 3")
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("invalid steps format: %w", err)
	}
	t.Steps = steps

	t.TrainingType = parts[1]

	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return fmt.Errorf("invalid duration format: %w", err)
	}
	t.Duration = duration

	if steps <= 0 || duration <= 0 {
		return fmt.Errorf("parameters are zero or below zero")
	}

	return nil
}

// возвращает строку с данными о тренировке
func (t Training) ActionInfo() (string, error) {
	distanceTraining := spentenergy.Distance(t.Steps, t.Personal.Height)
	averageSpeed := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)

	switch t.TrainingType {
	case "Бег":
		runningSpentCalories, err := spentenergy.RunningSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("invalid runningSpentCalories format: %w", err)
		}
		runOutput := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distanceTraining, averageSpeed, runningSpentCalories)
		return runOutput, nil
	case "Ходьба":
		walkingSpentCalories, err := spentenergy.WalkingSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("invalid walkingSpentCalories format: %w", err)
		}
		walkOutput := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distanceTraining, averageSpeed, walkingSpentCalories)
		return walkOutput, nil
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}
}
