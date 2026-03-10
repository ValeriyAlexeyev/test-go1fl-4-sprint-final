package spentcalories

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	parts := strings.Split(data, ",")
	if len(parts) != 3 {
		return 0, "", 0, fmt.Errorf("неверный формат данных тренировки: %q", data)
	}

	stepsStr := strings.TrimSpace(parts[0])
	kind := strings.TrimSpace(parts[1])
	durStr := strings.TrimSpace(parts[2])

	steps, err := strconv.Atoi(stepsStr)
	if err != nil {
		return 0, "", 0, fmt.Errorf("ошибка парсинга шагов: %w", err)
	}
	if steps <= 0 {
		return 0, "", 0, fmt.Errorf("количество шагов должно быть > 0")
	}

	dur, err := time.ParseDuration(durStr)
	if err != nil {
		return 0, "", 0, fmt.Errorf("ошибка парсинга продолжительности: %w", err)
	}
	if dur <= 0 {
		return 0, "", 0, fmt.Errorf("продолжительность должна быть > 0")
	}

	return steps, kind, dur, nil
}

func distance(steps int, height float64) float64 {
	stepLen := height * stepLengthCoefficient
	distMeters := float64(steps) * stepLen
	return distMeters / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	distKm := distance(steps, height)
	return distKm / duration.Hours()
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("шаги должны быть > 0")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("вес должен быть > 0")
	}
	if height <= 0 {
		return 0, fmt.Errorf("рост должен быть > 0")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("продолжительность должна быть > 0")
	}

	speed := meanSpeed(steps, height, duration)
	minutes := duration.Minutes()

	calories := (weight * speed * minutes) / minInH
	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("шаги должны быть > 0")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("вес должен быть > 0")
	}
	if height <= 0 {
		return 0, fmt.Errorf("рост должен быть > 0")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("продолжительность должна быть > 0")
	}

	speed := meanSpeed(steps, height, duration)
	minutes := duration.Minutes()

	calories := (weight * speed * minutes) / minInH
	calories *= walkingCaloriesCoefficient

	return calories, nil
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, kind, dur, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}

	distKm := distance(steps, height)
	speed := meanSpeed(steps, height, dur)

	var cals float64

	switch kind {
	case "Бег":
		cals, err = RunningSpentCalories(steps, weight, height, dur)
		if err != nil {
			log.Println(err)
			return "", err
		}
	case "Ходьба":
		cals, err = WalkingSpentCalories(steps, weight, height, dur)
		if err != nil {
			log.Println(err)
			return "", err
		}
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}

	res := fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		kind,
		dur.Hours(),
		distKm,
		speed,
		cals,
	)

	return res, nil
}
