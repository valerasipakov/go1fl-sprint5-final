package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

// DaySteps хранит данные о дневной прогулке и её участнике.
type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

// Parse разбирает строку «шаги,длительность». При ошибке данные сохраняются без изменений.
func (ds *DaySteps) Parse(data string) (err error) {
	parts := strings.Split(data, ",")
	if len(parts) != 2 {
		return fmt.Errorf("invalid day steps format: %q", data)
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("invalid steps: %w", err)
	}

	if steps <= 0 {
		return fmt.Errorf("steps must be positive, got %d", steps)
	}

	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		return fmt.Errorf("invalid duration: %w", err)
	}

	if duration <= 0 {
		return fmt.Errorf("duration must be positive, got %v", duration)
	}

	ds.Steps = steps
	ds.Duration = duration

	return nil
}

// ActionInfo формирует отчёт о прогулке.
func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)

	calories, err := spentenergy.WalkingSpentCalories(
		ds.Steps,
		ds.Weight,
		ds.Height,
		ds.Duration,
	)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf(
		"Количество шагов: %d.\n"+
			"Дистанция составила %.2f км.\n"+
			"Вы сожгли %.2f ккал.\n",
		ds.Steps,
		distance,
		calories,
	), nil
}
