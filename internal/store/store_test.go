package store

import (
	"context"
	"path/filepath"
	"testing"
	"ventpulse/internal/domain"
)

func TestJSONRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	r, err := OpenJSON(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Update(context.Background(), func(tx Tx) error { tx.PutTopology(domain.Topology{ID: "topology", Name: "测试"}); return nil }); err != nil {
		t.Fatal(err)
	}
	_ = r.Close()
	r, err = OpenJSON(path)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Read(context.Background(), func(v View) error { _, err := v.Topology("topology"); return err }); err != nil {
		t.Fatal(err)
	}
}
