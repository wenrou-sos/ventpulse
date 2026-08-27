package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"ventpulse/internal/domain"
)

func TestFailedTransactionsDoNotPolluteExecutionState(t *testing.T) {
	rejected := errors.New("reject transaction")
	tests := []struct {
		name string
		open func(*testing.T) Repository
	}{
		{name: "memory", open: func(*testing.T) Repository { return NewMemory() }},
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

			execution := domain.Execution{
				ID: "execution-rollback", PlanID: "plan-rollback",
				Runs: map[string]*domain.ActionRun{
					"open-gate": {ActionKey: "open-gate", DependsOn: []string{"stop-fan"}, Status: domain.ActionWaiting},
				},
				CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
			}
			if err := repo.Update(context.Background(), func(tx Tx) error {
				tx.PutExecution(execution)
				return nil
			}); err != nil {
				t.Fatal(err)
			}

			err := repo.Update(context.Background(), func(tx Tx) error {
				candidate, err := tx.ExecutionByPlan("plan-rollback")
				if err != nil {
					return err
				}
				candidate.Runs["open-gate"].Status = domain.ActionFailed
				candidate.Runs["open-gate"].DependsOn[0] = "unexpected-step"
				return rejected
			})
			if !errors.Is(err, rejected) {
				t.Fatalf("Update error = %v, want rejected transaction", err)
			}

			if err := repo.Read(context.Background(), func(view View) error {
				stored, err := view.ExecutionByPlan("plan-rollback")
				if err != nil {
					return err
				}
				run := stored.Runs["open-gate"]
				if run.Status != domain.ActionWaiting || run.DependsOn[0] != "stop-fan" {
					t.Fatalf("failed transaction polluted stored run: status=%s dependencies=%v", run.Status, run.DependsOn)
				}
				return nil
			}); err != nil {
				t.Fatal(err)
			}

			if err := repo.Update(context.Background(), func(tx Tx) error {
				candidate, err := tx.ExecutionByPlan("plan-rollback")
				if err != nil {
					return err
				}
				candidate.Runs["open-gate"].Status = domain.ActionSucceeded
				tx.PutExecution(*candidate)
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			if err := repo.Read(context.Background(), func(view View) error {
				stored, err := view.ExecutionByPlan("plan-rollback")
				if err != nil {
					return err
				}
				if stored.Runs["open-gate"].Status != domain.ActionSucceeded {
					t.Fatalf("successful transaction did not commit run status: %s", stored.Runs["open-gate"].Status)
				}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
		})
	}
}
