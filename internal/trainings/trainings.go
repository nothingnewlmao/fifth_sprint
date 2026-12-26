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
	Steps int
	TrainingType string
	Duration time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	subStrings := strings.Split(datastring, ",")

	if (len(subStrings) != 3) {
		return errors.New("неполное количество данных в строке")
	}

	steps, err := strconv.Atoi(subStrings[0])
	if (err != nil) {
		return errors.New("не удалось преобразовать количество шагов: неправильный формат введённых данных")
	}
	if steps <= 0 {
		return errors.New("введено некорректное количество шагов")
	}
	t.Steps = steps

	t.TrainingType = subStrings[1]

	duration, err := time.ParseDuration(subStrings[2])
	if err != nil {
		return errors.New("не удалось преобразовать длительность тренировки: неправильный формат введённых данных")
	}
	if duration <= 0 {
		return errors.New("введена некорректная продолжительность")
	}
	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) { 
	distance := spentenergy.Distance(t.Steps, t.Height)
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	var calories float64

	switch strings.ToLower(t.TrainingType) {
		case "ходьба":
			walkCalories, err := spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
			if err != nil {
				return "", errors.New("не удалось рассчитать количество потраченных калорий при ходьбе")	
			}
			calories = walkCalories
		case "бег":
			runCalories, err := spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
			if err != nil {
				return "", errors.New("не удалось рассчитать количество потраченных калорий при беге")	
			}
			calories = runCalories
		default:
			return "", errors.New("неизвестный тип тренировки")
	}

	return fmt.Sprintf(`Тип тренировки: %s
Длительность: %.2f ч.
Дистанция: %.2f км.
Скорость: %.2f км/ч
Сожгли калорий: %.2f
`, t.TrainingType, float64(t.Duration.Hours()), distance, meanSpeed, calories), nil
}
