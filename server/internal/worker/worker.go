package worker

import (
	"context"
	"crypto/cipher"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/findardi/forflow-webhooks/server/db/store/sqlc"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	pollInterval   = time.Second
	workers        = 50
	maxPerEndpoint = 2
)

type Worker struct {
	svc *Service
}

func NewWorker(pool *pgxpool.Pool, log *slog.Logger, aead cipher.AEAD, dev bool) *Worker {
	return &Worker{
		svc: NewService(pool, log, aead, dev),
	}
}

func (w *Worker) Run(ctx context.Context) error {
	n, err := w.svc.q.ResetProcessing(ctx)
	if err != nil {
		return fmt.Errorf("reset processing: %w", err)
	}

	if n > 0 {
		w.svc.Log.Warn("orpahned deliveries reset", "count", n)
	}

	jobs := make(chan sqlc.GetClaimRow)
	sem := make(chan struct{}, workers)
	var wg sync.WaitGroup

	wg.Go(func() {
		defer close(jobs)
		w.poll(ctx, jobs, sem)
	})

	for range workers {
		wg.Go(func() {
			for job := range jobs {
				workCtx := context.WithoutCancel(ctx)
				w.svc.Record(workCtx, ctx, job, w.svc.Send(workCtx, job))
				<-sem
			}
		})
	}

	wg.Wait()
	return nil
}

func (w *Worker) poll(ctx context.Context, jobs chan<- sqlc.GetClaimRow, sem chan struct{}) {
	for {
		select {
		case <-ctx.Done():
			return
		case sem <- struct{}{}:
		}

		job, ok, err := w.svc.Claim(ctx, maxPerEndpoint)
		if err != nil && ctx.Err() == nil {
			w.svc.Log.Error("claim delivery", "error", err)
		}

		if err != nil || !ok {
			<-sem
			select {
			case <-ctx.Done():
				return
			case <-time.After(pollInterval):
			}
			continue
		}

		jobs <- job
	}
}
