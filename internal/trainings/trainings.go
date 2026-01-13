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
	var (
		inputData    []string
		steps        int
		trainingType string
		duration     time.Duration
	)

	inputData = strings.Split(datastring, ",")

	if len(inputData) != 3 {
		return errors.New("expected 3 input values in datastring")
	}

	steps, err = strconv.Atoi(inputData[0])

	if err != nil {
		return fmt.Errorf("error while parsing steps: %w", err)
	}

	if steps <= 0 {
		return errors.New("only positive steps allowed")
	}

	trainingType = inputData[1]

	duration, err = time.ParseDuration(inputData[2])

	if err != nil {
		return fmt.Errorf("error while parsing duration: %w", err)
	}

	if duration <= 0 {
		return errors.New("only positive duration expected")
	}

	t.Steps = steps
	t.Duration = duration
	t.TrainingType = trainingType

	return nil
}

func (t Training) ActionInfo() (string, error) {
	var (
		distance, meanSpeed, spentCalories float64
		actionInfo                         string
		err                                error
	)

	distance = spentenergy.Distance(t.Steps, t.Height)
	meanSpeed = spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	switch t.TrainingType {
	case "Бег":
		spentCalories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Ходьба":
		spentCalories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		err = errors.New("неизвестный тип тренировки")
	}

	if err != nil {
		return "", fmt.Errorf("%w", err)
	}

	actionInfo = fmt.Sprintf(`Тип тренировки: %s
Длительность: %.2f ч.
Дистанция: %.2f км.
Скорость: %.2f км/ч
Сожгли калорий: %.2f
`,
		t.TrainingType,
		t.Duration.Hours(),
		distance,
		meanSpeed,
		spentCalories)

	return actionInfo, nil
}
