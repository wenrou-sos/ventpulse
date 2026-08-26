package store

import (
	"sort"
	"ventpulse/internal/domain"
)

const CurrentSchemaVersion = 1

type Snapshot struct {
	SchemaVersion int                            `json:"schema_version"`
	Revision      uint64                         `json:"revision"`
	Topologies    map[domain.ID]domain.Topology  `json:"topologies"`
	Readings      map[string]domain.Reading      `json:"readings"`
	Anomalies     map[domain.ID]domain.Anomaly   `json:"anomalies"`
	Plans         map[domain.ID]domain.Plan      `json:"plans"`
	Executions    map[domain.ID]domain.Execution `json:"executions"`
	Audits        []domain.AuditEvent            `json:"audits"`
	Idempotency   map[string]IdempotencyRecord   `json:"idempotency"`
}

func NewSnapshot() Snapshot {
	return Snapshot{SchemaVersion: 1, Topologies: map[domain.ID]domain.Topology{}, Readings: map[string]domain.Reading{}, Anomalies: map[domain.ID]domain.Anomaly{}, Plans: map[domain.ID]domain.Plan{}, Executions: map[domain.ID]domain.Execution{}, Audits: []domain.AuditEvent{}, Idempotency: map[string]IdempotencyRecord{}}
}
func (s Snapshot) Clone() Snapshot {
	c := NewSnapshot()
	c.SchemaVersion = s.SchemaVersion
	c.Revision = s.Revision
	for id, t := range s.Topologies {
		t.Nodes = copyNodes(t.Nodes)
		t.Routes = copyRoutes(t.Routes)
		t.Devices = copyDevices(t.Devices)
		t.Sensors = copySensors(t.Sensors)
		c.Topologies[id] = t
	}
	for k, v := range s.Readings {
		c.Readings[k] = v
	}
	for id, a := range s.Anomalies {
		a.AffectedNodes = append([]string(nil), a.AffectedNodes...)
		c.Anomalies[id] = a
	}
	for id, p := range s.Plans {
		p.Actions = append([]domain.Action(nil), p.Actions...)
		c.Plans[id] = p
	}
	for id, e := range s.Executions {
		e.Runs = map[string]*domain.ActionRun{}
		for k, r := range s.Executions[id].Runs {
			x := *r
			x.DependsOn = append([]string(nil), r.DependsOn...)
			e.Runs[k] = &x
		}
		c.Executions[id] = e
	}
	c.Audits = append([]domain.AuditEvent(nil), s.Audits...)
	for k, v := range s.Idempotency {
		c.Idempotency[k] = v
	}
	return c
}
func copyNodes(m map[string]domain.Node) map[string]domain.Node {
	r := map[string]domain.Node{}
	for k, v := range m {
		r[k] = v
	}
	return r
}
func copyRoutes(m map[string]domain.Route) map[string]domain.Route {
	r := map[string]domain.Route{}
	for k, v := range m {
		r[k] = v
	}
	return r
}
func copyDevices(m map[string]domain.Device) map[string]domain.Device {
	r := map[string]domain.Device{}
	for k, v := range m {
		r[k] = v
	}
	return r
}
func copySensors(m map[string]domain.Sensor) map[string]domain.Sensor {
	r := map[string]domain.Sensor{}
	for k, v := range m {
		r[k] = v
	}
	return r
}

type view struct{ s *Snapshot }

func (v view) Topology(id domain.ID) (*domain.Topology, error) {
	t, ok := v.s.Topologies[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return &t, nil
}
func (v view) Topologies() []domain.Topology {
	r := []domain.Topology{}
	for _, t := range v.s.Topologies {
		r = append(r, t)
	}
	sort.Slice(r, func(i, j int) bool { return r[i].UpdatedAt.After(r[j].UpdatedAt) })
	return r
}
func (v view) SensorReadings(key string) []domain.Reading {
	r := []domain.Reading{}
	for _, item := range v.s.Readings {
		if key == "" || item.SensorKey == key {
			r = append(r, item)
		}
	}
	sort.Slice(r, func(i, j int) bool { return r[i].CollectedAt.Before(r[j].CollectedAt) })
	return r
}
func (v view) Anomalies() []domain.Anomaly {
	r := []domain.Anomaly{}
	for _, a := range v.s.Anomalies {
		r = append(r, a)
	}
	return r
}
func (v view) Anomaly(id domain.ID) (*domain.Anomaly, error) {
	a, ok := v.s.Anomalies[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return &a, nil
}
func (v view) Plans() []domain.Plan {
	r := []domain.Plan{}
	for _, p := range v.s.Plans {
		r = append(r, p)
	}
	return r
}
func (v view) Plan(id domain.ID) (*domain.Plan, error) {
	p, ok := v.s.Plans[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return &p, nil
}
func (v view) ExecutionByPlan(id domain.ID) (*domain.Execution, error) {
	for _, e := range v.s.Executions {
		if e.PlanID == id {
			return &e, nil
		}
	}
	return nil, domain.ErrNotFound
}
func (v view) Audits(id domain.ID, limit int) []domain.AuditEvent {
	r := []domain.AuditEvent{}
	for i := len(v.s.Audits) - 1; i >= 0 && len(r) < limit; i-- {
		if id.Empty() || v.s.Audits[i].EntityID == id {
			r = append(r, v.s.Audits[i])
		}
	}
	return r
}
func (v view) Idempotency(scope, key string) (IdempotencyRecord, bool) {
	x, ok := v.s.Idempotency[scope+"\x00"+key]
	return x, ok
}

type tx struct{ view }

func (t tx) PutTopology(x domain.Topology)      { t.s.Topologies[x.ID] = x }
func (t tx) PutReading(x domain.Reading)        { t.s.Readings[x.SensorKey+"\x00"+x.Sequence] = x }
func (t tx) PutAnomaly(x domain.Anomaly)        { t.s.Anomalies[x.ID] = x }
func (t tx) PutPlan(x domain.Plan)              { t.s.Plans[x.ID] = x }
func (t tx) PutExecution(x domain.Execution)    { t.s.Executions[x.ID] = x }
func (t tx) AppendAudit(x domain.AuditEvent)    { t.s.Audits = append(t.s.Audits, x) }
func (t tx) PutIdempotency(x IdempotencyRecord) { t.s.Idempotency[x.Scope+"\x00"+x.Key] = x }
