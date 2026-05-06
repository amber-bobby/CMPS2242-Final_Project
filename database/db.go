package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"

	"Final_Project/models"
)

var DB *sql.DB

var seedData = []models.Holiday{
	{Day: "Thursday", Date: "January 1", Year: 2026, Month: 1, Occasion: "New Year's Day"},
	{Day: "Thursday", Date: "January 15", Year: 2026, Month: 1, Occasion: "George Price Day"},
	{Day: "Monday", Date: "March 9", Year: 2026, Month: 3, Occasion: "National Heroes and Benefactor Day"},
	{Day: "Friday", Date: "April 3", Year: 2026, Month: 4, Occasion: "Good Friday"},
	{Day: "Saturday", Date: "April 4", Year: 2026, Month: 4, Occasion: "Holy Saturday"},
	{Day: "Monday", Date: "April 6", Year: 2026, Month: 4, Occasion: "Easter Monday"},
	{Day: "Friday", Date: "May 1", Year: 2026, Month: 5, Occasion: "Labour Day"},
	{Day: "Saturday", Date: "August 1", Year: 2026, Month: 8, Occasion: "Emancipation Day"},
	{Day: "Thursday", Date: "September 10", Year: 2026, Month: 9, Occasion: "St. George's Caye Day"},
	{Day: "Monday", Date: "September 21", Year: 2026, Month: 9, Occasion: "Independence Day"},
	{Day: "Monday", Date: "October 12", Year: 2026, Month: 10, Occasion: "Indigenous People's Resistance Day"},
	{Day: "Thursday", Date: "November 19", Year: 2026, Month: 11, Occasion: "Garifuna Settlement Day"},
	{Day: "Friday", Date: "December 25", Year: 2026, Month: 12, Occasion: "Christmas Day"},
	{Day: "Saturday", Date: "December 26", Year: 2026, Month: 12, Occasion: "Boxing Day"},
}

// Connection
func Connect() error {
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5432")
	user := getEnv("DB_USER", "postgres")
	password := getEnv("DB_PASSWORD", "password")
	dbname := getEnv("DB_NAME", "belize_holidays")
	sslmode := getEnv("DB_SSLMODE", "disable")

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, password, dbname, sslmode,
	)

	var err error
	DB, err = sql.Open("postgres", dsn)
	if err != nil {
		return fmt.Errorf("sql.Open: %w", err)
	}
	if err = DB.Ping(); err != nil {
		return fmt.Errorf("db.Ping: %w", err)
	}
	log.Printf("Connected to PostgreSQL at %s:%s/%s", host, port, dbname)
	return nil
}

// Schema & seed
func Migrate() error {
	_, err := DB.Exec(`
		CREATE TABLE IF NOT EXISTS holidays (
			id       SERIAL PRIMARY KEY,
			day      VARCHAR(10)  NOT NULL,
			date     VARCHAR(20)  NOT NULL,
			year     INT          NOT NULL,
			month    INT          NOT NULL CHECK (month BETWEEN 1 AND 12),
			occasion VARCHAR(100) NOT NULL
		);
		CREATE UNIQUE INDEX IF NOT EXISTS idx_holidays_date_year
			ON holidays (date, year);
	`)
	if err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	log.Println("Schema ready")
	return nil
}

// Seed 2026 holidays, skip existing.
func Seed() error {
	stmt, err := DB.Prepare(`
		INSERT INTO holidays (day, date, year, month, occasion)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (date, year) DO NOTHING
	`)
	if err != nil {
		return fmt.Errorf("seed prepare: %w", err)
	}
	defer stmt.Close()

	inserted := 0
	for _, h := range seedData {
		res, err := stmt.Exec(h.Day, h.Date, h.Year, h.Month, h.Occasion)
		if err != nil {
			return fmt.Errorf("seed exec (%s): %w", h.Occasion, err)
		}
		n, _ := res.RowsAffected()
		inserted += int(n)
	}
	log.Printf("Seeded database: %d rows inserted (duplicates skipped)", inserted)
	return nil
}

// Query helpers

// every holiday for a given year, ordered chronologically.
func GetAllByYear(year int) ([]models.Holiday, error) {
	rows, err := DB.Query(
		`SELECT id, day, date, year, month, occasion
		   FROM holidays WHERE year = $1
		  ORDER BY month, id`, year)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanRows(rows)
}

// holidays matching the given year and month.
func GetByMonth(year, month int) ([]models.Holiday, error) {
	rows, err := DB.Query(
		`SELECT id, day, date, year, month, occasion
		   FROM holidays WHERE year = $1 AND month = $2
		  ORDER BY id`, year, month)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanRows(rows)
}

// the holiday (if any) matching an exact "Month Day" string and year.
func GetByDate(date string, year int) (*models.Holiday, error) {
	row := DB.QueryRow(
		`SELECT id, day, date, year, month, occasion
		   FROM holidays WHERE date = $1 AND year = $2`, date, year)
	h := &models.Holiday{}
	err := row.Scan(&h.ID, &h.Day, &h.Date, &h.Year, &h.Month, &h.Occasion)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return h, nil
}

// the first holiday whose (month, id) is strictly after
// the supplied month (and within that month, after the supplied day-of-month).
// It uses the row id as a stable ordering proxy for day within a month.
func GetNextAfter(year, month, dayOfMonth int) (*models.Holiday, error) {
	// Find rows in the same month with id corresponding to a later date, or any
	// row in a later month. We use the natural ordering: month ASC, id ASC.
	row := DB.QueryRow(`
		SELECT id, day, date, year, month, occasion
		  FROM holidays
		 WHERE year = $1
		   AND (
		         month > $2
		         OR (month = $2 AND id > (
		               SELECT id FROM holidays
		                WHERE year = $1 AND month = $2 AND id <= (
		                      SELECT COALESCE(MAX(id),0) FROM holidays
		                       WHERE year=$1 AND month=$2
		                         AND CAST(split_part(date,' ',2) AS INT) <= $3
		                )
		               ORDER BY id DESC LIMIT 1
		             )
		         )
		       )
		 ORDER BY month ASC, id ASC
		 LIMIT 1`, year, month, dayOfMonth)

	h := &models.Holiday{}
	err := row.Scan(&h.ID, &h.Day, &h.Date, &h.Year, &h.Month, &h.Occasion)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return h, nil
}

// an ordered slice of every occasion name for a year.
func GetOccasions(year int) ([]string, error) {
	return getStringColumn(
		`SELECT occasion FROM holidays WHERE year=$1 ORDER BY month, id`, year)
}

// an ordered slice of every "Month Day YEAR" string for a year.
func GetDates(year int) ([]string, error) {
	rows, err := DB.Query(
		`SELECT date, year FROM holidays WHERE year=$1 ORDER BY month, id`, year)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []string
	for rows.Next() {
		var d string
		var y int
		if err := rows.Scan(&d, &y); err != nil {
			return nil, err
		}
		out = append(out, fmt.Sprintf("%s %d", d, y))
	}
	return out, rows.Err()
}

// an ordered slice of every weekday name for a year.
func GetDays(year int) ([]string, error) {
	return getStringColumn(
		`SELECT day FROM holidays WHERE year=$1 ORDER BY month, id`, year)
}

// Internal helpers

func scanRows(rows *sql.Rows) ([]models.Holiday, error) {
	var out []models.Holiday
	for rows.Next() {
		var h models.Holiday
		if err := rows.Scan(&h.ID, &h.Day, &h.Date, &h.Year, &h.Month, &h.Occasion); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

func getStringColumn(query string, args ...interface{}) ([]string, error) {
	rows, err := DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
