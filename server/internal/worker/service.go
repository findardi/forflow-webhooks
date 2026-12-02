package worker

import (
	"bytes"
	"context"
	"crypto/cipher"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"net"
	"net/http"
	"syscall"
	"time"

	"github.com/findardi/forflow-webhooks/server/db/store/sqlc"
	"github.com/findardi/forflow-webhooks/server/internal/netguard"
	"github.com/findardi/forflow-webhooks/server/internal/signing"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

var retrySchedule = []time.Duration{
	5 * time.Second,
	5 * time.Minute,
	30 * time.Minute,
	2 * time.Hour,
	5 * time.Hour,
	10 * time.Hour,
}

const (
	maxDrainBytes     = 64 << 10
	recordTimeout     = 10 * time.Second
	recordBackoffBase = time.Second
	recordBackoffMax  = 30 * time.Second
)

type Service struct {
	q          *sqlc.Queries
	httpClient *http.Client
	Log        *slog.Logger
	Pool       *pgxpool.Pool
	cipher     cipher.AEAD
	now        func() time.Time
	jitter     func(time.Duration) time.Duration
}

func NewService(pool *pgxpool.Pool, log *slog.Logger, aead cipher.AEAD, dev bool) *Service {
	var transport http.RoundTripper = netguard.NewTransport()
	if dev {
		transport = http.DefaultTransport
	}

	return &Service{
		q:    sqlc.New(pool),
		Pool: pool,
		httpClient: &http.Client{
			Timeout:       15 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
			Transport:     transport,
		},
		Log:    log,
		cipher: aead,
		now:    time.Now,
		jitter: tenPercentJitter,
	}
}

func tenPercentJitter(d time.Duration) time.Duration {
	if d < 10 {
		return d
	}
	return d + rand.N(d/10)
}

func (s *Service) Claim(ctx context.Context, maxPerEndpoint int32) (sqlc.GetClaimRow, bool, error) {
	job, err := s.q.GetClaim(ctx, maxPerEndpoint)

	if errors.Is(err, pgx.ErrNoRows) {
		s.Log.Debug("no job pending")
		return sqlc.GetClaimRow{}, false, nil
	}

	if err != nil {
		return sqlc.GetClaimRow{}, false, fmt.Errorf("claim delivery: %w", err)
	}

	return job, true, nil
}

type outcome int

const (
	outcomeSent outcome = iota
	outcomeEndpointFailed
	outcomeDiscarded
)

type sendResult struct {
	outcome        outcome
	responseStatus *int32
	errorKind      string
}

func errorKind(err error) string {
	var dnsErr *net.DNSError
	var netErr net.Error
	switch {
	case errors.Is(err, netguard.ErrBlocked):
		return "blocked"
	case errors.As(err, &dnsErr):
		return "dns"
	case errors.As(err, &netErr) && netErr.Timeout():
		return "timeout"
	case errors.Is(err, syscall.ECONNREFUSED):
		return "conn_refused"
	}
	return "other"
}

func (s *Service) Send(ctx context.Context, job sqlc.GetClaimRow) sendResult {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, job.Url, bytes.NewReader(job.Payload))
	if err != nil {
		s.Log.Warn("build request", "delivery_id", job.DeliveryID.String(), "error", err)
		return sendResult{
			outcome:   outcomeDiscarded,
			errorKind: "invalid_request",
		}
	}

	secrets, err := s.openSecrets(job)
	if err != nil {
		s.Log.Error("open endpoint secret", "delivery_id", job.DeliveryID.String(), "error", err)
		return sendResult{
			outcome:   outcomeEndpointFailed,
			errorKind: "secret_decrypt",
		}
	}

	ts := s.now()

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("webhook-id", job.MessageID.String())
	req.Header.Set("webhook-timestamp", signing.FormatTimestamp(ts))

	req.Header.Set("webhook-signature", signing.SignAll(secrets, job.MessageID.String(), ts, job.Payload))
	resp, err := s.httpClient.Do(req)
	if err != nil {
		kind := errorKind(err)
		s.Log.Warn("send request", "delivery_id", job.DeliveryID.String(), "error_kind", kind, "error", err)
		return sendResult{
			outcome:   outcomeEndpointFailed,
			errorKind: kind,
		}
	}

	defer func() {
		_ = resp.Body.Close()
	}()

	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxDrainBytes))

	code := int32(resp.StatusCode)
	result := sendResult{
		outcome:        outcomeEndpointFailed,
		responseStatus: &code,
	}
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		result.outcome = outcomeSent
	}

	return result
}

