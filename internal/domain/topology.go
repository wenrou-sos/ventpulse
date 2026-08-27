package domain

import (
	"strings"
	"time"
)

func NewTopology(id ID, name, owner string, now time.Time) (*Topology, error) {
	item := &Topology{ID: id, Name: strings.TrimSpace(name), Version: 1, Status: TopologyDraft, Owner: strings.TrimSpace(owner), Nodes: map[string]Node{}, Routes: map[string]Route{}, Devices: map[string]Device{}, Sensors: map[string]Sensor{}, CreatedAt: now.UTC(), UpdatedAt: now.UTC()}
	if item.ID.Empty() || len([]rune(item.Name)) < 2 || item.Owner == "" {
		return nil, Invalid("拓扑", "标识、名称和维护者不能为空")
	}
	return item, nil
}
func (t *Topology) ensureDraft(actor string) error {
	if t.Status != TopologyDraft {
		return ErrConflict
	}
	if actor != t.Owner {
		return ErrForbidden
	}
	return nil
}
func (t *Topology) AddNode(actor string, node Node, now time.Time) error {
	if err := t.ensureDraft(actor); err != nil {
		return err
	}
	if err := node.Validate(); err != nil {
		return err
	}
	if _, exists := t.Nodes[node.Key]; exists {
		return ErrConflict
	}
	t.Nodes[node.Key] = node
	t.UpdatedAt = now.UTC()
	return nil
}
func (t *Topology) AddRoute(actor string, route Route, now time.Time) error {
	if err := t.ensureDraft(actor); err != nil {
		return err
	}
	if err := route.Validate(); err != nil {
		return err
	}
	if _, ok := t.Nodes[route.From]; !ok {
		return Invalid("风路起点", "不存在")
	}
	if _, ok := t.Nodes[route.To]; !ok {
		return Invalid("风路终点", "不存在")
	}
	if _, exists := t.Routes[route.Key]; exists {
		return ErrConflict
	}
	t.Routes[route.Key] = route
	t.UpdatedAt = now.UTC()
	return nil
}
func (t *Topology) AddDevice(actor string, device Device, now time.Time) error {
	if err := t.ensureDraft(actor); err != nil {
		return err
	}
	if err := device.Validate(); err != nil {
		return err
	}
	if _, ok := t.Nodes[device.NodeKey]; !ok {
		return Invalid("设施节点", "不存在")
	}
	if _, exists := t.Devices[device.Key]; exists {
		return ErrConflict
	}
	device.Desired = device.Observed
	device.Revision = 1
	t.Devices[device.Key] = device
	if err := ValidateInterlocks(t.Devices); err != nil {
		delete(t.Devices, device.Key)
		return err
	}
	t.UpdatedAt = now.UTC()
	return nil
}
func (t *Topology) AddSensor(actor string, sensor Sensor, now time.Time) error {
	if err := t.ensureDraft(actor); err != nil {
		return err
	}
	if err := sensor.Validate(); err != nil {
		return err
	}
	if _, ok := t.Nodes[sensor.NodeKey]; !ok {
		return Invalid("传感器节点", "不存在")
	}
	if _, exists := t.Sensors[sensor.Key]; exists {
		return ErrConflict
	}
	t.Sensors[sensor.Key] = sensor
	t.UpdatedAt = now.UTC()
	return nil
}
func (t *Topology) Publish(actor string, now time.Time) error {
	if err := t.ensureDraft(actor); err != nil {
		return err
	}
	if err := t.ValidatePublished(); err != nil {
		return err
	}
	t.Status = TopologyPublished
	published := now.UTC()
	t.PublishedAt = &published
	t.UpdatedAt = published
	return nil
}
