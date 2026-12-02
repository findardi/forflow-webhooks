package environment

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/findardi/forflow-webhooks/server/db/store/sqlc"
	"github.com/findardi/forflow-webhooks/server/internal/helper"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const maxNameLength = 100

var (
	ErrInvalidName          = errors.New("invalid name")
	ErrInvalidEnvironmentID = errors.New("invalid environment_id")
	ErrEnvironmentNotFound  = errors.New("environment not found")
)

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

func (s *Service) CreateEnvironment(ctx context.Context, request CreateEnvironment) (sqlc.Environment, error) {
	name := strings.TrimSpace(request.Name)
	if name == "" {
		return sqlc.Environment{}, fmt.Errorf("%w: name is required", ErrInvalidName)
	}
	if utf8.RuneCountInString(name) > maxNameLength {
		return sqlc.Environment{}, fmt.Errorf("%w: max %d characters", ErrInvalidName, maxNameLength)
	}

	result, err := s.q.CreateEnvironment(ctx, name)
	if err != nil {
		return sqlc.Environment{}, fmt.Errorf("create environment: %w", err)
	}

	return result, nil
}

func (s *Service) List(ctx context.Context) ([]sqlc.Environment, error) {
	result, err := s.q.GetEnvironments(ctx)
	if err != nil {
		return nil, fmt.Errorf("list environments: %w", err)
	}

	return result, nil
}

func (s *Service) GetEnvironment(ctx context.Context, environmentID string) (sqlc.Environment, error) {
	envID, err := helper.ToUUID(environmentID)
	if err != nil {
		return sqlc.Environment{}, fmt.Errorf("%w: %w", ErrInvalidEnvironmentID, err)
	}

	result, err := s.q.GetEnvironment(ctx, envID)
	if errors.Is(err, pgx.ErrNoRows) {
		return sqlc.Environment{}, ErrEnvironmentNotFound
	}
	if err != nil {
		return sqlc.Environment{}, fmt.Errorf("get environment: %w", err)
	}

	return result, nil
}
