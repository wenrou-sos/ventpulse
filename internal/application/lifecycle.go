package application

import (
	"context"
	"strings"
	"ventpulse/internal/domain"
	"ventpulse/internal/store"
)

func (s *Service) ControlAnomaly(ctx context.Context, actor string, id domain.ID) (*domain.Anomaly, error) {
	now := s.clock.Now()
	var result *domain.Anomaly
	err := s.repo.Update(ctx, func(tx store.Tx) error {
		a, err := tx.Anomaly(id)
		if err != nil {
			return err
		}
		if err := a.BeginControl(now); err != nil {
			return err
		}
		tx.PutAnomaly(*a)
		tx.AppendAudit(domain.NewAudit(domain.NewID("audit", now), "异常", id, actor, "开始联控", nil, now))
		result = a
		return nil
	})
	return result, err
}
func (s *Service) BeginVerify(ctx context.Context, actor string, id domain.ID) (*domain.Anomaly, error) {
	now := s.clock.Now()
	var result *domain.Anomaly
	err := s.repo.Update(ctx, func(tx store.Tx) error {
		a, err := tx.Anomaly(id)
		if err != nil {
			return err
		}
		if err := a.BeginVerification(now); err != nil {
			return err
		}
		tx.PutAnomaly(*a)
		tx.AppendAudit(domain.NewAudit(domain.NewID("audit", now), "异常", id, actor, "进入恢复验证", nil, now))
		result = a
		return nil
	})
	return result, err
}
func (s *Service) RecoverAnomaly(ctx context.Context, actor string, id domain.ID) (*domain.Anomaly, error) {
	now := s.clock.Now()
	var result *domain.Anomaly
	err := s.repo.Update(ctx, func(tx store.Tx) error {
		a, err := tx.Anomaly(id)
		if err != nil {
			return err
		}
		if err := a.Recover(strings.TrimSpace(actor), now); err != nil {
			return err
		}
		tx.PutAnomaly(*a)
		tx.AppendAudit(domain.NewAudit(domain.NewID("audit", now), "异常", id, actor, "确认通风恢复", nil, now))
		result = a
		return nil
	})
	return result, err
}
