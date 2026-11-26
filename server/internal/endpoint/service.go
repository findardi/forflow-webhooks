package endpoint

import (
	"context"
	"crypto/cipher"
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"strings"

	"github.com/findardi/forflow-webhooks/server/db/store/sqlc"
	"github.com/findardi/forflow-webhooks/server/internal/helper"
	"github.com/findardi/forflow-webhooks/server/internal/netguard"
	"github.com/findardi/forflow-webhooks/server/internal/signing"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrInvalidURL           = errors.New("invalid url")
	ErrInvalidApplicationID = errors.New("invalid application_id")
	ErrInvalidEndpointID    = errors.New("invalid endpoint_id")
	ErrEndpointExists       = errors.New("endpoint url already registered for this application")
	ErrApplicationNotFound  = errors.New("application not found")
	ErrEndpointNotFound     = errors.New("endpoint not found")
)

type Service struct {
	q      *sqlc.Queries
	pool   *pgxpool.Pool
	cipher cipher.AEAD
	dev    bool
}

func NewService(pool *pgxpool.Pool, aead cipher.AEAD, dev bool) *Service {
	return &Service{
		q:      sqlc.New(pool),
		pool:   pool,
		cipher: aead,
		dev:    dev,
	}
}

func validateURL(raw string, dev bool) error {
	u, err := url.ParseRequestURI(raw)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidURL, err)
	}

	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("%w: scheme must be http or https", ErrInvalidURL)
	}

	host := u.Hostname()
	if host == "" {
		return fmt.Errorf("%w: missing host", ErrInvalidURL)
	}

	if dev {
		return nil
	}

	if u.Scheme != "https" {
		return fmt.Errorf("%w: scheme must be https", ErrInvalidURL)
	}

	host = strings.ToLower(strings.TrimSuffix(host, "."))
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return fmt.Errorf("%w: host not allowed", ErrInvalidURL)
	}

	if ip, err := netip.ParseAddr(host); err == nil && netguard.Blocked(ip) {
		return fmt.Errorf("%w: host not allowed", ErrInvalidURL)
	}

	return nil
}

func (s *Service) Create(ctx context.Context, request CreateRequest) (CreateResponse, error) {
	if err := validateURL(request.URL, s.dev); err != nil {
		return CreateResponse{}, err
	}

	appID, err := helper.ToUUID(request.ApplicationID)
	if err != nil {
		return CreateResponse{}, fmt.Errorf("%w: %w", ErrInvalidApplicationID, err)
	}

	secret := signing.GenerateSecret()

	result, err := s.q.CreateEndpoint(ctx, sqlc.CreateEndpointParams{
		ApplicationID: appID,
		Url:           request.URL,
		Secret:        s.cipher.Seal(nil, nil, secret, nil),
	})

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return CreateResponse{}, ErrApplicationNotFound
		}

		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return CreateResponse{}, ErrEndpointExists
		}

		return CreateResponse{}, fmt.Errorf("create endpoint: %w", err)
	}

	return CreateResponse{
		Secret: signing.EncodeSecret(secret),
		Result: result,
	}, nil
}

func (s *Service) ListByApplication(ctx context.Context, applicationID string) ([]sqlc.ListEndpointsByApplicationIDRow, error) {
	appID, err := helper.ToUUID(applicationID)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidApplicationID, err)
	}

	result, err := s.q.ListEndpointsByApplicationID(ctx, appID)
	if err != nil {
		return nil, fmt.Errorf("list endpoints: %w", err)
	}

	return result, nil
}

func (s *Service) Delete(ctx context.Context, applicationID, endpointID string) error {
	appID, err := helper.ToUUID(applicationID)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidApplicationID, err)
	}

	eID, err := helper.ToUUID(endpointID)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidEndpointID, err)
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin delete: %w", err)
	}

	defer func() {
		_ = tx.Rollback(context.WithoutCancel(ctx))
	}()

	q := s.q.WithTx(tx)

	rows, err := q.DeleteEndpoint(ctx, sqlc.DeleteEndpointParams{ID: eID, ApplicationID: appID})
	if err != nil {
		return fmt.Errorf("delete endpoint: %w", err)
	}
	if rows == 0 {
		return ErrEndpointNotFound
	}

	if err := q.CancelStatusDeliveries(ctx, eID); err != nil {
		return fmt.Errorf("cancel deliveries status: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit delete endpoint: %w", err)
	}

	return nil
}

func (s *Service) RotateSecret(ctx context.Context, applicationID, endpointID string) (RotateSecretResponse, error) {
	appID, err := helper.ToUUID(applicationID)
	if err != nil {
		return RotateSecretResponse{}, fmt.Errorf("%w: %w", ErrInvalidApplicationID, err)
	}

	eID, err := helper.ToUUID(endpointID)
	if err != nil {
		return RotateSecretResponse{}, fmt.Errorf("%w: %w", ErrInvalidEndpointID, err)
	}

	secret := signing.GenerateSecret()

	rows, err := s.q.RotateSecret(ctx, sqlc.RotateSecretParams{
		Secret:        s.cipher.Seal(nil, nil, secret, nil),
		ID:            eID,
		ApplicationID: appID,
	})

	if err != nil {
		return RotateSecretResponse{}, fmt.Errorf("rotate secret: %w", err)
	}

	if rows == 0 {
		return RotateSecretResponse{}, ErrEndpointNotFound
	}

	return RotateSecretResponse{Secret: signing.EncodeSecret(secret)}, nil
}
