package helpers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// encodes v as JSON with CORS headers and the given HTTP status.
func WriteJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// today's date as "Month Day" (e.g. "May 5") in UTC.
func TodayDateString() string {
	now := time.Now()
	return fmt.Sprintf("%s %d", now.Month().String(), now.Day())
}

// current year, month (1-12), and day-of-month in UTC.
func TodayParts() (year, month, day int) {
	now := time.Now()
	return now.Year(), int(now.Month()), now.Day()
}

// calculates the number of calendar days from today (UTC) to a
// target date expressed as "Month Day" in the given year.
// Returns -1 if the target date cannot be parsed.
func DaysUntil(dateStr string, year int) int {
	raw := fmt.Sprintf("%s %d", dateStr, year)
	target, err := time.Parse("January 2 2006", raw)
	if err != nil {
		return -1
	}
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	diff := target.Sub(today)
	return int(diff.Hours() / 24)
}

// the appropriate end-user message depending on whether
// today is a holiday.
func HolidayMessage(isHoliday bool, occasion string) string {
	if isHoliday {
		return fmt.Sprintf("Congratulations — you deserve a break! Enjoy %s!", occasion)
	}
	return "I know you need a break, but hold on a bit longer. The next holiday is coming!"
}
