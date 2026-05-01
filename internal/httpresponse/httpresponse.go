package httpresponse

import (
	"log"
	"net/http"
)

const (
	InvalidZipcodeMessage  = "invalid zipcode"
	ZipcodeNotFoundMessage = "can not find zipcode"
)

func TextError(w http.ResponseWriter, message string, statusCode int) {
	http.Error(w, message, statusCode)
}

func HealthCheck(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write([]byte(".")); err != nil {
		log.Printf("write health check: %v", err)
	}
}
