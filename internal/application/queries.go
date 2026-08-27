package application

import (
	"context"
	"ventpulse/internal/domain"
	"ventpulse/internal/store"
)

func (s *Service) Topologies(ctx context.Context) ([]domain.Topology, error) {
	var r []domain.Topology
	err := s.repo.Read(ctx, func(v store.View) error { r = v.Topologies(); return nil })
	return r, err
}
func (s *Service) Anomalies(ctx context.Context) ([]domain.Anomaly, error) {
	var r []domain.Anomaly
	err := s.repo.Read(ctx, func(v store.View) error { r = v.Anomalies(); return nil })
	return r, err
}
func (s *Service) Topology(ctx context.Context, id domain.ID) (*domain.Topology, error) {
	var r *domain.Topology
	err := s.repo.Read(ctx, func(v store.View) error { var e error; r, e = v.Topology(id); return e })
	return r, err
}
func (s *Service) Anomaly(ctx context.Context, id domain.ID) (*domain.Anomaly, error) {
	var r *domain.Anomaly
	err := s.repo.Read(ctx, func(v store.View) error { var e error; r, e = v.Anomaly(id); return e })
	return r, err
}

func (s *Service) SensorHistory(ctx context.Context, key string) ([]domain.Reading, error) {
	var result []domain.Reading
	err := s.repo.Read(ctx, func(v store.View) error { result = v.SensorReadings(key); return nil })
	return result, err
}

func (s *Service) Audits(ctx context.Context, id domain.ID, limit int) ([]domain.AuditEvent, error) {
	var result []domain.AuditEvent
	err := s.repo.Read(ctx, func(v store.View) error { result = v.Audits(id, limit); return nil })
	return result, err
}
