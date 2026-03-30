package handler

import (
	"encoding/json"
	"net/http"

	"lab1_go/internal/calculator"
)

type errorResponse struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// Task1Handler handles POST /api/task1.
func Task1Handler(w http.ResponseWriter, r *http.Request) {
	var in calculator.Task1Input
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid JSON: " + err.Error()})
		return
	}
	if err := in.Validate(); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}
	result := calculator.CalcTask1(in)
	writeJSON(w, http.StatusOK, result)
}

// Task2Handler handles POST /api/task2.
func Task2Handler(w http.ResponseWriter, r *http.Request) {
	var in calculator.Task2Input
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid JSON: " + err.Error()})
		return
	}
	if err := in.Validate(); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}
	result := calculator.CalcTask2(in)
	writeJSON(w, http.StatusOK, result)
}
