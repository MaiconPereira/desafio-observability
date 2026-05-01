package servicea

import (
	"encoding/json"
	"io"
	"log"
	"net/http"

	"github.com/MaiconPereira/desafio-observability/internal/httpresponse"
	"github.com/MaiconPereira/desafio-observability/internal/zipcode"
)

type Handler struct {
	client      *http.Client
	serviceBURL string
}

type zipcodeRequest struct {
	CEP string `json:"cep"`
}

func NewHandler(client *http.Client, serviceBURL string) Handler {
	return Handler{
		client:      client,
		serviceBURL: serviceBURL,
	}
}

func (h Handler) GetWeather(w http.ResponseWriter, r *http.Request) {
	var payload zipcodeRequest
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil || !zipcode.IsValid(payload.CEP) {
		httpresponse.TextError(w, httpresponse.InvalidZipcodeMessage, http.StatusUnprocessableEntity)
		return
	}

	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, h.serviceBURL+"/"+payload.CEP, nil)
	if err != nil {
		httpresponse.TextError(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	resp, err := h.client.Do(req)
	if err != nil {
		httpresponse.TextError(w, "service b unavailable", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
	if w.Header().Get("Content-Type") == "" {
		w.Header().Set("Content-Type", "application/json")
	}
	w.WriteHeader(resp.StatusCode)
	if _, err := io.Copy(w, resp.Body); err != nil {
		log.Printf("copy response body: %v", err)
	}
}
