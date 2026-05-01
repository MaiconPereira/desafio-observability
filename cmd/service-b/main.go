package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/MaiconPereira/desafio-observability/internal/config"
	"github.com/MaiconPereira/desafio-observability/internal/httpresponse"
	"github.com/MaiconPereira/desafio-observability/internal/observability"
	"github.com/MaiconPereira/desafio-observability/internal/provider"
	"github.com/MaiconPereira/desafio-observability/internal/serviceb"
	"github.com/MaiconPereira/desafio-observability/internal/usecase"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	cfg := config.LoadServiceB()
	shutdown, err := observability.InitTracer(ctx, cfg.ServiceName, cfg.OTELCollectorEndpoint)
	if err != nil {
		log.Fatal(err)
	}
	defer shutdownTracer(shutdown)

	client := &http.Client{
		Timeout:   10 * time.Second,
		Transport: otelhttp.NewTransport(http.DefaultTransport),
	}

	tracer := otel.Tracer("service-b")
	locationProvider := provider.NewViaCEP(cfg.ViaCEPBaseURL, client, tracer)
	temperatureProvider := provider.NewWeatherAPI(cfg.WeatherAPIURL, cfg.WeatherAPIKey, client, tracer)
	getWeather := usecase.NewGetWeatherByZipcode(locationProvider, temperatureProvider)
	handler := serviceb.NewHandler(getWeather)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health-check", httpresponse.HealthCheck)
	mux.Handle("GET /temperatures/{cep}", otelhttp.NewHandler(http.HandlerFunc(handler.GetWeatherFromPath), "GET /temperatures/{cep}"))
	mux.Handle("POST /temperatures", otelhttp.NewHandler(http.HandlerFunc(handler.GetWeatherFromBody), "POST /temperatures"))
	mux.Handle("POST /weather", otelhttp.NewHandler(http.HandlerFunc(handler.GetWeatherFromBody), "POST /weather"))

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("service-b listening on %s", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown http server: %v", err)
	}
}

func shutdownTracer(shutdown func(context.Context) error) {
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown tracer: %v", err)
	}
}
