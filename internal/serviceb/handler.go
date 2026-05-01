package serviceb

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/MaiconPereira/desafio-observability/internal/httpresponse"
	"github.com/MaiconPereira/desafio-observability/internal/usecase"
	"github.com/MaiconPereira/desafio-observability/internal/zipcode"
)

type Handler struct {
	getWeather usecase.GetWeatherByZipcode
}

type zipcodeRequest struct {
	CEP string `json:"cep"`
}

func NewHandler(getWeather usecase.GetWeatherByZipcode) Handler {
	return Handler{getWeather: getWeather}
}

func (h Handler) GetWeatherFromBody(w http.ResponseWriter, r *http.Request) {
	var payload zipcodeRequest
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil || !zipcode.IsValid(payload.CEP) {
		httpresponse.TextError(w, httpresponse.InvalidZipcodeMessage, http.StatusUnprocessableEntity)
		return
	}

	h.writeWeather(w, r, payload.CEP)
}

func (h Handler) GetWeatherFromPath(w http.ResponseWriter, r *http.Request) {
	cep := r.PathValue("cep")
	if !zipcode.IsValid(cep) {
		httpresponse.TextError(w, httpresponse.InvalidZipcodeMessage, http.StatusUnprocessableEntity)
		return
	}

	h.writeWeather(w, r, cep)
}

func (h Handler) writeWeather(w http.ResponseWriter, r *http.Request, cep string) {
	response, err := h.getWeather.Execute(r.Context(), cep)
	if errors.Is(err, usecase.ErrZipcodeNotFound) {
		httpresponse.TextError(w, httpresponse.ZipcodeNotFoundMessage, http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("get weather by zipcode %s: %v", cep, err)
		httpresponse.TextError(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("encode response: %v", err)
	}
}
