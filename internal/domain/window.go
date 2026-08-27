package domain

import "sort"

func EvaluateWindow(sensor Sensor, readings []Reading, hasOpen bool) (open, recover bool) {
	filtered := append([]Reading(nil), readings...)
	sort.Slice(filtered, func(i, j int) bool { return filtered[i].CollectedAt.Before(filtered[j].CollectedAt) })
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
