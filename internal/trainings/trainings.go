package trainings

import (
	"time"
	"strings"
	"errors"
	"strconv"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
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
	// TODO: реализовать функцию
	return "", nil
}
