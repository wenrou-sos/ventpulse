package domain

import (
	"testing"
	"time"
)

func TestEvaluateWindowWaitsForRequiredSamples(t *testing.T) {
	sensor := Sensor{
		Key:    "methane-face",
		Metric: MetricMethane,
		Policy: ThresholdPolicy{
			OpenAbove: 1, RecoverBelow: 0.7,
			OpenSamples: 3, RecoverSamples: 2,
		},
	}
	readings := []Reading{{SensorKey: sensor.Key, Sequence: "1", Value: 1.2, CollectedAt: time.Now().UTC()}}

	open, recover := EvaluateWindow(sensor, readings, false)
	if open || recover {
		t.Fatalf("样本不足时不应改变窗口状态：open=%v recover=%v", open, recover)
	}
	open, recover = EvaluateWindow(sensor, readings, true)
	if open || recover {
		t.Fatalf("恢复样本不足时不应改变窗口状态：open=%v recover=%v", open, recover)
	}
}
