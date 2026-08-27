package domain

import "sort"

func EvaluateWindow(sensor Sensor, readings []Reading, hasOpen bool) (open, recover bool) {
	filtered := append([]Reading(nil), readings...)
	sort.Slice(filtered, func(i, j int) bool { return filtered[i].CollectedAt.Before(filtered[j].CollectedAt) })
	if !hasOpen {
		needed := sensor.Policy.OpenSamples
		if len(filtered) < needed {
			return false, false
		}
		for _, item := range filtered[len(filtered)-needed:] {
			if item.Value <= sensor.Policy.OpenAbove {
				return false, false
			}
		}
		return true, false
	}
	needed := sensor.Policy.RecoverSamples
	if len(filtered) < needed {
		return false, false
	}
	for _, item := range filtered[len(filtered)-needed:] {
		if item.Value >= sensor.Policy.RecoverBelow {
			return false, false
		}
	}
	return false, true
}
