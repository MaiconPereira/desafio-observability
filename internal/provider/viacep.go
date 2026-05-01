package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/MaiconPereira/desafio-observability/internal/usecase"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

const locationLookupSpanName = "Busca de CEP - ViaCEP"

type ViaCEP struct {
	baseURL string
	client  *http.Client
	tracer  trace.Tracer
}

type viaCEPResponse struct {
	Localidade string `json:"localidade"`
	Erro       any    `json:"erro"`
}

func NewViaCEP(baseURL string, client *http.Client, tracer trace.Tracer) ViaCEP {
	return ViaCEP{
		baseURL: strings.TrimRight(baseURL, "/"),
		client:  client,
		tracer:  tracer,
	}
}

func (v ViaCEP) FetchCity(ctx context.Context, cep string) (string, error) {
	ctx, span := v.tracer.Start(ctx, locationLookupSpanName)
	defer span.End()
	span.SetAttributes(
		attribute.String("external.api", "viacep"),
		attribute.String("zipcode", cep),
	)

	endpoint := fmt.Sprintf("%s/%s/json/", v.baseURL, url.PathEscape(cep))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		recordSpanError(span, err)
		return "", err
	}

	resp, err := v.client.Do(req)
	if err != nil {
		recordSpanError(span, err)
		return "", err
	}
	defer resp.Body.Close()
	span.SetAttributes(attribute.Int("http.status_code", resp.StatusCode))

	if resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusNotFound {
		return "", usecase.ErrZipcodeNotFound
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		err := fmt.Errorf("viacep returned status %d", resp.StatusCode)
		recordSpanError(span, err)
		return "", err
	}

	var payload viaCEPResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		recordSpanError(span, err)
		return "", err
	}
	if isViaCEPError(payload.Erro) || payload.Localidade == "" {
		return "", usecase.ErrZipcodeNotFound
	}

	span.SetAttributes(attribute.String("city", payload.Localidade))
	return payload.Localidade, nil
}

func recordSpanError(span trace.Span, err error) {
	span.RecordError(err)
	span.SetStatus(codes.Error, err.Error())
}

func isViaCEPError(value any) bool {
	switch v := value.(type) {
	case bool:
		return v
	case string:
		return v == "true"
	default:
		return false
	}
}
