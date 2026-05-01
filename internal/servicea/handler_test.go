package servicea

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGetWeatherInvalidZipcode(t *testing.T) {
	handler := NewHandler(http.DefaultClient, "http://service-b")
	req := httptest.NewRequest(http.MethodPost, "/temperatures", strings.NewReader(`{"cep":"123"}`))
	rec := httptest.NewRecorder()

	handler.GetWeather(rec, req)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnprocessableEntity)
	}
	if strings.TrimSpace(rec.Body.String()) != "invalid zipcode" {
		t.Fatalf("body = %q, want invalid zipcode", rec.Body.String())
	}
}

func TestGetWeatherForwardsToServiceB(t *testing.T) {
	serviceB := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/temperatures/29902555" {
			t.Fatalf("path = %q, want /temperatures/29902555", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"city":"Linhares","temp_C":28.5,"temp_F":83.3,"temp_K":301.5}`))
	}))
	defer serviceB.Close()

	handler := NewHandler(serviceB.Client(), serviceB.URL+"/temperatures")
	req := httptest.NewRequest(http.MethodPost, "/temperatures", strings.NewReader(`{"cep":"29902555"}`))
	rec := httptest.NewRecorder()

	handler.GetWeather(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if !strings.Contains(rec.Body.String(), `"city":"Linhares"`) {
		t.Fatalf("body = %q, want city response", rec.Body.String())
	}
}
