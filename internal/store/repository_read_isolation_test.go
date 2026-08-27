package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"ventpulse/internal/domain"
)

func TestRepositoryReadPreventsConcurrentCommit(t *testing.T) {
	t.Run("memory", func(t *testing.T) {
		assertReadPreventsCommit(t, NewMemory())
	})
	t.Run("json", func(t *testing.T) {
		repo, err := OpenJSON(filepath.Join(t.TempDir(), "state.json"))
		if err != nil {
			t.Fatal(err)
		}
		assertReadPreventsCommit(t, repo)
	})
}

func assertReadPreventsCommit(t *testing.T, repo Repository) {
	t.Helper()
	defer repo.Close()

	readEntered := make(chan struct{})
	releaseRead := make(chan struct{})
	readDone := make(chan error, 1)
	go func() {
		readDone <- repo.Read(context.Background(), func(View) error {
			close(readEntered)
			<-releaseRead
			return nil
		})
	}()
	<-readEntered

	writeDone := make(chan error, 1)
	go func() {
		writeDone <- repo.Update(context.Background(), func(tx Tx) error {
			tx.PutTopology(domain.Topology{ID: "topology-concurrent-write"})
			return nil
		})
	}()

	select {
	case err := <-writeDone:
		close(releaseRead)
		if readErr := <-readDone; readErr != nil {
			t.Fatalf("read failed: %v", readErr)
		}
		t.Fatalf("write completed while read transaction was active: %v", err)
	case <-time.After(100 * time.Millisecond):
	}

	close(releaseRead)
	if err := <-readDone; err != nil {
		t.Fatalf("read failed: %v", err)
	}
	if err := <-writeDone; err != nil {
		t.Fatalf("write failed after reader released: %v", err)
	}
}
