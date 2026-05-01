package serviceb

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/MaiconPereira/desafio-observability/internal/usecase"
)

func TestGetWeatherFromBodyInvalidZipcode(t *testing.T) {
	handler := NewHandler(usecase.NewGetWeatherByZipcode(fakeLocationProvider{}, fakeTemperatureProvider{}))
	req := httptest.NewRequest(http.MethodPost, "/temperatures", strings.NewReader(`{"cep":"abc"}`))
	rec := httptest.NewRecorder()

	handler.GetWeatherFromBody(rec, req)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnprocessableEntity)
	}
	if strings.TrimSpace(rec.Body.String()) != "invalid zipcode" {
		t.Fatalf("body = %q, want invalid zipcode", rec.Body.String())
	}
}

func TestGetWeatherFromPathNotFound(t *testing.T) {
	handler := NewHandler(usecase.NewGetWeatherByZipcode(fakeLocationProvider{err: usecase.ErrZipcodeNotFound}, fakeTemperatureProvider{}))
	req := httptest.NewRequest(http.MethodGet, "/temperatures/99999999", nil)
	req.SetPathValue("cep", "99999999")
	rec := httptest.NewRecorder()

	handler.GetWeatherFromPath(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
	if strings.TrimSpace(rec.Body.String()) != "can not find zipcode" {
		t.Fatalf("body = %q, want can not find zipcode", rec.Body.String())
	}
}

func TestGetWeatherFromPathSuccess(t *testing.T) {
	handler := NewHandler(usecase.NewGetWeatherByZipcode(fakeLocationProvider{city: "Linhares"}, fakeTemperatureProvider{tempC: 28.5}))
	req := httptest.NewRequest(http.MethodGet, "/temperatures/29902555", nil)
	req.SetPathValue("cep", "29902555")
	rec := httptest.NewRecorder()

	handler.GetWeatherFromPath(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if !strings.Contains(rec.Body.String(), `"city":"Linhares"`) {
		t.Fatalf("body = %q, want city response", rec.Body.String())
	}
}

type fakeLocationProvider struct {
	city string
	err  error
}

func (f fakeLocationProvider) FetchCity(context.Context, string) (string, error) {
	return f.city, f.err
}

type fakeTemperatureProvider struct {
	tempC float64
	err   error
}

func (f fakeTemperatureProvider) FetchTemperature(context.Context, string) (float64, error) {
	return f.tempC, f.err
}
