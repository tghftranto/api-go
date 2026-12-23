package helper

import (
	"encoding/json"
	"net/http"
)

type ResponseData struct {
	StatusCode string
	Message    string
	Data       interface{}
}

type Response struct {
	StatusCode string
	Message    string
	Data       interface{}
}

func ResponseWithData(w http.ResponseWriter, statusCode int, message string, data interface{}) {
	response := ResponseData{
		StatusCode: http.StatusText(statusCode),
		Message:    message,
		Data:       data,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	json.NewEncoder(w).Encode(response)
}

func ResponseWithoutData(w http.ResponseWriter, statusCode int, message string, data interface{}) {
	response := Response{
		StatusCode: http.StatusText(statusCode),
		Message:    message,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	json.NewEncoder(w).Encode(response)
}
