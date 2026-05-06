package errors

import (
	"encoding/json"
	"net/http"
)

// standard error envelope returned by every failing endpoint.
type APIError struct {
	Code    int    `json:"code"`
	Status  string `json:"status"`
	Message string `json:"message"`
}

// serialises an APIError as JSON and sets the HTTP status code.
func Write(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(APIError{
		Code:    code,
		Status:  http.StatusText(code),
		Message: message,
	})
}

// 404 response.
func NotFound(w http.ResponseWriter, msg string) { Write(w, http.StatusNotFound, msg) }

// 400 response.
func BadRequest(w http.ResponseWriter, msg string) { Write(w, http.StatusBadRequest, msg) }

// 500 response.
func Internal(w http.ResponseWriter, msg string) { Write(w, http.StatusInternalServerError, msg) }

// 405 response.
func MethodNotAllowed(w http.ResponseWriter) {
	Write(w, http.StatusMethodNotAllowed, "Only GET requests are supported on this endpoint.")
}
