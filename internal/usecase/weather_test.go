package usecase

import (
	"context"
	"errors"
	"testing"
)

func TestGetWeatherByZipcodeExecute(t *testing.T) {
	location := fakeLocationProvider{city: "Sao Paulo"}
	temperature := fakeTemperatureProvider{tempC: 28.5}
	useCase := NewGetWeatherByZipcode(location, temperature)

	got, err := useCase.Execute(context.Background(), "29902555")
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if got.City != "Sao Paulo" {
		t.Fatalf("City = %q, want %q", got.City, "Sao Paulo")
	}
	if got.TempC != 28.5 {
		t.Fatalf("TempC = %v, want %v", got.TempC, 28.5)
	}
	if got.TempF != 83.30000000000001 {
		t.Fatalf("TempF = %v, want %v", got.TempF, 83.30000000000001)
	}
	if got.TempK != 301.5 {
		t.Fatalf("TempK = %v, want %v", got.TempK, 301.5)
	}
}

func TestGetWeatherByZipcodeExecuteWhenZipcodeNotFound(t *testing.T) {
	useCase := NewGetWeatherByZipcode(fakeLocationProvider{err: ErrZipcodeNotFound}, fakeTemperatureProvider{})

	_, err := useCase.Execute(context.Background(), "99999999")
	if !errors.Is(err, ErrZipcodeNotFound) {
		t.Fatalf("Execute error = %v, want ErrZipcodeNotFound", err)
	}
}

func TestTemperatureConversions(t *testing.T) {
	if got := CelsiusToFahrenheit(10); got != 50 {
		t.Fatalf("CelsiusToFahrenheit(10) = %v, want 50", got)
	}
	if got := CelsiusToKelvin(10); got != 283 {
		t.Fatalf("CelsiusToKelvin(10) = %v, want 283", got)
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
