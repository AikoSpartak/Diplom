package handler

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// текущая дата, относительно которой ищем следующую
// стартовая дата задачи (строка 20060102)
// repeat — правило повторения
func NextDate(now time.Time, dstart string, repeat string) (string, error) {

	date, err := time.Parse("20060102", dstart)
	if err != nil {
		return "", fmt.Errorf("invalid date")
	}

	splitRepeat := strings.Fields(repeat)
	if len(splitRepeat) == 0 {
		return "", fmt.Errorf("empty repeat")
	}

	switch splitRepeat[0] {

	case "y":
		if len(splitRepeat) != 1 {
			return "", fmt.Errorf("invalid repeat format")
		}

		for {
			date = date.AddDate(1, 0, 0)
			if afterNow(date, now) {
				break
			}
		}

	case "d":
		if len(splitRepeat) != 2 {
			return "", fmt.Errorf("invalid repeat format")
		}

		interval, err := strconv.Atoi(splitRepeat[1])
		if err != nil {
			return "", fmt.Errorf("invalid number")
		}

		if interval < 1 || interval > 400 {
			return "", fmt.Errorf("invalid interval")
		}

		for {
			date = date.AddDate(0, 0, interval)
			if afterNow(date, now) {
				break
			}
		}

	default:
		return "", fmt.Errorf("unsupported repeat")
	}

	return date.Format("20060102"), nil
}

func afterNow(date, now time.Time) bool {
	return date.After(now)
}
