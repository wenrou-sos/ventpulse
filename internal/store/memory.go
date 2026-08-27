package store

import (
	"context"
	"errors"
	"sync"
)

type Memory struct {
	mu     sync.RWMutex
	s      Snapshot
	closed bool
}

func NewMemory() *Memory { return &Memory{s: NewSnapshot()} }
func (m *Memory) Read(ctx context.Context, fn func(View) error) error {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.closed {
		return errors.New("仓储已关闭")
	}
	return fn(view{&m.s})
}
func (m *Memory) Update(ctx context.Context, fn func(Tx) error) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return errors.New("仓储已关闭")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	candidate := m.s.Clone()
	if err := fn(tx{view{&candidate}}); err != nil {
		return err
	}
	// 事务体执行期间上游可能已发出取消信号；此时不得提交候选快照，
	// 否则重试请求会观察到本应撤销的状态。两种仓储后端在此遵守相同语义。
	if err := ctx.Err(); err != nil {
		return err
	}
	candidate.Revision++
	m.s = candidate
	return nil
}
func (m *Memory) Ready() bool  { m.mu.RLock(); defer m.mu.RUnlock(); return !m.closed }
func (m *Memory) Close() error { m.mu.Lock(); defer m.mu.Unlock(); m.closed = true; return nil }
