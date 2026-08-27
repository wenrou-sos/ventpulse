package domain

import "strings"

type DeviceKind string

const (
	DeviceMainFan  DeviceKind = "主扇"
	DeviceLocalFan DeviceKind = "局扇"
	DeviceDoor     DeviceKind = "风门"
)

type DeviceState string

const (
	StateStopped DeviceState = "停止"
	StateLow     DeviceState = "低速"
	StateHigh    DeviceState = "高速"
	StateOpen    DeviceState = "打开"
	StateClosed  DeviceState = "关闭"
	StateUnknown DeviceState = "未知"
)

type Device struct {
	Key            string      `json:"key"`
	Name           string      `json:"name"`
	NodeKey        string      `json:"node_key"`
	Kind           DeviceKind  `json:"kind"`
	InterlockGroup string      `json:"interlock_group,omitempty"`
	Observed       DeviceState `json:"observed"`
	Desired        DeviceState `json:"desired"`
	Revision       uint64      `json:"revision"`
}

func (d Device) Validate() error {
	if len(strings.TrimSpace(d.Key)) < 2 || len(d.Key) > 40 {
		return Invalid("设施标识", "长度需在 2 到 40 个字符之间")
	}
	if d.NodeKey == "" {
		return Invalid("设施节点", "不能为空")
	}
	switch d.Kind {
	case DeviceMainFan, DeviceLocalFan:
		if d.Observed != StateStopped && d.Observed != StateLow && d.Observed != StateHigh && d.Observed != StateUnknown {
			return Invalid("风机状态", "不合法")
		}
	case DeviceDoor:
		if d.Observed != StateOpen && d.Observed != StateClosed && d.Observed != StateUnknown {
			return Invalid("风门状态", "不合法")
		}
	default:
		return Invalid("设施类型", "不受支持")
	}
	return nil
}
func (d Device) Supports(state DeviceState) bool {
	if d.Kind == DeviceDoor {
		return state == StateOpen || state == StateClosed
	}
	return state == StateStopped || state == StateLow || state == StateHigh
}
func ValidateInterlocks(devices map[string]Device) error {
	groups := map[string]int{}
	for _, device := range devices {
		if device.Kind != DeviceDoor || device.InterlockGroup == "" {
			continue
		}
		if device.Observed == StateOpen {
			groups[device.InterlockGroup]++
			if groups[device.InterlockGroup] > 1 {
				return Invalid("风门互锁", "同组风门不能同时打开")
			}
		}
	}
	return nil
}
