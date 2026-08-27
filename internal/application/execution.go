package application

import (
	"context"
	"time"
	"ventpulse/internal/domain"
	"ventpulse/internal/gateway"
	"ventpulse/internal/store"
)

func (s *Service) StartPlan(ctx context.Context, actor, key string, id domain.ID, lease time.Duration) (*domain.Execution, error) {
	now := s.clock.Now()
	fp, _ := store.Fingerprint(id)
	var result *domain.Execution
	err := s.repo.Update(ctx, func(tx store.Tx) error {
		if record, ok := tx.Idempotency("启动", key); ok {
			if record.Fingerprint != fp {
				return domain.ErrIdempotencyReuse
			}
			return nil
		}
		p, err := tx.Plan(id)
		if err != nil {
			return err
		}
		if p.Status != domain.PlanApproved {
			return domain.ErrConflict
		}
		if _, err := tx.ExecutionByPlan(id); err == nil {
			return domain.ErrConflict
		}
		e := domain.NewExecution(domain.NewID("execution", now), *p, now)
		tx.PutExecution(*e)
		tx.PutIdempotency(store.IdempotencyRecord{Scope: "启动", Key: key, Fingerprint: fp, EntityID: e.ID})
		tx.AppendAudit(domain.NewAudit(domain.NewID("audit", now), "计划", id, actor, "启动联控执行", nil, now))
		result = e
		return nil
	})
	return result, err
}
func (s *Service) ApplyAction(ctx context.Context, owner string, id domain.ID, key string, device domain.Device, state domain.DeviceState, gw gateway.Gateway) (*domain.Execution, error) {
	now := s.clock.Now()
	var result *domain.Execution
	err := s.repo.Update(ctx, func(tx store.Tx) error {
		e, err := tx.ExecutionByPlan(id)
		if err != nil {
			return err
		}
		if err := e.CheckLease(owner, now); err != nil {
			return err
		}
		if err := e.Start(key, owner, now); err != nil {
			return err
		}
		action := domain.Action{Key: key, DeviceKey: device.Key, Target: state, Compensate: device.Observed, MaxAttempts: 1, Timeout: time.Second}
		runCtx, cancel := context.WithTimeout(ctx, action.Timeout)
		out, runErr := gw.Apply(runCtx, device, state, 1)
		cancel()
		if runErr != nil {
			if out.Output == "" {
				out.Output = runErr.Error()
			}
			runErr = nil
		}
		if err := e.Complete(action, owner, out.Output, runErr, now); err != nil {
			return err
		}
		tx.PutExecution(*e)
		result = e
		return nil
	})
	return result, err
}
