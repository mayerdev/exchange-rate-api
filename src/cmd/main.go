package main

import (
	"exchange-rate-api/handler"
	"exchange-rate-api/internal/cache"
	"exchange-rate-api/internal/config"
	"exchange-rate-api/internal/erapi"
	"exchange-rate-api/internal/rates"
	"exchange-rate-api/natshandler"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/nats-io/nats.go"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("failed to load config")
	}

	erapiClient := erapi.NewClient(cfg.ErAPIKey)
	ratesCache := cache.NewCache("cache.json", 6*time.Hour)
	ratesService := rates.NewService(ratesCache, erapiClient)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	switch cfg.Mode {
	case "NATS":
		nc, err := nats.Connect(cfg.NatsURL)
		if err != nil {
			log.Fatal().Err(err).Str("url", cfg.NatsURL).Msg("failed to connect to NATS")
		}
		defer nc.Close()

		srv := natshandler.NewServer(ratesService, cfg.NatsSubject)
		if err := srv.Listen(nc); err != nil {
			log.Fatal().Err(err).Msg("failed to start NATS subscription")
		}

		log.Info().Str("subject", cfg.NatsSubject).Msg("listening on NATS")
		<-quit

	default:
		h := handler.NewHandler(ratesService)
		app := fiber.New()

		app.Use(cors.New(cors.Config{
			AllowOrigins: []string{"*"},
			AllowHeaders: []string{"Content-Type", "Authorization", "X-Requested-With", "X-CSRF-Token", "Accept", "Accept-Language", "Accept-Encoding", "X-Flow-UUID", "X-Idempotency-Key"},
			AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		}))

		app.Get("/:base/:quote", h.GetRate)

		go func() {
			<-quit
			_ = app.Shutdown()
		}()

		log.Info().Str("addr", cfg.ListenAddr).Msg("starting HTTP server")
		if err := app.Listen(cfg.ListenAddr); err != nil {
			log.Fatal().Err(err).Msg("HTTP server error")
		}
	}
}
