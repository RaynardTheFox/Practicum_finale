package api

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

const DateFormat = "20060102"

func afterNow(date, now time.Time) bool {
	d := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.Local)
	n := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	return d.After(n)
}

func parseDate(s string) (time.Time, error) {
	return time.ParseInLocation(DateFormat, s, time.Local)
}

// NextDate возвращает следующую дату выполнения задачи по правилу repeat.
func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", fmt.Errorf("empty repeat rule")
	}

	date, err := parseDate(dstart)
	if err != nil {
		return "", err
	}

	parts := strings.Fields(repeat)
	if len(parts) == 0 {
		return "", fmt.Errorf("invalid repeat rule")
	}

	switch parts[0] {
	case "d":
		return nextDateByDays(now, date, parts)
	case "y":
		if len(parts) != 1 {
			return "", fmt.Errorf("invalid repeat rule")
		}
		return nextDateYearly(now, date)
	case "w":
		return nextDateWeekly(now, date, parts)
	case "m":
		return nextDateMonthly(now, date, parts)
	default:
		return "", fmt.Errorf("invalid repeat rule")
	}
}

func nextDateByDays(now, date time.Time, parts []string) (string, error) {
	if len(parts) != 2 {
		return "", fmt.Errorf("invalid repeat rule")
	}

	interval, err := strconv.Atoi(parts[1])
	if err != nil || interval <= 0 || interval > 400 {
		return "", fmt.Errorf("invalid repeat rule")
	}

	for {
		date = date.AddDate(0, 0, interval)
		if afterNow(date, now) {
			break
		}
	}

	return date.Format(DateFormat), nil
}

func nextDateYearly(now, date time.Time) (string, error) {
	for {
		date = date.AddDate(1, 0, 0)
		if afterNow(date, now) {
			break
		}
	}

	return date.Format(DateFormat), nil
}

func nextDateWeekly(now, date time.Time, parts []string) (string, error) {
	if len(parts) != 2 {
		return "", fmt.Errorf("invalid repeat rule")
	}

	var weekdays [8]bool
	for _, part := range strings.Split(parts[1], ",") {
		day, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil || day < 1 || day > 7 {
			return "", fmt.Errorf("invalid repeat rule")
		}
		weekdays[day] = true
	}

	for {
		date = date.AddDate(0, 0, 1)
		weekday := int(date.Weekday())
		if weekday == 0 {
			weekday = 7
		}
		if weekdays[weekday] && afterNow(date, now) {
			break
		}
	}

	return date.Format(DateFormat), nil
}

func nextDateMonthly(now, date time.Time, parts []string) (string, error) {
	if len(parts) < 2 || len(parts) > 3 {
		return "", fmt.Errorf("invalid repeat rule")
	}

	days, err := parseMonthDays(parts[1])
	if err != nil {
		return "", err
	}

	var months [13]bool
	allMonths := len(parts) == 2
	if !allMonths {
		for _, part := range strings.Split(parts[2], ",") {
			month, err := strconv.Atoi(strings.TrimSpace(part))
			if err != nil || month < 1 || month > 12 {
				return "", fmt.Errorf("invalid repeat rule")
			}
			months[month] = true
		}
	}

	for {
		date = date.AddDate(0, 0, 1)
		if matchesMonthRule(date, days, months, allMonths) && afterNow(date, now) {
			break
		}
	}

	return date.Format(DateFormat), nil
}

func parseMonthDays(s string) ([]int, error) {
	parts := strings.Split(s, ",")
	days := make([]int, 0, len(parts))

	for _, part := range parts {
		day, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil {
			return nil, fmt.Errorf("invalid repeat rule")
		}
		switch {
		case day == -1 || day == -2:
			days = append(days, day)
		case day >= 1 && day <= 31:
			days = append(days, day)
		default:
			return nil, fmt.Errorf("invalid repeat rule")
		}
	}

	return days, nil
}

func matchesMonthRule(date time.Time, days []int, months [13]bool, allMonths bool) bool {
	if !allMonths && !months[int(date.Month())] {
		return false
	}

	day := date.Day()
	lastDay := time.Date(date.Year(), date.Month()+1, 0, 0, 0, 0, 0, time.Local).Day()

	for _, d := range days {
		switch d {
		case -1:
			if day == lastDay {
				return true
			}
		case -2:
			if day == lastDay-1 {
				return true
			}
		default:
			if day == d {
				return true
			}
		}
	}

	return false
}
