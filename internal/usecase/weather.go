package usecase

import (
	"context"
	"errors"
)

var ErrZipcodeNotFound = errors.New("zipcode not found")

type LocationProvider interface {
	FetchCity(ctx context.Context, cep string) (string, error)
}

type TemperatureProvider interface {
	FetchTemperature(ctx context.Context, city string) (float64, error)
}

type WeatherResponse struct {
	City  string  `json:"city"`
	TempC float64 `json:"temp_C"`
	TempF float64 `json:"temp_F"`
	TempK float64 `json:"temp_K"`
}

type GetWeatherByZipcode struct {
	locationProvider    LocationProvider
	temperatureProvider TemperatureProvider
}

func NewGetWeatherByZipcode(locationProvider LocationProvider, temperatureProvider TemperatureProvider) GetWeatherByZipcode {
	return GetWeatherByZipcode{
		locationProvider:    locationProvider,
		temperatureProvider: temperatureProvider,
	}
}

func (u GetWeatherByZipcode) Execute(ctx context.Context, cep string) (WeatherResponse, error) {
	city, err := u.locationProvider.FetchCity(ctx, cep)
	if err != nil {
		return WeatherResponse{}, err
	}

	tempC, err := u.temperatureProvider.FetchTemperature(ctx, city)
	if err != nil {
		return WeatherResponse{}, err
	}

	return WeatherResponse{
		City:  city,
		TempC: tempC,
		TempF: CelsiusToFahrenheit(tempC),
		TempK: CelsiusToKelvin(tempC),
	}, nil
}

func CelsiusToFahrenheit(celsius float64) float64 {
	return celsius*1.8 + 32
}

func CelsiusToKelvin(celsius float64) float64 {
	return celsius + 273
}
