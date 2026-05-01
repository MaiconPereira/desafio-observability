package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

const temperatureLookupSpanName = "Busca de Temperatura - WeatherAPI"

type WeatherAPI struct {
	apiURL string
	apiKey string
	client *http.Client
	tracer trace.Tracer
}

type weatherAPIResponse struct {
	Current struct {
		TempC float64 `json:"temp_c"`
	} `json:"current"`
}

func NewWeatherAPI(apiURL, apiKey string, client *http.Client, tracer trace.Tracer) WeatherAPI {
	return WeatherAPI{
		apiURL: apiURL,
		apiKey: apiKey,
		client: client,
		tracer: tracer,
	}
}

func (w WeatherAPI) FetchTemperature(ctx context.Context, city string) (float64, error) {
	ctx, span := w.tracer.Start(ctx, temperatureLookupSpanName)
	defer span.End()
	span.SetAttributes(
		attribute.String("external.api", "weatherapi"),
		attribute.String("city", city),
	)

	if w.apiKey == "" {
		err := errors.New("WEATHER_API_KEY is required")
		recordSpanError(span, err)
		return 0, err
	}

	endpoint := fmt.Sprintf("%s?key=%s&q=%s&aqi=no", w.apiURL, url.QueryEscape(w.apiKey), url.QueryEscape(city))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		recordSpanError(span, err)
		return 0, err
	}

	resp, err := w.client.Do(req)
	if err != nil {
		recordSpanError(span, err)
		return 0, err
	}
	defer resp.Body.Close()
	span.SetAttributes(attribute.Int("http.status_code", resp.StatusCode))

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		err := fmt.Errorf("weatherapi returned status %d", resp.StatusCode)
		recordSpanError(span, err)
		return 0, err
	}

	var payload weatherAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		recordSpanError(span, err)
		return 0, err
	}

	span.SetAttributes(attribute.Float64("temperature.celsius", payload.Current.TempC))
	return payload.Current.TempC, nil
}
