package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	fields := strings.Split(data, ",")
	if len(fields) != 2 {
		return 0, 0, fmt.Errorf("ожидались количество шагов и длительность")
	}
	steps, err := strconv.Atoi(fields[0])
	if err != nil || steps <= 0 {
		return 0, 0, fmt.Errorf("некорректное количество шагов: %q", fields[0])
	}
	duration, err := time.ParseDuration(fields[1])
	if err != nil || duration <= 0 {
		return 0, 0, fmt.Errorf("некорректная длительность: %q", fields[1])
	}
	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		return ""
	}
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		return ""
	}
	distance := float64(steps) * stepLength / mInKm
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distance, calories)
}
