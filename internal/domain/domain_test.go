package domain

import (
	"testing"
	"time"
)

func testTopology(t *testing.T) *Topology {
	t.Helper()
	now := time.Date(2026, 8, 27, 8, 0, 0, 0, time.UTC)
	item, err := NewTopology("topology_test", "北翼拓扑", "调度员", now)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []Node{{"intake", "进风井", NodeIntake}, {"face", "一号工作面", NodeWorkface}, {"return", "回风井", NodeReturn}} {
		if err := item.AddNode("调度员", n, now); err != nil {
			t.Fatal(err)
		}
	}
	if err := item.AddRoute("调度员", Route{"r1", "intake", "face", true, 12}, now); err != nil {
		t.Fatal(err)
	}
	return item
}
func TestTopologyPublishRequiresPath(t *testing.T) {
	item := testTopology(t)
	if err := item.Publish("调度员", item.CreatedAt); err != nil {
		t.Fatal(err)
	}
	if item.Status != TopologyPublished {
		t.Fatalf("状态为 %s", item.Status)
	}
}
func TestInterlockRejectsTwoOpenDoors(t *testing.T) {
	devices := map[string]Device{"a": {Key: "a", NodeKey: "n", Kind: DeviceDoor, Observed: StateOpen, InterlockGroup: "g"}, "b": {Key: "b", NodeKey: "n", Kind: DeviceDoor, Observed: StateOpen, InterlockGroup: "g"}}
	if err := ValidateInterlocks(devices); err == nil {
		t.Fatal("应拒绝互锁组同时打开")
	}
}
func TestEvaluateWindowNeedsConsecutiveSamples(t *testing.T) {
	sensor := Sensor{Key: "methane", NodeKey: "face", Metric: MetricMethane, Policy: ThresholdPolicy{OpenAbove: 1, RecoverBelow: .7, OpenSamples: 2, RecoverSamples: 2}}
	now := time.Now().UTC()
	readings := []Reading{{SensorKey: "methane", Sequence: "1", Value: 1.2, CollectedAt: now}, {SensorKey: "methane", Sequence: "2", Value: .8, CollectedAt: now.Add(time.Second)}}
	open, _ := EvaluateWindow(sensor, readings, false)
	if open {
		t.Fatal("非连续超限不应确认异常")
	}
	readings[1].Value = 1.3
	open, _ = EvaluateWindow(sensor, readings, false)
	if !open {
		t.Fatal("连续超限应确认异常")
	}
}
