package apikeys

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/findardi/forflow-webhooks/server/db/store/sqlc"
	"github.com/findardi/forflow-webhooks/server/internal/helper"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	keyPrefix     = "ff_"
	maxNameLength = 100
)

var (
	ErrInvalidEnvironmentID = errors.New("invalid environment_id")
	ErrInvalidName          = errors.New("invalid name")
	ErrInvalidApiKeyID      = errors.New("invalid api_keys_id")
	ErrInvalidExpiry        = errors.New("expired_in must be 7days, 30days, 90days or 120days")
	ErrEnvironmentNotFound  = errors.New("environment not found")
	ErrApiKeyNotFound       = errors.New("api key not found")
)

var expiryDays = map[string]int32{
	"7days":   7,
	"30days":  30,
	"90days":  90,
	"120days": 120,
}

type Service struct {
	q    *sqlc.Queries
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{
		q:    sqlc.New(pool),
		pool: pool,
	}
}

func generateKey() (plain string, hash []byte) {
	buf := make([]byte, 32)
	_, _ = rand.Read(buf)
	plain = keyPrefix + base64.RawURLEncoding.EncodeToString(buf)
	return plain, hashKey(plain)
}

func hashKey(plain string) []byte {
	sum := sha256.Sum256([]byte(plain))
	return sum[:]
}

func (s *Service) Create(ctx context.Context, request Create) (CreateResponse, error) {
	eId, err := helper.ToUUID(request.EnvironmentID)
	if err != nil {
		return CreateResponse{}, fmt.Errorf("%w: %w", ErrInvalidEnvironmentID, err)
	}

	name := strings.TrimSpace(request.Name)
	if name == "" {
		return CreateResponse{}, fmt.Errorf("%w: name is required", ErrInvalidName)
	}
	if utf8.RuneCountInString(name) > maxNameLength {
		return CreateResponse{}, fmt.Errorf("%w: max %d characters", ErrInvalidName, maxNameLength)
	}

	days, ok := expiryDays[request.ExpiredIn]
	if !ok {
		return CreateResponse{}, ErrInvalidExpiry
	}

	plain, hash := generateKey()

	row, err := s.q.CreateApiKey(ctx, sqlc.CreateApiKeyParams{
		EnvironmentID: eId,
		Name:          name,
		KeyHash:       hash,
		Days:          days,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return CreateResponse{}, ErrEnvironmentNotFound
	}
	if err != nil {
		return CreateResponse{}, fmt.Errorf("create api_keys: %w", err)
	}

	return CreateResponse{CreateApiKeyRow: row, Key: plain}, nil
}

func (s *Service) List(ctx context.Context, environmentID string) ([]sqlc.ListApiKeysRow, error) {
	envID, err := helper.ToUUID(environmentID)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidEnvironmentID, err)
	}

	result, err := s.q.ListApiKeys(ctx, envID)
	if err != nil {
		return nil, fmt.Errorf("list api_keys: %w", err)
	}

	return result, nil
}

func (s *Service) Delete(ctx context.Context, apiKeyId string) error {
	aID, err := helper.ToUUID(apiKeyId)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidApiKeyID, err)
	}

	rows, err := s.q.DeleteApiKey(ctx, aID)
	if err != nil {
		return fmt.Errorf("delete api_keys: %w", err)
	}
	if rows == 0 {
		return ErrApiKeyNotFound
	}

	return nil
}
