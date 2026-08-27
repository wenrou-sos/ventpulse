package domain

import "sort"

func EvaluateWindow(sensor Sensor, readings []Reading, hasOpen bool) (open, recover bool) {
	filtered := append([]Reading(nil), readings...)
	sort.Slice(filtered, func(i, j int) bool { return filtered[i].CollectedAt.Before(filtered[j].CollectedAt) })
	needed := sensor.Policy.OpenSamples
	if hasOpen {
		needed = sensor.Policy.RecoverSamples
	}
	// 新传感器接入或进程重启后，首批准合法读数可能尚未达到策略要求的连续样本数。
	// 此时应继续等待所需样本累积，而不是凭不足的样本判定异常打开或恢复。
	if len(filtered) < needed {
		return false, false
	}
	if !hasOpen {
		for _, item := range sensor.Policy.Window(filtered, false) {
			if item.Value <= sensor.Policy.OpenAbove {
				return false, false
			}
		}
		return true, false
	}
	for _, item := range sensor.Policy.Window(filtered, true) {
		if item.Value >= sensor.Policy.RecoverBelow {
			return false, false
		}
	}
	return false, true
}
