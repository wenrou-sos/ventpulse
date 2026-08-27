package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"ventpulse/internal/domain"
)

func TestCanceledUpdatesDoNotCommit(t *testing.T) {
	tests := []struct {
		name string
		open func(*testing.T) Repository
	}{
		{name: "memory", open: func(t *testing.T) Repository { return NewMemory() }},
		{name: "json", open: func(t *testing.T) Repository {
			repo, err := OpenJSON(filepath.Join(t.TempDir(), "state.json"))
			if err != nil {
				t.Fatal(err)
			}
			return repo
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := tt.open(t)
			defer repo.Close()

			ctx, cancel := context.WithCancel(context.Background())
			err := repo.Update(ctx, func(tx Tx) error {
				tx.PutTopology(domain.Topology{ID: "topology_canceled", Name: "取消写入"})
				cancel()
				return nil
			})
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("取消事务返回错误 = %v，期望 context.Canceled", err)
			}

			err = repo.Read(context.Background(), func(view View) error {
				_, err := view.Topology("topology_canceled")
				return err
			})
			if !errors.Is(err, domain.ErrNotFound) {
				t.Fatalf("已取消事务仍持久化了拓扑：%v", err)
			}
		})
	}
}
