package store

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sync"
	"ventpulse/internal/domain"
)

type JSONFile struct {
	mu     sync.RWMutex
	path   string
	s      Snapshot
	ready  bool
	closed bool
}

func OpenJSON(path string) (*JSONFile, error) {
	r := &JSONFile{path: path, s: NewSnapshot()}
	if err := r.load(); err != nil {
		return nil, err
	}
	r.ready = true
	return r, nil
}
func (r *JSONFile) load() error {
	f, err := os.Open(r.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()
	var s Snapshot
	d := json.NewDecoder(io.LimitReader(f, 64<<20))
	if err := d.Decode(&s); err != nil {
		return err
	}
	if s.SchemaVersion > CurrentSchemaVersion {
		return domain.ErrUnsupportedSchema
	}
	if s.Topologies == nil {
		s.Topologies = map[domain.ID]domain.Topology{}
	}
	if s.Readings == nil {
		s.Readings = map[string]domain.Reading{}
	}
	if s.Anomalies == nil {
		s.Anomalies = map[domain.ID]domain.Anomaly{}
	}
	if s.Plans == nil {
		s.Plans = map[domain.ID]domain.Plan{}
	}
	if s.Executions == nil {
		s.Executions = map[domain.ID]domain.Execution{}
	}
	if s.Idempotency == nil {
		s.Idempotency = map[string]IdempotencyRecord{}
	}
	r.s = s
	return nil
}
func (r *JSONFile) Read(ctx context.Context, fn func(View) error) error {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.closed {
		return errors.New("仓储已关闭")
	}
	return fn(view{&r.s})
}
func (r *JSONFile) Update(ctx context.Context, fn func(Tx) error) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return errors.New("仓储已关闭")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	candidate := r.s.Clone()
	if err := fn(tx{view{&candidate}}); err != nil {
		return err
	}
	// 事务体执行期间上游可能已发出取消信号；此时不得持久化或提交候选快照，
	// 否则重试请求会观察到本应撤销的状态。两种仓储后端在此遵守相同语义。
	if err := ctx.Err(); err != nil {
		return err
	}
	candidate.Revision++
	if err := r.persist(candidate); err != nil {
		return err
	}
	r.s = candidate
	return nil
}
func (r *JSONFile) persist(s Snapshot) error {
	if err := os.MkdirAll(filepath.Dir(r.path), 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(r.path), "ventpulse-*.tmp")
	if err != nil {
		return err
	}
	name := f.Name()
	defer func() { f.Close(); os.Remove(name) }()
	e := json.NewEncoder(f)
	e.SetIndent("", "  ")
	if err := e.Encode(s); err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Remove(r.path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return os.Rename(name, r.path)
}
func (r *JSONFile) Ready() bool { r.mu.RLock(); defer r.mu.RUnlock(); return r.ready && !r.closed }
func (r *JSONFile) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.closed = true
	r.ready = false
	return nil
}
