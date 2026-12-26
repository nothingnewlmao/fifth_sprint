package daysteps

import (
	"errors"
	"strconv"
	"strings"
	"time"
	"fmt"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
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
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", errors.New("возникла ошибка при попытке вычислить кол-во сожжённых калорий")
	}
	
	return fmt.Sprintf(`Количество шагов: %d.
Дистанция составила %.2f км.
Вы сожгли %.2f ккал.
`, ds.Steps, distance, calories), nil
}
