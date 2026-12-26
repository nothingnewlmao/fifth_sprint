package daysteps

import (
	"time"
	"strings"
	"errors"
	"strconv"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
)

type DaySteps struct {
	Steps int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	subStrings := strings.Split(datastring, ",")

	if (len(subStrings) != 2) {
		return errors.New("неверный формат введённых данных")
	}

	steps, err := strconv.Atoi(subStrings[0])
	if err != nil {
		return errors.New("шаги введены в неверном формате")
	}
	if (steps <= 0) {
		return errors.New("некорректное количество шагов")
	}
	ds.Steps = steps

	duration, err := time.ParseDuration(subStrings[1])
	if err != nil {
		return errors.New("продолжительность тренировки получена в неправильном формате")
	}
	if (duration <= 0) {
		return errors.New("продолжительность тренировки не может быть нулевой или отрицательной")
	}
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	return "", nil
}
