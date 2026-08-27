package application

import (
	"context"
	"strings"
	"time"
	"ventpulse/internal/clock"
	"ventpulse/internal/domain"
	"ventpulse/internal/store"
)

type Service struct {
	repo  store.Repository
	clock clock.Clock
}

func New(repo store.Repository, c clock.Clock) *Service { return &Service{repo: repo, clock: c} }
func (s *Service) Ready() bool                          { return s.repo.Ready() }

type CreateTopologyInput struct {
	Name string `json:"name"`
}
type NodeInput struct {
	Key  string          `json:"key"`
	Name string          `json:"name"`
	Kind domain.NodeKind `json:"kind"`
}
type RouteInput struct {
	Key        string  `json:"key"`
	From       string  `json:"from"`
	To         string  `json:"to"`
	Enabled    bool    `json:"enabled"`
	DesignFlow float64 `json:"design_flow"`
}
type DeviceInput struct {
	Key            string             `json:"key"`
	Name           string             `json:"name"`
	NodeKey        string             `json:"node_key"`
	Kind           domain.DeviceKind  `json:"kind"`
	InterlockGroup string             `json:"interlock_group"`
	Observed       domain.DeviceState `json:"observed"`
}
type SensorInput struct {
	Key     string                 `json:"key"`
	Name    string                 `json:"name"`
	NodeKey string                 `json:"node_key"`
	Metric  domain.Metric          `json:"metric"`
	Policy  domain.ThresholdPolicy `json:"policy"`
}

func (s *Service) CreateTopology(ctx context.Context, actor string, in CreateTopologyInput) (*domain.Topology, error) {
	now := s.clock.Now()
	t, err := domain.NewTopology(domain.NewID("topology", now), strings.TrimSpace(in.Name), actor, now)
	if err != nil {
		return nil, err
	}
	err = s.repo.Update(ctx, func(tx store.Tx) error {
		tx.PutTopology(*t)
		tx.AppendAudit(domain.NewAudit(domain.NewID("audit", now), "拓扑", t.ID, actor, "创建拓扑", nil, now))
		return nil
	})
	return t, err
}
func (s *Service) mutateTopology(ctx context.Context, actor string, id domain.ID, action string, change func(*domain.Topology) error) (*domain.Topology, error) {
	now := s.clock.Now()
	var result *domain.Topology
	err := s.repo.Update(ctx, func(tx store.Tx) error {
		t, err := tx.Topology(id)
		if err != nil {
			return err
		}
		if err := change(t); err != nil {
			return err
		}
		tx.PutTopology(*t)
		tx.AppendAudit(domain.NewAudit(domain.NewID("audit", now), "拓扑", id, actor, action, nil, now))
		result = t
		return nil
	})
	return result, err
}
func (s *Service) AddNode(ctx context.Context, actor string, id domain.ID, in NodeInput) (*domain.Topology, error) {
	return s.mutateTopology(ctx, actor, id, "添加拓扑节点", func(t *domain.Topology) error {
		return t.AddNode(actor, domain.Node{Key: in.Key, Name: in.Name, Kind: in.Kind}, s.clock.Now())
	})
}
func (s *Service) AddRoute(ctx context.Context, actor string, id domain.ID, in RouteInput) (*domain.Topology, error) {
	return s.mutateTopology(ctx, actor, id, "添加风路", func(t *domain.Topology) error {
		return t.AddRoute(actor, domain.Route{Key: in.Key, From: in.From, To: in.To, Enabled: in.Enabled, DesignFlow: in.DesignFlow}, s.clock.Now())
	})
}
func (s *Service) AddDevice(ctx context.Context, actor string, id domain.ID, in DeviceInput) (*domain.Topology, error) {
	return s.mutateTopology(ctx, actor, id, "添加通风设施", func(t *domain.Topology) error {
		return t.AddDevice(actor, domain.Device{Key: in.Key, Name: in.Name, NodeKey: in.NodeKey, Kind: in.Kind, InterlockGroup: in.InterlockGroup, Observed: in.Observed}, s.clock.Now())
	})
}
func (s *Service) AddSensor(ctx context.Context, actor string, id domain.ID, in SensorInput) (*domain.Topology, error) {
	return s.mutateTopology(ctx, actor, id, "添加传感器", func(t *domain.Topology) error {
		return t.AddSensor(actor, domain.Sensor{Key: in.Key, Name: in.Name, NodeKey: in.NodeKey, Metric: in.Metric, Policy: in.Policy}, s.clock.Now())
	})
}
func (s *Service) PublishTopology(ctx context.Context, actor string, id domain.ID) (*domain.Topology, error) {
	return s.mutateTopology(ctx, actor, id, "发布通风拓扑", func(t *domain.Topology) error { return t.Publish(actor, s.clock.Now()) })
}

type ReadingInput struct {
	SensorKey   string    `json:"sensor_key"`
	Sequence    string    `json:"sequence"`
	Value       float64   `json:"value"`
	CollectedAt time.Time `json:"collected_at"`
}

func (s *Service) Ingest(ctx context.Context, in ReadingInput) (*domain.Anomaly, error) {
	now := s.clock.Now()
	reading := domain.Reading{SensorKey: in.SensorKey, Sequence: in.Sequence, Value: in.Value, CollectedAt: in.CollectedAt, ReceivedAt: now}
	var result *domain.Anomaly
	err := s.repo.Update(ctx, func(tx store.Tx) error {
		if _, ok := tx.Idempotency("读数", in.SensorKey+"/"+in.Sequence); ok {
			return nil
		}
		topologies := tx.Topologies()
		if len(topologies) == 0 {
			return domain.ErrNotFound
		}
		topology := topologies[0]
		sensor, ok := topology.Sensors[in.SensorKey]
		if !ok {
			return domain.ErrNotFound
		}
		if err := reading.Validate(now); err != nil {
			return err
		}
		if err := domain.ValidateMetricValue(sensor.Metric, reading.Value); err != nil {
			return err
		}
		tx.PutReading(reading)
		tx.PutIdempotency(store.IdempotencyRecord{Scope: "读数", Key: in.SensorKey + "/" + in.Sequence, Fingerprint: in.Sequence, EntityID: domain.ID(in.SensorKey)})
		readings := tx.SensorReadings(in.SensorKey)
		opened, _ := domain.EvaluateWindow(sensor, readings, false)
		if opened {
			anomaly := domain.NewAnomaly(domain.NewID("anomaly", now), sensor, topology, reading.Value, topology.AffectedNodes(sensor.NodeKey), now)
			tx.PutAnomaly(*anomaly)
			result = anomaly
			tx.AppendAudit(domain.NewAudit(domain.NewID("audit", now), "异常", anomaly.ID, "传感器", "确认通风异常", map[string]string{"传感器": sensor.Key}, now))
		}
		return nil
	})
	return result, err
}
