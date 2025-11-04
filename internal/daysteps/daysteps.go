package daysteps

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	spentcalories "github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {

	parsedData := strings.Split(data, ",")
	if len(parsedData) != 2 {
		return 0, 0, errors.New("Длина слайса не равна двум")
	}

	parsedSteps, err := strconv.Atoi(parsedData[0])
	if err != nil {
		log.Println(err)
		return 0, 0, err
	}
	if parsedSteps <= 0 {
		return 0, 0, errors.New("Количество шагов указано некорректно")
	}

	parsedTime, err := time.ParseDuration(parsedData[1])
	if err != nil {
		log.Println(err)
		return 0, 0, err
	}
	if parsedTime <= 0 {
		return 0, 0, errors.New("Длительность указана некорректно")
	}
	return parsedSteps, parsedTime, nil
}

func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}
	if steps <= 0 {
		return ""
	}
	distanceInKilometers := (float64(steps) * stepLength) / mInKm
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	resultString := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2F км.\nВы сожгли %.2F ккал.\n", steps, distanceInKilometers, calories)
	return resultString
}
