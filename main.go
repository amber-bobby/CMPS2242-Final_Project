package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"

	"Final_Project/database"
	"Final_Project/routes"
)

func main() {
	// ── Load .env (silently skip if file doesn't exist) ─────
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found — using environment variables / defaults")
	}

	// ── Connect to PostgreSQL ───────────────────────────────
	if err := database.Connect(); err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}

	// ── Run migrations (idempotent) ─────────────────────────
	if err := database.Migrate(); err != nil {
		log.Fatalf("Migration failed: %v", err)
	}

	// ── Seed if SEED_DB=true ────────────────────────────────
	if os.Getenv("SEED_DB") == "true" {
		if err := database.Seed(); err != nil {
			log.Fatalf("Seed failed: %v", err)
		}
	}

	// ── Register routes ─────────────────────────────────────
	mux := http.NewServeMux()
	routes.Register(mux)

	// ── Start server ────────────────────────────────────────
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	fmt.Printf("\n Belize Holidays API\n")
	fmt.Printf("   Listening on http://localhost:%s\n\n", port)
	fmt.Println("   Endpoints:")
	fmt.Println("     GET /api/holidays/today-check")
	fmt.Println("     GET /api/holidays/next")
	fmt.Println("     GET /api/holidays/this-month")
	fmt.Println("     GET /api/holidays/next-month")
	fmt.Println("     GET /api/holidays/year/{year}")
	fmt.Println("     GET /api/holidays/occasions")
	fmt.Println("     GET /api/holidays/dates")
	fmt.Println("     GET /api/holidays/days")
	fmt.Println()

	log.Fatal(http.ListenAndServe(":"+port, mux))
}
