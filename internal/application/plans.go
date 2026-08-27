package application

import (
	"context"
	"strings"
	"time"
	"ventpulse/internal/domain"
	"ventpulse/internal/store"
)

type CreatePlanInput struct {
	AnomalyID domain.ID   `json:"anomaly_id"`
	Name      string      `json:"name"`
	Risk      domain.Risk `json:"risk"`
}
type ActionInput struct {
	Key            string             `json:"key"`
	DeviceKey      string             `json:"device_key"`
	Target         domain.DeviceState `json:"target"`
	Compensate     domain.DeviceState `json:"compensate"`
	DependsOn      []string           `json:"depends_on"`
	MaxAttempts    int                `json:"max_attempts"`
	TimeoutSeconds int                `json:"timeout_seconds"`
}
type DecisionInput struct {
	Approved bool   `json:"approved"`
	Comment  string `json:"comment"`
}

func (s *Service) CreatePlan(ctx context.Context, actor string, in CreatePlanInput) (*domain.Plan, error) {
	now := s.clock.Now()
	var result *domain.Plan
	err := s.repo.Update(ctx, func(tx store.Tx) error {
		anomaly, err := tx.Anomaly(in.AnomalyID)
		if err != nil {
			return err
		}
		topology, err := tx.Topology(anomaly.TopologyID)
		if err != nil {
			return err
		}
		p, err := domain.NewPlan(domain.NewID("plan", now), anomaly.ID, topology.ID, in.Name, in.Risk, actor, now)
		if err != nil {
			return err
		}
		tx.PutPlan(*p)
		tx.AppendAudit(domain.NewAudit(domain.NewID("audit", now), "计划", p.ID, actor, "创建联控计划", map[string]string{"异常": anomaly.ID.String()}, now))
		result = p
		return nil
	})
	return result, err
}
func (s *Service) AddAction(ctx context.Context, actor string, id domain.ID, in ActionInput) (*domain.Plan, error) {
	now := s.clock.Now()
	var result *domain.Plan
	err := s.repo.Update(ctx, func(tx store.Tx) error {
		p, err := tx.Plan(id)
		if err != nil {
			return err
		}
		topology, err := tx.Topology(p.TopologyID)
		if err != nil {
			return err
		}
		action := domain.Action{Key: strings.TrimSpace(in.Key), DeviceKey: in.DeviceKey, Target: in.Target, Compensate: in.Compensate, DependsOn: append([]string(nil), in.DependsOn...), MaxAttempts: in.MaxAttempts, Timeout: time.Duration(in.TimeoutSeconds) * time.Second}
		if err := p.AddAction(action, *topology, now); err != nil {
			return err
		}
		tx.PutPlan(*p)
		result = p
		return nil
	})
	return result, err
}
func (s *Service) SubmitPlan(ctx context.Context, actor string, id domain.ID) (*domain.Plan, error) {
	now := s.clock.Now()
	var result *domain.Plan
	err := s.repo.Update(ctx, func(tx store.Tx) error {
		p, err := tx.Plan(id)
		if err != nil {
			return err
		}
		if p.Creator != actor {
			return domain.ErrForbidden
		}
		if err := p.Submit(now); err != nil {
			return err
		}
		tx.PutPlan(*p)
		tx.AppendAudit(domain.NewAudit(domain.NewID("audit", now), "计划", id, actor, "提交联控审批", nil, now))
		result = p
		return nil
	})
	return result, err
}
func (s *Service) DecidePlan(ctx context.Context, actor string, id domain.ID, in DecisionInput) (*domain.Plan, error) {
	now := s.clock.Now()
	var result *domain.Plan
	err := s.repo.Update(ctx, func(tx store.Tx) error {
		p, err := tx.Plan(id)
		if err != nil {
			return err
		}
		if err := p.Decide(actor, in.Approved, in.Comment, now); err != nil {
			return err
		}
		tx.PutPlan(*p)
		tx.AppendAudit(domain.NewAudit(domain.NewID("audit", now), "计划", id, actor, "处理联控审批", nil, now))
		result = p
		return nil
	})
	return result, err
}
