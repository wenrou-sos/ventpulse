package store

import (
	"context"
	"ventpulse/internal/domain"
)

type IdempotencyRecord struct {
	Scope       string    `json:"scope"`
	Key         string    `json:"key"`
	Fingerprint string    `json:"fingerprint"`
	EntityID    domain.ID `json:"entity_id"`
}
type View interface {
	Topology(domain.ID) (*domain.Topology, error)
	Topologies() []domain.Topology
	SensorReadings(string) []domain.Reading
	Anomalies() []domain.Anomaly
	Anomaly(domain.ID) (*domain.Anomaly, error)
	Plans() []domain.Plan
	Plan(domain.ID) (*domain.Plan, error)
	ExecutionByPlan(domain.ID) (*domain.Execution, error)
	Audits(domain.ID, int) []domain.AuditEvent
	Idempotency(string, string) (IdempotencyRecord, bool)
}
type Tx interface {
	View
	PutTopology(domain.Topology)
	PutReading(domain.Reading)
	PutAnomaly(domain.Anomaly)
	PutPlan(domain.Plan)
	PutExecution(domain.Execution)
	AppendAudit(domain.AuditEvent)
	PutIdempotency(IdempotencyRecord)
}
type Repository interface {
	Read(context.Context, func(View) error) error
	Update(context.Context, func(Tx) error) error
	Ready() bool
	Close() error
}
