package config

import "os"

type Config struct {
	HTTPAddr              string
	ServiceBURL           string
	ServiceName           string
	OTELCollectorEndpoint string
	ViaCEPBaseURL         string
	WeatherAPIURL         string
	WeatherAPIKey         string
}

func LoadServiceA() Config {
	return Config{
		HTTPAddr:              env("HTTP_ADDR", ":8080"),
		ServiceBURL:           env("SERVICE_B_URL", "http://localhost:8081/temperatures"),
		ServiceName:           env("OTEL_SERVICE_NAME", "service-a"),
		OTELCollectorEndpoint: env("OTEL_EXPORTER_OTLP_ENDPOINT", "localhost:4317"),
	}
}

func LoadServiceB() Config {
	return Config{
		HTTPAddr:              env("HTTP_ADDR", ":8081"),
		ServiceName:           env("OTEL_SERVICE_NAME", "service-b"),
		OTELCollectorEndpoint: env("OTEL_EXPORTER_OTLP_ENDPOINT", "localhost:4317"),
		ViaCEPBaseURL:         env("VIACEP_BASE_URL", "https://viacep.com.br/ws"),
		WeatherAPIURL:         env("WEATHER_API_URL", "https://api.weatherapi.com/v1/current.json"),
		WeatherAPIKey:         os.Getenv("WEATHER_API_KEY"),
	}
}

func env(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
