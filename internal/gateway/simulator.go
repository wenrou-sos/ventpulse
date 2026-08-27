package gateway

import (
	"context"
	"fmt"
	"time"
	"ventpulse/internal/domain"
)

type Result struct{ Output string }
type Gateway interface {
	Apply(context.Context, domain.Device, domain.DeviceState, int) (Result, error)
}
type Simulator struct{}

func (Simulator) Apply(ctx context.Context, device domain.Device, state domain.DeviceState, attempt int) (Result, error) {
	select {
	case <-ctx.Done():
		return Result{}, ctx.Err()
	case <-time.After(40 * time.Millisecond):
	}
	return Result{Output: fmt.Sprintf("模拟设施 %s 已切换为%s", device.Name, state)}, nil
}

func (Simulator) Validate(device domain.Device, state domain.DeviceState) error {
	if !device.Supports(state) {
		return fmt.Errorf("设施 %s 不支持状态 %s", device.Key, state)
	}
	return nil
}

func (Simulator) Describe(device domain.Device) string {
	return fmt.Sprintf("%s（%s），当前观测：%s，期望：%s", device.Name, device.Kind, device.Observed, device.Desired)
}
