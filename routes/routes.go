package routes

import (
	"net/http"

	"Final_Project/handlers"
)

// attaches all API routes to the given ServeMux.
func Register(mux *http.ServeMux) {
	// web interface
	mux.Handle("/", http.FileServer(http.Dir(".")))

	mux.HandleFunc("/api/holidays/today-check", handlers.TodayCheck)
	mux.HandleFunc("/api/holidays/next", handlers.Next)
	mux.HandleFunc("/api/holidays/this-month", handlers.ThisMonth)
	mux.HandleFunc("/api/holidays/next-month", handlers.NextMonth)
	mux.HandleFunc("/api/holidays/occasions", handlers.Occasions)
	mux.HandleFunc("/api/holidays/dates", handlers.Dates)
	mux.HandleFunc("/api/holidays/days", handlers.Days)

	mux.HandleFunc("/api/holidays/year/", handlers.ByYear)
}
