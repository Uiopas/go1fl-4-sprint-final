package spentcalories

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

// parseTraining парсит строку, переводит данные из строки в соответствующие типы и возвращает эти значения.
func parseTraining(data string) (int, string, time.Duration, error) {
	parts := strings.Split(data, ",")
	if len(parts) != 3 {
		return 0, "", 0, errors.New("invalid data: expected 3 fields (steps, activity, duration)")
	}
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, "", 0, err
	}
	if steps <= 0 {
		return 0, "", 0, errors.New("invalid steps: must be > 0")
	}
	dur, err := time.ParseDuration(parts[2])
	if err != nil {
		return 0, "", 0, err
	}
	if dur <= 0 {
		return 0, "", 0, errors.New("invalid duration: must be > 0")
	}
	return steps, parts[1], dur, nil
}

// distance возвращает дистанцию в километрах.
func distance(steps int, height float64) float64 {
	return (float64(steps) * (height * stepLengthCoefficient)) / mInKm
}

// meanSpeed возвращает среднюю скорость (км/ч).
func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	dist := distance(steps, height)
	hours := duration.Hours()
	if hours == 0 {
		return 0
	}
	return dist / hours
}

// TrainingInfo формирует текстовый отчёт о тренировке.
// Парсит входные данные, вычисляет дистанцию, среднюю скорость и калории.
func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, activity, dur, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}
	distKm := distance(steps, height)
	avgSpeed := meanSpeed(steps, height, dur)

	var calories float64
	switch activity {
	case "Ходьба":
		calories, err = WalkingSpentCalories(steps, weight, height, dur)
		if err != nil {
			log.Println(err)
			return "", err
		}
	case "Бег":
		calories, err = RunningSpentCalories(steps, weight, height, dur)
		if err != nil {
			log.Println(err)
			return "", err
		}
	default:
		return "", errors.New("неизвестный тип тренировки")
	}

	report := fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		activity, dur.Hours(), distKm, avgSpeed, calories,
	)
	return report, nil
}

// RunningSpentCalories рассчитывает потраченные калории для бега.
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	return spentCalories(steps, weight, height, duration, 1.0)
}

// WalkingSpentCalories рассчитывает потраченные калории для ходьбы.
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	return spentCalories(steps, weight, height, duration, walkingCaloriesCoefficient)
}

// spentCalories общая функция расчёта калорий для активности.
func spentCalories(steps int, weight, height float64, duration time.Duration, coeff float64) (float64, error) {
	if err := checkParameters(steps, weight, height, duration); err != nil {
		return 0, err
	}

	avgSpeed := meanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	calories := (weight * avgSpeed * durationInMinutes) / minInH

	return calories * coeff, nil
}

// checkParameters проверяет входные параметры расчётов.
func checkParameters(steps int, weight, height float64, duration time.Duration) error {
	if steps <= 0 {
		return errors.New("steps must be positive")
	}
	if weight <= 0 {
		return errors.New("weight must be positive")
	}
	if height <= 0 {
		return errors.New("height must be positive")
	}
	if duration <= 0 {
		return errors.New("duration must be positive")
	}
	return nil
}
