package daysteps

import (
	"fmt"
	"log"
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
	dataSeparate := strings.Split(datastring, ",")
	if len(dataSeparate) != 2 {
		err := fmt.Errorf("wrong data")
		log.Println(err)
		return err
	}

	ds.Steps, err = strconv.Atoi(dataSeparate[0])
	if err != nil {
		return fmt.Errorf("conversion error: %w", err)
	}
	if ds.Steps <= 0 {
		err := fmt.Errorf("the number of steps must not be 0 or less")
		log.Println(err)
		return err
	}

	ds.Duration, err = time.ParseDuration(dataSeparate[1])
	if err != nil {
		return fmt.Errorf("conversion time error %w", err)
	}
	if ds.Duration <= 0 {
		err := fmt.Errorf("wrong time")
		log.Println(err)
		return err
	}

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)

	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	info := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, calories)
	return info, nil
}
