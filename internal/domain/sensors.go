package domain

import (
	"strings"
	"time"
)

type Metric string

const (
	MetricAirSpeed Metric = "风速"
	MetricPressure Metric = "风压"
	MetricMethane  Metric = "瓦斯浓度"
)

type Sensor struct {
	Key     string          `json:"key"`
	Name    string          `json:"name"`
	NodeKey string          `json:"node_key"`
	Metric  Metric          `json:"metric"`
	Policy  ThresholdPolicy `json:"policy"`
}
type ThresholdPolicy struct {
	OpenAbove      float64 `json:"open_above"`
	RecoverBelow   float64 `json:"recover_below"`
	OpenSamples    int     `json:"open_samples"`
	RecoverSamples int     `json:"recover_samples"`
}

func (p ThresholdPolicy) Window(readings []Reading, recovering bool) []Reading {
	needed := p.OpenSamples
	if recovering {
		needed = p.RecoverSamples
	}
	// 样本不足时返回已累积的全部读数，避免切片越界；是否据此判定由调用方负责。
	if needed > len(readings) {
		return append([]Reading(nil), readings...)
	}
	return readings[len(readings)-needed:]
}

func (s Sensor) Validate() error {
	if len(strings.TrimSpace(s.Key)) < 2 || s.NodeKey == "" {
		return Invalid("传感器", "标识和节点不能为空")
	}
	switch s.Metric {
	case MetricAirSpeed, MetricPressure, MetricMethane:
	default:
		return Invalid("指标类型", "不受支持")
	}
	if s.Policy.OpenSamples < 1 || s.Policy.OpenSamples > 20 || s.Policy.RecoverSamples < 1 || s.Policy.RecoverSamples > 20 {
		return Invalid("连续样本数", "需在 1 到 20 之间")
	}
	if s.Policy.RecoverBelow >= s.Policy.OpenAbove {
		return Invalid("滞回阈值", "恢复阈值必须低于异常阈值")
	}
	return nil
}

type Reading struct {
	SensorKey   string    `json:"sensor_key"`
	Sequence    string    `json:"sequence"`
	Value       float64   `json:"value"`
	CollectedAt time.Time `json:"collected_at"`
	ReceivedAt  time.Time `json:"received_at"`
}

func (r Reading) Validate(now time.Time) error {
	if r.SensorKey == "" || strings.TrimSpace(r.Sequence) == "" {
		return Invalid("读数标识", "传感器和序列号不能为空")
	}
	if r.CollectedAt.Before(now.Add(-10*time.Minute)) || r.CollectedAt.After(now.Add(30*time.Second)) {
		return Invalid("采集时间", "超出允许时间偏差")
	}
	return nil
}
func ValidateMetricValue(metric Metric, value float64) error {
	switch metric {
	case MetricAirSpeed:
		if value < 0 || value > 30 {
			return Invalid("风速", "超出 0 到 30 范围")
		}
	case MetricPressure:
		if value < -10000 || value > 10000 {
			return Invalid("风压", "超出允许范围")
		}
	case MetricMethane:
		if value < 0 || value > 10 {
			return Invalid("瓦斯浓度", "超出 0 到 10 范围")
		}
	}
	return nil
}
