// Package app configures and runs application.
package bootstrap

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/Amrakk/RakStage-Server/interaction_server/config"
	"github.com/Amrakk/RakStage-Server/interaction_server/internal/infrastructure/cache"
	"github.com/Amrakk/RakStage-Server/interaction_server/internal/infrastructure/messaging"
	"github.com/Amrakk/RakStage-Server/interaction_server/internal/infrastructure/persistence"
	"github.com/Amrakk/RakStage-Server/interaction_server/internal/presentation/http"
	"github.com/Amrakk/RakStage-Server/interaction_server/pkg/httpserver"
	"github.com/Amrakk/RakStage-Server/interaction_server/pkg/logger"
)

// Run creates objects via constructors.
func Run(cfg *config.Config) {
	l := logger.New(cfg.Log.Level)

	// Repository
	db, err := persistence.NewDatabase(cfg)
	if err != nil {
		l.Fatal(fmt.Errorf("app - Run - persistence.NewDatabase: %w", err))
	}
	defer db.Close()

	// Cache client
	cacheClient, err := cache.NewCache(cfg.Redis.URL)
	if err != nil {
		l.Fatal(fmt.Errorf("app - Run - cache.NewCache: %w", err))
	}
	defer cacheClient.Close()

	// Message Bus
	messageBus := messaging.NewMessageBusWithConfig(
		cfg.Kafka.Brokers,
		l.Zerolog(),
		cfg.Kafka.Control.ProducerEnabled,
		cfg.Kafka.Control.ConsumerEnabled,
	)
	defer func() {
		if err := messageBus.Close(); err != nil {
			l.Error(fmt.Errorf("app - Run - messaging.Close: %w", err))
		}
	}()

	// Setup context for message bug operations
	ctx := context.Background()

	// Start consumers
	messageBus.StartAllConsumers(ctx)

	// HTTP Server
	httpServer := httpserver.New(cfg, httpserver.Port(cfg.HTTP.Port))
	http.NewRouter(httpServer.App, cfg, l)

	// Start servers
	httpServer.Start()

	l.Info("[INIT] app running at port http:%s", cfg.HTTP.Port)

	// Waiting signal
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)

	select {
	case s := <-interrupt:
		l.Info("%s", "app - Run - signal: "+s.String())
	case err = <-httpServer.Notify():
		l.Error(fmt.Errorf("app - Run - httpServer.Notify: %w", err))
	}

	// Shutdown
	err = httpServer.Shutdown()
	if err != nil {
		l.Error(fmt.Errorf("app - Run - httpServer.Shutdown: %w", err))
	}
}
