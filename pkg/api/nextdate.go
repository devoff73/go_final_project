package api

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	// maxDayInterval — максимальный интервал в днях для правила d.
	maxDayInterval = 400
	// maxSearchDays — предел перебора дат для правил w и m.
	// Нужен, чтобы не зациклиться на правилах вроде «m 31 2»:
	// десяти лет хватает, чтобы встретить любую существующую дату.
	maxSearchDays = 366 * 10
)

var errEmptyRepeat = errors.New("не указано правило повторения")

// NextDate возвращает следующую дату задачи по правилу repeat в формате 20060102.
// Отсчёт ведётся от dstart, возвращаемая дата всегда больше now и больше dstart.
func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", errEmptyRepeat
	}

	date, err := time.Parse(dateFormat, dstart)
	if err != nil {
		return "", fmt.Errorf("некорректная дата %q: %w", dstart, err)
	}
	now = truncateToDay(now)

	parts := strings.Fields(repeat)
	var next time.Time

	switch parts[0] {
	case "d":
		next, err = nextByDays(now, date, parts)
	case "y":
		next, err = nextByYear(now, date, parts)
	case "w":
		next, err = nextByWeekdays(now, date, parts)
	case "m":
		next, err = nextByMonthDays(now, date, parts)
	default:
		err = fmt.Errorf("неподдерживаемый формат правила %q", repeat)
	}
	if err != nil {
		return "", err
	}

	return next.Format(dateFormat), nil
}

// truncateToDay отбрасывает время суток и приводит дату к UTC,
// чтобы её можно было сравнивать с датами, полученными через time.Parse.
func truncateToDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// afterNow возвращает true, если дата date больше даты now (без учёта времени).
func afterNow(date, now time.Time) bool {
	return truncateToDay(date).After(truncateToDay(now))
}

// laterDate возвращает бо́льшую из двух дат.
func laterDate(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

// nextByDays обрабатывает правило «d <число>».
func nextByDays(now, date time.Time, parts []string) (time.Time, error) {
	if len(parts) != 2 {
		return time.Time{}, errors.New("правило d: нужно указать интервал в днях")
	}
	interval, err := strconv.Atoi(parts[1])
	if err != nil || interval < 1 || interval > maxDayInterval {
		return time.Time{}, fmt.Errorf("правило d: интервал должен быть от 1 до %d", maxDayInterval)
	}

	for {
		date = date.AddDate(0, 0, interval)
		if afterNow(date, now) {
			return date, nil
		}
	}
}

// nextByYear обрабатывает правило «y».
func nextByYear(now, date time.Time, parts []string) (time.Time, error) {
	if len(parts) != 1 {
		return time.Time{}, errors.New("правило y не принимает параметров")
	}

	for {
		date = date.AddDate(1, 0, 0)
		if afterNow(date, now) {
			return date, nil
		}
	}
}

// nextByWeekdays обрабатывает правило «w <дни недели через запятую>».
func nextByWeekdays(now, date time.Time, parts []string) (time.Time, error) {
	if len(parts) != 2 {
		return time.Time{}, errors.New("правило w: нужно указать дни недели")
	}

	// weekdays[i] == true, если подходит день недели i (time.Sunday == 0).
	var weekdays [7]bool
	for _, s := range strings.Split(parts[1], ",") {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > 7 {
			return time.Time{}, fmt.Errorf("правило w: недопустимый день недели %q", s)
		}
		weekdays[n%7] = true // 7 (воскресенье) -> time.Sunday (0)
	}

	return searchDate(laterDate(now, date), func(d time.Time) bool {
		return weekdays[d.Weekday()]
	})
}

// nextByMonthDays обрабатывает правило «m <дни месяца> [месяцы]».
func nextByMonthDays(now, date time.Time, parts []string) (time.Time, error) {
	if len(parts) != 2 && len(parts) != 3 {
		return time.Time{}, errors.New("правило m: нужно указать дни месяца и, при необходимости, месяцы")
	}

	var (
		days      [32]bool // days[i] == true, если подходит i-е число месяца
		lastDay   bool     // подходит последний день месяца (-1)
		penultDay bool     // подходит предпоследний день месяца (-2)
		months    [13]bool // months[i] == true, если подходит i-й месяц
	)

	for _, s := range strings.Split(parts[1], ",") {
		n, err := strconv.Atoi(s)
		switch {
		case err != nil:
			return time.Time{}, fmt.Errorf("правило m: недопустимый день месяца %q", s)
		case n >= 1 && n <= 31:
			days[n] = true
		case n == -1:
			lastDay = true
		case n == -2:
			penultDay = true
		default:
			return time.Time{}, fmt.Errorf("правило m: недопустимый день месяца %q", s)
		}
	}

	if len(parts) == 3 {
		for _, s := range strings.Split(parts[2], ",") {
			n, err := strconv.Atoi(s)
			if err != nil || n < 1 || n > 12 {
				return time.Time{}, fmt.Errorf("правило m: недопустимый месяц %q", s)
			}
			months[n] = true
		}
	} else {
		for i := 1; i <= 12; i++ {
			months[i] = true
		}
	}

	return searchDate(laterDate(now, date), func(d time.Time) bool {
		if !months[d.Month()] {
			return false
		}
		if days[d.Day()] {
			return true
		}
		// Последний день месяца: следующий день — первое число.
		if lastDay && d.AddDate(0, 0, 1).Day() == 1 {
			return true
		}
		// Предпоследний день месяца: через два дня — первое число.
		return penultDay && d.AddDate(0, 0, 2).Day() == 1
	})
}

// searchDate перебирает даты по одному дню, начиная со дня после from,
// и возвращает первую, для которой match возвращает true.
func searchDate(from time.Time, match func(time.Time) bool) (time.Time, error) {
	date := from
	for i := 0; i < maxSearchDays; i++ {
		date = date.AddDate(0, 0, 1)
		if match(date) {
			return date, nil
		}
	}
	return time.Time{}, errors.New("не удалось найти дату, подходящую под правило")
}

// nextDateHandler обрабатывает GET /api/nextdate?now=<20060102>&date=<20060102>&repeat=<правило>.
// Возвращает следующую дату задачи или текст ошибки.
func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	if nowParam := r.FormValue("now"); nowParam != "" {
		var err error
		now, err = time.Parse(dateFormat, nowParam)
		if err != nil {
			http.Error(w, fmt.Sprintf("некорректная дата now %q", nowParam), http.StatusBadRequest)
			return
		}
	}

	next, err := NextDate(now, r.FormValue("date"), r.FormValue("repeat"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(next))
}
