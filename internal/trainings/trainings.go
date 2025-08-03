package trainings

import (
	"fmt"
	"log"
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
	dataSeparate := strings.Split(datastring, ",")
	if len(dataSeparate) != 3 {
		return fmt.Errorf("wrong data")
	}

	t.Steps, err = strconv.Atoi(dataSeparate[0])
	if err != nil {
		return fmt.Errorf("conversion error: %w", err)
	}
	if t.Steps <= 0 {
		return fmt.Errorf("the number of steps must not be 0 or less")
	}

	t.TrainingType = dataSeparate[1]

	t.Duration, err = time.ParseDuration(dataSeparate[2])
	if err != nil {
		return fmt.Errorf("conversion time error: %w", err)
	}
	if t.Duration <= 0 {
		err := fmt.Errorf("invalid duration")
		log.Println(err)
		return err
	}

	return nil
}

func (t Training) ActionInfo() (string, error) {
	km := spentenergy.Distance(t.Steps, t.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	switch t.TrainingType {
	case "Ходьба":
		calories, err := spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
		info := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			t.TrainingType, t.Duration.Hours(), km, speed, calories)
		return info, nil
	case "Бег":
		calories, err := spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
		info := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			t.TrainingType, t.Duration.Hours(), km, speed, calories)
		return info, nil
	}
	return "", fmt.Errorf("неизвестный тип тренировки")
}