func (s *Service) openSecrets(job sqlc.GetClaimRow) ([][]byte, error) {
	sealed := [][]byte{job.Secret}
	if job.PreviousSecret != nil {
		sealed = append(sealed, job.PreviousSecret)
	}

	secrets := make([][]byte, len(sealed))
	for i, c := range sealed {
		raw, err := s.cipher.Open(nil, nil, c, nil)
		if err != nil {
			return nil, err
		}
		secrets[i] = raw
	}

	return secrets, nil
}

func nextRetry(attemptsBefore int32) (wait time.Duration, ok bool) {
	if attemptsBefore < 0 || int(attemptsBefore) >= len(retrySchedule) {
		return 0, false
	}

	return retrySchedule[attemptsBefore], true
}

func (s *Service) Record(ctx, shutdown context.Context, job sqlc.GetClaimRow, res sendResult) {
	attrs := []any{
		"delivery_id", job.DeliveryID.String(),
		"attempt", job.AttemptCount + 1,
		"error_kind", res.errorKind,
	}

	if res.responseStatus != nil {
		attrs = append(attrs, "response_status", *res.responseStatus)
	}

	backoff := recordBackoffBase
	for {
		status, recorded, err := s.record(ctx, job, res)
		switch {
		case err == nil && !recorded:
			s.Log.Warn("lease lost before recording outcome", attrs...)
			return
		case err == nil:
			s.Log.Info("delivery attempt recorded", append(attrs, "outcome", status)...)
			return
		}

		s.Log.Error("record delivery outcome", append(attrs, "error", err, "retry_in", backoff)...)
		select {
		case <-shutdown.Done():
			return
		case <-time.After(backoff):
		}
		backoff = min(backoff*2, recordBackoffMax)
	}
}

func (s *Service) record(ctx context.Context, job sqlc.GetClaimRow, res sendResult) (string, bool, error) {
	ctx, cancel := context.WithTimeout(ctx, recordTimeout)
	defer cancel()

	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return "", false, fmt.Errorf("begin record: %w", err)
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	q := s.q.WithTx(tx)

	var (
		rows   int64
		status string
	)

	switch res.outcome {
	case outcomeSent:
		status = "succeeded"
		rows, err = q.MarkSuccess(ctx, sqlc.MarkSuccessParams{ID: job.DeliveryID, AttemptCount: job.AttemptCount})
	case outcomeDiscarded:
		status = "failed"
		rows, err = q.MarkFailed(ctx, sqlc.MarkFailedParams{ID: job.DeliveryID, AttemptCount: job.AttemptCount})
	case outcomeEndpointFailed:
		if wait, ok := nextRetry(job.AttemptCount); ok {
			next := s.now().Add(s.jitter(wait)).UTC()
			status, err = q.RetryAttempt(ctx, sqlc.RetryAttemptParams{
				ID:            job.DeliveryID,
				NextAttemptAt: pgtype.Timestamptz{Time: next, Valid: true},
				AttemptCount:  job.AttemptCount,
			})
			rows = 1
			if errors.Is(err, pgx.ErrNoRows) {
				rows, err = 0, nil
			}
		} else {
			status = "failed"
			rows, err = q.MarkFailed(ctx, sqlc.MarkFailedParams{ID: job.DeliveryID, AttemptCount: job.AttemptCount})
		}
	}

	if err != nil {
		return "", false, fmt.Errorf("update delivery: %w", err)
	}

	if rows == 0 {
		return "", false, nil
	}

	var code pgtype.Int4
	if res.responseStatus != nil {
		code = pgtype.Int4{Int32: *res.responseStatus, Valid: true}
	}

	var kind pgtype.Text
	if res.errorKind != "" {
		kind = pgtype.Text{String: res.errorKind, Valid: true}
	}

	if err := q.CreateAttempt(ctx, sqlc.CreateAttemptParams{
		DeliveryID:     job.DeliveryID,
		ResponseStatus: code,
		ErrorKind:      kind,
	}); err != nil {
		return "", false, fmt.Errorf("insert attempt: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return "", false, fmt.Errorf("commit record: %w", err)
	}

	return status, true, nil
}
