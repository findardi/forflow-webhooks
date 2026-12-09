package app

import (
	"context"
	"crypto/cipher"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/findardi/forflow-webhooks/server/db"
	"github.com/findardi/forflow-webhooks/server/db/store/sqlc"
	"github.com/findardi/forflow-webhooks/server/internal/apikeys"
	"github.com/findardi/forflow-webhooks/server/internal/application"
	"github.com/findardi/forflow-webhooks/server/internal/config"
	"github.com/findardi/forflow-webhooks/server/internal/delivery"
	"github.com/findardi/forflow-webhooks/server/internal/endpoint"
	"github.com/findardi/forflow-webhooks/server/internal/environment"
	"github.com/findardi/forflow-webhooks/server/internal/message"
	"github.com/findardi/forflow-webhooks/server/internal/signing"
	"github.com/findardi/forflow-webhooks/server/internal/worker"
	"github.com/jackc/pgx/v5/pgxpool"
)

const ShutdownTimeout = 10 * time.Second

func RunAPI(ctx context.Context, cfg config.Config, log *slog.Logger) error {
	aead, err := signing.NewSecretCipher(cfg.SecretKey)
	if err != nil {
		return fmt.Errorf("secret cipher: %w", err)
	}

	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}

	log.Info("database connection good")
	defer pool.Close()

	if cfg.Development == "dev" {
		if err := sqlc.New(pool).ResetDevData(ctx); err != nil {
			return fmt.Errorf("reset dev data: %w", err)
		}
		log.Warn("dev mode: attempts, deliveries, messages truncated")
	}

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           NewRouter(pool, aead, cfg.Development == "dev"),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("http server listening", "addr", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}

		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	log.Info("shutting down http server")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), ShutdownTimeout)
	defer cancel()

	return srv.Shutdown(shutdownCtx)
}

func RunWorker(ctx context.Context, cfg config.Config, log *slog.Logger) error {
	aead, err := signing.NewSecretCipher(cfg.SecretKey)
	if err != nil {
		return fmt.Errorf("secret cipher: %w", err)
	}

	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}

	log.Info("database connection good")
	defer pool.Close()

	log.Info("worker started")
	return worker.NewWorker(pool, log, aead, cfg.Development == "dev").Run(ctx)
}

func NewRouter(pool *pgxpool.Pool, aead cipher.AEAD, dev bool) http.Handler {
	mux := http.NewServeMux()

	registerEnvironmentRoutes(mux, pool)
	registerApplicationRoutes(mux, pool)
	registerApiKeyRoutes(mux, pool)
	registerEndpointRoutes(mux, pool, aead, dev)
	registerMessageRoutes(mux, pool)
	registerDeliveryRoutes(mux, pool)

	return mux
}

func registerEnvironmentRoutes(mux *http.ServeMux, pool *pgxpool.Pool) {
	h := environment.NewHandler(pool)

	mux.HandleFunc("POST /environments", h.CreateEnvironment)
	mux.HandleFunc("GET /environments", h.List)
	mux.HandleFunc("GET /environments/{envID}", h.GetEnvironment)
	mux.HandleFunc("DELETE /environments/{envID}", h.Delete)
}

func registerApplicationRoutes(mux *http.ServeMux, pool *pgxpool.Pool) {
	h := application.NewHandler(pool)

	mux.HandleFunc("POST /environments/{envID}/applications", h.Create)
	mux.HandleFunc("GET /environments/{envID}/applications", h.List)
	mux.HandleFunc("DELETE /applications/{appID}", h.Delete)
}

func registerApiKeyRoutes(mux *http.ServeMux, pool *pgxpool.Pool) {
	h := apikeys.NewHandler(pool)

	mux.HandleFunc("POST /environments/{envID}/api-keys", h.Create)
	mux.HandleFunc("GET /environments/{envID}/api-keys", h.List)
	mux.HandleFunc("DELETE /api-keys/{keyID}", h.Delete)
}

func registerEndpointRoutes(mux *http.ServeMux, pool *pgxpool.Pool, aead cipher.AEAD, dev bool) {
	h := endpoint.NewHandler(pool, aead, dev)

	mux.HandleFunc("POST /applications/{appID}/endpoints", h.Create)
	mux.HandleFunc("GET /applications/{appID}/endpoints", h.List)
	mux.HandleFunc("DELETE /applications/{appID}/endpoints/{endpointID}", h.Delete)
	mux.HandleFunc("POST /applications/{appID}/endpoints/{endpointID}/secret/rotate", h.RotateSecret)
}

func registerMessageRoutes(mux *http.ServeMux, pool *pgxpool.Pool) {
	h := message.NewHandler(pool)
	keys := apikeys.NewService(pool)

	mux.HandleFunc("POST /applications/{appID}/messages", keys.Require(h.CreateMessage))
	mux.HandleFunc("GET /applications/{appID}/messages", h.ListByApplication)
	mux.HandleFunc("GET /applications/{appID}/endpoints/{endpointID}/messages", h.ListMessage)
}

func registerDeliveryRoutes(mux *http.ServeMux, pool *pgxpool.Pool) {
	h := delivery.NewHandler(pool)

	mux.HandleFunc("GET /applications/{appID}/deliveries/{deliveryID}", h.Get)
	mux.HandleFunc("GET /applications/{appID}/deliveries/{deliveryID}/attempts", h.ListAttempts)
}
