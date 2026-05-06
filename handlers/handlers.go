package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"Final_Project/database"
	apierr "Final_Project/errors"
	"Final_Project/helpers"
	"Final_Project/models"
)

// GET /api/holidays/today-check

// whether today (server clock) is a public holiday.
func TodayCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		apierr.MethodNotAllowed(w)
		return
	}

	year, _, _ := helpers.TodayParts()
	dateStr := helpers.TodayDateString()

	h, err := database.GetByDate(dateStr, year)
	if err != nil {
		apierr.Internal(w, "Failed to query database: "+err.Error())
		return
	}

	resp := models.TodayResponse{
		IsHoliday: h != nil,
		Holiday:   h,
		Message:   "",
	}
	if h != nil {
		resp.Message = helpers.HolidayMessage(true, h.Occasion)
	} else {
		resp.Message = helpers.HolidayMessage(false, "")
	}

	helpers.WriteJSON(w, http.StatusOK, resp)
}

// GET /api/holidays/next

// next upcoming holiday after today.
func Next(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		apierr.MethodNotAllowed(w)
		return
	}

	year, month, day := helpers.TodayParts()

	h, err := database.GetNextAfter(year, month, day)
	if err != nil {
		apierr.Internal(w, "Failed to query database: "+err.Error())
		return
	}

	if h == nil {
		helpers.WriteJSON(w, http.StatusOK, models.NextResponse{
			Message: "No more public holidays remain in the database for this year.",
		})
		return
	}

	daysAway := helpers.DaysUntil(h.Date, h.Year)
	helpers.WriteJSON(w, http.StatusOK, models.NextResponse{
		NextHoliday: h,
		DaysAway:    daysAway,
	})
}

// GET /api/holidays/this-month

// all holidays in the current calendar month.
func ThisMonth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		apierr.MethodNotAllowed(w)
		return
	}

	year, month, _ := helpers.TodayParts()
	holidays, err := database.GetByMonth(year, month)
	if err != nil {
		apierr.Internal(w, "Failed to query database: "+err.Error())
		return
	}
	if holidays == nil {
		holidays = []models.Holiday{}
	}

	helpers.WriteJSON(w, http.StatusOK, models.MonthResponse{
		Month:    time.Month(month).String(),
		Year:     year,
		Count:    len(holidays),
		Holidays: holidays,
	})
}

// GET /api/holidays/next-month

// all holidays in the month immediately following the current one.
func NextMonth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		apierr.MethodNotAllowed(w)
		return
	}

	next := time.Now().AddDate(0, 1, 0)
	year := next.Year()
	month := int(next.Month())

	holidays, err := database.GetByMonth(year, month)
	if err != nil {
		apierr.Internal(w, "Failed to query database: "+err.Error())
		return
	}
	if holidays == nil {
		holidays = []models.Holiday{}
	}

	helpers.WriteJSON(w, http.StatusOK, models.MonthResponse{
		Month:    next.Month().String(),
		Year:     year,
		Count:    len(holidays),
		Holidays: holidays,
	})
}

// GET /api/holidays/year/{year}

// all holidays for a specific year.
// Only 2026 is in the database.
func ByYear(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		apierr.MethodNotAllowed(w)
		return
	}

	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	yearStr := parts[len(parts)-1]

	year, err := strconv.Atoi(yearStr)
	if err != nil {
		apierr.BadRequest(w, "Year must be a 4-digit integer, e.g. /api/holidays/year/2026")
		return
	}
	if year != 2026 {
		apierr.NotFound(w,
			strconv.Itoa(year)+" is not available. Only year 2026 is currently in the database.")
		return
	}

	holidays, err := database.GetAllByYear(year)
	if err != nil {
		apierr.Internal(w, "Failed to query database: "+err.Error())
		return
	}
	if holidays == nil {
		holidays = []models.Holiday{}
	}

	helpers.WriteJSON(w, http.StatusOK, models.YearResponse{
		Year:     year,
		Count:    len(holidays),
		Holidays: holidays,
	})
}

// GET /api/holidays/occasions

// list of all holiday occasion names for 2026.
func Occasions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		apierr.MethodNotAllowed(w)
		return
	}

	items, err := database.GetOccasions(2026)
	if err != nil {
		apierr.Internal(w, "Failed to query database: "+err.Error())
		return
	}
	helpers.WriteJSON(w, http.StatusOK, models.ListResponse{
		Year:  2026,
		Count: len(items),
		Items: items,
	})
}

// GET /api/holidays/dates

// list of all holiday dates ("Month Day Year") for 2026.
func Dates(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		apierr.MethodNotAllowed(w)
		return
	}

	items, err := database.GetDates(2026)
	if err != nil {
		apierr.Internal(w, "Failed to query database: "+err.Error())
		return
	}
	helpers.WriteJSON(w, http.StatusOK, models.ListResponse{
		Year:  2026,
		Count: len(items),
		Items: items,
	})
}

// GET /api/holidays/days

// list of the weekday names for every 2026 holiday.
func Days(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		apierr.MethodNotAllowed(w)
		return
	}

	items, err := database.GetDays(2026)
	if err != nil {
		apierr.Internal(w, "Failed to query database: "+err.Error())
		return
	}
	helpers.WriteJSON(w, http.StatusOK, models.ListResponse{
		Year:  2026,
		Count: len(items),
		Items: items,
	})
}
