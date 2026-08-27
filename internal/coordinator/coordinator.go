package coordinator

import (
	"context"
	"log/slog"
	"time"
	"ventpulse/internal/application"
	"ventpulse/internal/domain"
	"ventpulse/internal/store"
)

type Coordinator struct {
	service         *application.Service
	repo            store.Repository
	logger          *slog.Logger
	interval, lease time.Duration
	owner           string
}

func New(service *application.Service, repo store.Repository, logger *slog.Logger, owner string, interval, lease time.Duration) *Coordinator {
	return &Coordinator{service: service, repo: repo, logger: logger, owner: owner, interval: interval, lease: lease}
}
func (c *Coordinator) Run(ctx context.Context) error {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			c.tick(ctx)
		}
	}
}
func (c *Coordinator) tick(ctx context.Context) {
	_, _ = c.service.Topologies(ctx)
	_ = c.repo.Read(ctx, func(v store.View) error {
		for _, a := range v.Anomalies() {
			if a.Status == domain.AnomalyConfirmed || a.Status == domain.AnomalyControlling {
				c.logger.Debug("异常待联控", "异常", a.ID)
			}
		}
		return nil
	})
}

func (c *Coordinator) ScanOnce(ctx context.Context) error {
	if !c.service.Ready() {
		return domain.ErrConflict
	}
	c.tick(ctx)
	return nil
}

func (c *Coordinator) LeaseDuration() time.Duration { return c.lease }

func (c *Coordinator) Worker() string { return c.owner }
