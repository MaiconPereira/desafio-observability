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
	"github.com/MaiconPereira/desafio-observability/internal/servicea"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	cfg := config.LoadServiceA()
	shutdown, err := observability.InitTracer(ctx, cfg.ServiceName, cfg.OTELCollectorEndpoint)
	if err != nil {
		log.Fatal(err)
	}
	defer shutdownTracer(shutdown)

	client := &http.Client{
		Timeout:   10 * time.Second,
		Transport: otelhttp.NewTransport(http.DefaultTransport),
	}
	handler := servicea.NewHandler(client, cfg.ServiceBURL)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health-check", httpresponse.HealthCheck)
	mux.Handle("POST /temperatures", otelhttp.NewHandler(http.HandlerFunc(handler.GetWeather), "POST /temperatures"))
	mux.Handle("POST /weather", otelhttp.NewHandler(http.HandlerFunc(handler.GetWeather), "POST /weather"))

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("service-a listening on %s", server.Addr)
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
