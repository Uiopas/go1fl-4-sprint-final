package daysteps

import (
	"errors"
	"fmt"
	"log"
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

// parsePackage парсит строку вида "steps,duration".
func parsePackage(data string) (int, time.Duration, error) {
	sliceData := strings.Split(data, ",")
	if len(sliceData) != 2 {
		return 0, 0, errors.New("invalid data: expected 'steps,duration'")
	}
	steps, err := strconv.Atoi(sliceData[0])
	if err != nil {
		return 0, 0, err
	}
	if steps <= 0 {
		return 0, 0, errors.New("invalid data: steps must be > 0")
	}
	walk, err := time.ParseDuration(sliceData[1])
	if err != nil {
		return 0, 0, err
	}
	if walk <= 0 {
		return 0, 0, fmt.Errorf("invalid duration: %w", err)
	}
	return steps, walk, nil
}

// DayActionInfo формирует отчёт по шагам.
func DayActionInfo(data string, weight, height float64) string {
	steps, walk, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}
	if steps <= 0 {
		log.Println("invalid steps: must be > 0")
		return ""
	}
	if weight <= 0 || height <= 0 {
		log.Println("invalid anthropometrics: weight and height must be > 0")
		return ""
	}
	distKm := (float64(steps) * stepLength) / mInKm
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, walk)
	if err != nil {
		log.Println("failed to calculate calories:", err)
		return ""
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distKm, calories)
}
