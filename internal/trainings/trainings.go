package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")
	if len(parts) != 3 {
		return errors.New("некорректный формат строки")
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return errors.New("ошибка преобразования шагов")
	}

	if steps <= 0 {
		return errors.New("количество шагов должно быть больше 0")
	}

	t.Steps = steps

	t.TrainingType = parts[1]

	parsedTime, err := time.ParseDuration(parts[2])
	if err != nil {
		return errors.New("неверный формат продолжительности")
	}

	if parsedTime <= 0 {
		return errors.New("продолжительность должна быть больше 0")
	}

	t.Duration = parsedTime

	return nil
}

func (t Training) ActionInfo() (string, error) {
	if t.Steps <= 0 || t.Weight <= 0 || t.Height <= 0 || t.Duration <= 0 {
		return "", errors.New("некорректные данные для расчёта")
	}

	dist := spentenergy.Distance(t.Steps, t.Height)
	averageSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	var calories float64
	var err error

	switch strings.ToLower(t.TrainingType) {
	case "бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", errors.New("неизвестный тип тренировки")
	}

	if err != nil {
		return "", err
	}

	result := fmt.Sprintf(
		"Тип тренировки: %s\n"+
			"Длительность: %.2f ч.\n"+
			"Дистанция: %.2f км.\n"+
			"Скорость: %.2f км/ч\n"+
			"Сожгли калорий: %.2f\n",
		t.TrainingType, t.Duration.Hours(), dist, averageSpeed, calories)
	return result, nil
}
