package daysteps // парсинг данных о дневной активности

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

// парсит строку с данными в структуру
func (ds *DaySteps) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
		return fmt.Errorf("len slices are not 2")
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("invalid steps format: %w", err)
	}
	ds.Steps = steps

	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		return fmt.Errorf("invalid duration format: %w", err)
	}
	ds.Duration = duration

	if steps <= 0 || duration <= 0 {
		return fmt.Errorf("parameters are zero or below zero")
	}

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distanse := spentenergy.Distance(ds.Steps, ds.Personal.Height)
	walkingSpentCalories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Personal.Weight, ds.Personal.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("invalid walkingSpentCalories format: %w", err)
	}

	infoDaySteps := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distanse, walkingSpentCalories)
	return infoDaySteps, nil
}
