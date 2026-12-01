package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
)

type apiError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type sumResponse struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Result int `json:"result"`
}

// Sum returns the sum of two integers.
func Sum(x, y int) int {
	return x + y
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("failed to write response: %v", err)
	}
}

// HealthHandler is used by Docker/Kubernetes/Jenkins to check the app is alive.
func HealthHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// SumHandler handles GET /calculate?x=1&y=2
func SumHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, apiError{405, "method not allowed"})
		return
	}

	x, err := strconv.Atoi(r.URL.Query().Get("x"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{400, "invalid x"})
		return
	}
	y, err := strconv.Atoi(r.URL.Query().Get("y"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{400, "invalid y"})
		return
	}

	writeJSON(w, http.StatusOK, sumResponse{X: x, Y: y, Result: Sum(x, y)})
}

func newMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", HealthHandler)
	mux.HandleFunc("/calculate", SumHandler)
	return mux
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	log.Printf("server listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, newMux()))
}
