package domain

import "time"

type AnomalyStatus string

const (
	AnomalyWatching    AnomalyStatus = "观察中"
	AnomalyConfirmed   AnomalyStatus = "已确认"
	AnomalyControlling AnomalyStatus = "联控中"
	AnomalyVerifying   AnomalyStatus = "待验证"
	AnomalyRecovered   AnomalyStatus = "已恢复"
	AnomalyManual      AnomalyStatus = "人工接管"
)

type Anomaly struct {
	ID            ID            `json:"id"`
	SensorKey     string        `json:"sensor_key"`
	Metric        Metric        `json:"metric"`
	TopologyID    ID            `json:"topology_id"`
	Status        AnomalyStatus `json:"status"`
	PeakValue     float64       `json:"peak_value"`
	AffectedNodes []string      `json:"affected_nodes"`
	OpenedAt      time.Time     `json:"opened_at"`
	UpdatedAt     time.Time     `json:"updated_at"`
	VerifiedBy    string        `json:"verified_by,omitempty"`
	RecoveredAt   *time.Time    `json:"recovered_at,omitempty"`
}

func NewAnomaly(id ID, sensor Sensor, topology Topology, value float64, affected []string, now time.Time) *Anomaly {
	return &Anomaly{ID: id, SensorKey: sensor.Key, Metric: sensor.Metric, TopologyID: topology.ID, Status: AnomalyConfirmed, PeakValue: value, AffectedNodes: append([]string(nil), affected...), OpenedAt: now.UTC(), UpdatedAt: now.UTC()}
}
func (a *Anomaly) BeginControl(now time.Time) error {
	if a.Status != AnomalyConfirmed {
		return ErrConflict
	}
	a.Status = AnomalyControlling
	a.UpdatedAt = now.UTC()
	return nil
}
func (a *Anomaly) BeginVerification(now time.Time) error {
	if a.Status != AnomalyControlling {
		return ErrConflict
	}
	a.Status = AnomalyVerifying
	a.UpdatedAt = now.UTC()
	return nil
}
func (a *Anomaly) Recover(actor string, now time.Time) error {
	if a.Status != AnomalyVerifying {
		return ErrConflict
	}
	if actor == "" {
		return Invalid("验证人", "不能为空")
	}
	a.Status = AnomalyRecovered
	a.VerifiedBy = actor
	finished := now.UTC()
	a.RecoveredAt = &finished
	a.UpdatedAt = finished
	return nil
}
func (a *Anomaly) Manual(reason string, now time.Time) error {
	if a.Status == AnomalyRecovered {
		return ErrConflict
	}
	if len([]rune(reason)) < 3 {
		return Invalid("人工接管原因", "至少 3 个字符")
	}
	a.Status = AnomalyManual
	a.UpdatedAt = now.UTC()
	return nil
}
