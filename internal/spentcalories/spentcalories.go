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
	parsedData := strings.Split(data, ",")
	if len(parsedData) != 3 {
		return 0, "", 0, errors.New("Длина слайса не равна трем")
	}
	parsedSteps, err := strconv.Atoi(parsedData[0])
	if err != nil {
		fmt.Println(err.Error())
		return 0, "", 0, err
	}
	if parsedSteps <= 0 {
		return 0, "", 0, errors.New("Количество шагов указано некорректно")
	}

	parsedActivityName := parsedData[1]

	parsedTime, err := time.ParseDuration(parsedData[2])
	if err != nil {
		fmt.Println(err.Error())
		return 0, "", 0, err
	}
	if parsedTime <= 0 {
		return 0, "", 0, errors.New("Длительность указана некорректно")
	}
	return parsedSteps, parsedActivityName, parsedTime, nil
}

func distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	distance := (float64(steps) * float64(stepLength)) / mInKm
	return distance
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	distance := distance(steps, height)
	meanSpeed := distance / duration.Hours()
	return meanSpeed
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, activityName, time, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}
	if steps <= 0 || activityName == "" || time <= 0 {
		log.Println("Переданы некорректные данные")
		return "", err
	}

	switch activityName {
	case "Бег":
		activityName := "Бег"
		distance := distance(steps, height)
		timeforPrint := fmt.Sprintf("%.2f", time.Hours())
		meanSpeed := meanSpeed(steps, height, time)
		spentCalories, _ := RunningSpentCalories(steps, weight, height, time)
		formattedData := fmt.Sprintf("Тип тренировки: %s\nДлительность: %v ч.\nДистанция: %.2F км.\nСкорость: %.2F км/ч\nСожгли калорий: %.2F\n", activityName, timeforPrint, distance, meanSpeed, spentCalories)
		return formattedData, nil
	case "Ходьба":
		activityName := "Ходьба"
		distance := distance(steps, height)
		timeforPrint := fmt.Sprintf("%.2f", time.Hours())
		meanSpeed := meanSpeed(steps, height, time)
		spentCalories, _ := WalkingSpentCalories(steps, weight, height, time)
		formattedData := fmt.Sprintf("Тип тренировки: %s\nДлительность: %v ч.\nДистанция: %.2F км.\nСкорость: %.2F км/ч\nСожгли калорий: %.2F\n", activityName, timeforPrint, distance, meanSpeed, spentCalories)
		return formattedData, nil
	default:
		return "", errors.New("неизвестный тип тренировки")
	}
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("введенные данные некорректны")
	}
	meanSpeed := meanSpeed(steps, height, duration)
	spentCalories := (weight * meanSpeed * duration.Minutes()) / minInH
	return spentCalories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("введенные данные некорректны")
	}
	meanSpeed := meanSpeed(steps, height, duration)
	spentCalories := (weight * meanSpeed * duration.Minutes()) / minInH * walkingCaloriesCoefficient
	return spentCalories, nil
}
