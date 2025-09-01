package daysteps

import (
	"errors"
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

func (ds *DaySteps) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
		return errors.New("некорректный формат строки")
	}

	if strings.Contains(parts[0], " ") || strings.Contains(parts[1], " ") {
		return errors.New("ввод содержит пробелы")
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return errors.New("неверное количество шагов")
	}
	if steps <= 0 {
		return errors.New("количество шагов должно быть положительным")
	}

	ds.Steps = steps

	parsedTime, err := time.ParseDuration(parts[1])
	if err != nil {
		return errors.New("неверный формат продолжительности")
	}

	if parsedTime <= 0 {
		return errors.New("продолжительность должна быть положительной")
	}

	ds.Duration = parsedTime

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	if ds.Steps <= 0 || ds.Weight <= 0 || ds.Height <= 0 || ds.Duration <= 0 {
		return "", errors.New("некорректные данные для расчёта")
	}

	dist := spentenergy.Distance(ds.Steps, ds.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	result := fmt.Sprintf("Количество шагов: %d.\n"+"Дистанция составила %.2f км.\n"+"Вы сожгли %.2f ккал.\n", ds.Steps, dist, calories)

	return result, nil
}
