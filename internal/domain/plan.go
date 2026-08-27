package domain

import (
	"strings"
	"time"
)

type Risk string

const (
	RiskLow    Risk = "低"
	RiskMedium Risk = "中"
	RiskHigh   Risk = "高"
)

func (r Risk) RequiredApprovals() int {
	if r == RiskLow {
		return 1
	}
	return 2
}
func (r Risk) Valid() bool { return r == RiskLow || r == RiskMedium || r == RiskHigh }

type Action struct {
	Key         string        `json:"key"`
	DeviceKey   string        `json:"device_key"`
	Target      DeviceState   `json:"target"`
	Compensate  DeviceState   `json:"compensate"`
	DependsOn   []string      `json:"depends_on,omitempty"`
	MaxAttempts int           `json:"max_attempts"`
	Timeout     time.Duration `json:"timeout"`
}

func (a Action) Validate(topology Topology) error {
	if a.Key == "" {
		return Invalid("动作标识", "不能为空")
	}
	device, ok := topology.Devices[a.DeviceKey]
	if !ok {
		return Invalid("动作设施", "不存在")
	}
	if !device.Supports(a.Target) || !device.Supports(a.Compensate) {
		return Invalid("动作状态", "设施不支持目标或补偿状态")
	}
	if a.MaxAttempts < 1 || a.MaxAttempts > 5 {
		return Invalid("尝试次数", "需在 1 到 5 之间")
	}
	if a.Timeout < time.Second || a.Timeout > 10*time.Minute {
		return Invalid("动作超时", "需在 1 秒到 10 分钟之间")
	}
	return nil
}

type PlanStatus string

const (
	PlanDraft        PlanStatus = "草稿"
	PlanReview       PlanStatus = "待审批"
	PlanApproved     PlanStatus = "已批准"
	PlanRejected     PlanStatus = "已拒绝"
	PlanRunning      PlanStatus = "执行中"
	PlanCompleted    PlanStatus = "已完成"
	PlanCompensating PlanStatus = "补偿中"
	PlanRolledBack   PlanStatus = "已回退"
	PlanFailed       PlanStatus = "已失败"
)

type Decision struct {
	Reviewer  string    `json:"reviewer"`
	Approved  bool      `json:"approved"`
	Comment   string    `json:"comment"`
	CreatedAt time.Time `json:"created_at"`
}
type Plan struct {
	ID         ID         `json:"id"`
	AnomalyID  ID         `json:"anomaly_id"`
	TopologyID ID         `json:"topology_id"`
	Name       string     `json:"name"`
	Risk       Risk       `json:"risk"`
	Status     PlanStatus `json:"status"`
	Creator    string     `json:"creator"`
	Actions    []Action   `json:"actions"`
	Decisions  []Decision `json:"decisions"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

func NewPlan(id, anomalyID, topologyID ID, name string, risk Risk, creator string, now time.Time) (*Plan, error) {
	p := &Plan{ID: id, AnomalyID: anomalyID, TopologyID: topologyID, Name: strings.TrimSpace(name), Risk: risk, Status: PlanDraft, Creator: strings.TrimSpace(creator), CreatedAt: now.UTC(), UpdatedAt: now.UTC()}
	if p.ID.Empty() || p.AnomalyID.Empty() || len([]rune(p.Name)) < 2 || !risk.Valid() || p.Creator == "" {
		return nil, Invalid("联控计划", "字段不完整")
	}
	return p, nil
}
func (p *Plan) AddAction(action Action, topology Topology, now time.Time) error {
	if p.Status != PlanDraft {
		return ErrConflict
	}
	if err := action.Validate(topology); err != nil {
		return err
	}
	for _, item := range p.Actions {
		if item.Key == action.Key {
			return ErrConflict
		}
	}
	p.Actions = append(p.Actions, action)
	p.UpdatedAt = now.UTC()
	return nil
}
func (p *Plan) Submit(now time.Time) error {
	if p.Status != PlanDraft || len(p.Actions) == 0 {
		return ErrConflict
	}
	p.Status = PlanReview
	p.UpdatedAt = now.UTC()
	return nil
}
func (p *Plan) Decide(actor string, approved bool, comment string, now time.Time) error {
	if p.Status != PlanReview {
		return ErrConflict
	}
	if actor == p.Creator {
		return ErrForbidden
	}
	for _, d := range p.Decisions {
		if d.Reviewer == actor {
			return ErrConflict
		}
	}
	if !approved && len([]rune(comment)) < 3 {
		return Invalid("拒绝意见", "至少 3 个字符")
	}
	p.Decisions = append(p.Decisions, Decision{Reviewer: actor, Approved: approved, Comment: comment, CreatedAt: now.UTC()})
	if !approved {
		p.Status = PlanRejected
	} else {
		count := 0
		for _, d := range p.Decisions {
			if d.Approved {
				count++
			}
		}
		if count >= p.Risk.RequiredApprovals() {
			p.Status = PlanApproved
		}
	}
	p.UpdatedAt = now.UTC()
	return nil
}
