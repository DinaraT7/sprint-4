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
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	// TODO: реализовать функцию

	parts := strings.Split(data, ",")
	if len(parts) != 3 {
		return 0, "", 0, errors.New("ошибка")
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, "", 0, err
	}

	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return 0, "", 0, err
	}

	return steps, duration, nil
}

func distance(steps int, height float64) float64 {
	// TODO: реализовать функцию

	stepLength := height * stepLengthCoefficient
	totalDistanceMeters := float64(steps) * stepLength
	return totalDistanceMeters / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию

	if duration <= 0 {
		return 0
	}
	dist := distance(steps, height)
	if dist == 0 {
		return 0
	}
	hours := duration.Hours()
	speed := dist / hours

	return speed
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// TODO: реализовать функцию

	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}

	switch activity {
	case "Ходьба":
		calories, errCal := WalkingSpentCalories(steps, weight, height, duration)
		if errCal != nil {
			log.Println(errCal)
			return "", errCal
		}
		dist := distance(steps, height)
		speed := meanSpeed(steps, height, duration)

		// Шаг 4: формируем и возвращаем строку
		return fmt.Sprintf(
			"Тип тренировки: Ходьба\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f",
			duration.Hours(), dist, speed, calories,
		), nil

	case "Бег":
		calories, errCal := RunningSpentCalories(steps, weight, height, duration)
		if errCal != nil {
			log.Println(errCal)
			return "", errCal
		}
		dist := distance(steps, height)
		speed := meanSpeed(steps, height, duration)

		return fmt.Sprintf(
			"Тип тренировки: Бег\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f",
			duration.Hours(), dist, speed, calories,
		), nil

	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию

	if steps < 0 {
		return 0, fmt.Errorf("количество шагов не может быть отрицательным")
	}

	if weight <= 0 {
		return 0, fmt.Errorf("вес должен быть положительным")
	}

	if height <= 0 {
		return 0, fmt.Errorf("рост должен быть положительным")
	}

	if duration <= 0 {
		return 0, fmt.Errorf("продолжительность должна быть положительной")
	}

	averageSpeed := meanSpeed(steps, height, duration)

	durationInMinutes := duration.Minutes()
	calories := (weight * averageSpeed * durationInMinutes) / minInH

	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию

	if steps < 0 {
		return 0, fmt.Errorf("количество шагов не может быть отрицательным")
	}

	if weight <= 0 {
		return 0, fmt.Errorf("вес должен быть положительным")
	}

	if height <= 0 {
		return 0, fmt.Errorf("рост должен быть положительным")
	}

	if duration <= 0 {
		return 0, fmt.Errorf("продолжительность должна быть положительной")
	}

	averageSpeed := meanSpeed(steps, height, duration)

	durationInMinutes := duration.Minutes()
	calories := ((weight * averageSpeed * durationInMinutes) / minInH) * walkingCaloriesCoefficient

	return calories, nil
}
