package models

// a single Belize public/bank holiday row.
type Holiday struct {
	ID       int    `json:"id"`
	Day      string `json:"day"`      // e.g. "Thursday"
	Date     string `json:"date"`     // e.g. "January 1"
	Year     int    `json:"year"`     // e.g. 2026
	Month    int    `json:"month"`    // 1-12
	Occasion string `json:"occasion"` // e.g. "New Year's Day"
}

// the payload for the today-check endpoint.
type TodayResponse struct {
	IsHoliday bool     `json:"is_holiday"`
	Holiday   *Holiday `json:"holiday"` // nil when not a holiday
	Message   string   `json:"message"`
}

// the payload for the next-holiday endpoint.
type NextResponse struct {
	NextHoliday *Holiday `json:"next_holiday"` // nil when none remain this year
	DaysAway    int      `json:"days_away"`
	Message     string   `json:"message,omitempty"`
}

// the payload for this-month / next-month endpoints.
type MonthResponse struct {
	Month    string    `json:"month"`
	Year     int       `json:"year"`
	Count    int       `json:"count"`
	Holidays []Holiday `json:"holidays"`
}

// a generic string-list payload (occasions / dates / days).
type ListResponse struct {
	Year  int      `json:"year"`
	Count int      `json:"count"`
	Items []string `json:"items"`
}

// the payload for the year endpoint.
type YearResponse struct {
	Year     int       `json:"year"`
	Count    int       `json:"count"`
	Holidays []Holiday `json:"holidays"`
}
