package utils

import (
	"net/http"
	"encoding/json"
)

func SetJsonHeader(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
}

func ThrowJsonError(w http.ResponseWriter, err string, code int) {
	SetJsonHeader(w)
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{ "error": err })
}

func ThrowBadRequest(w http.ResponseWriter, message string) {
	ThrowJsonError(w, message, http.StatusBadRequest)
}

func CheckEndpoint(w http.ResponseWriter, r *http.Request, allowedMethod string) bool {
	var check = r.Method == allowedMethod
	if (!check) {
		ThrowJsonError(w, "Method not allowed", http.StatusMethodNotAllowed)
	}

	return check

}

func ConvertBody[T any](r *http.Request) T {
	var body T

	json.NewDecoder(r.Body).Decode(&body)

	return body
}

type ElementWithId interface {
	GetId() int
}

func FindByIdAndUpdate[T ElementWithId](list []T, target int, newValue T) bool {

	for i, value := range list {
		if value.GetId() == target {
			list[i] = newValue
			return true
		} 
	}

	return false
}