package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"ventpulse/internal/clock"
	"ventpulse/internal/domain"
	"ventpulse/internal/gateway"
	"ventpulse/internal/store"
)

type failingActionGateway struct {
	err error
}

func (g failingActionGateway) Apply(context.Context, domain.Device, domain.DeviceState, int) (gateway.Result, error) {
	return gateway.Result{Output: "device rejected command"}, g.err
}

func TestApplyActionPropagatesGatewayFailureAfterRecordingState(t *testing.T) {
	now := time.Date(2026, 8, 27, 9, 30, 0, 0, time.UTC)
	repo := store.NewMemory()
	defer repo.Close()

	execution := domain.Execution{
		ID:         "execution-propagation",
		PlanID:     "plan-propagation",
		LeaseOwner: "worker-a",
		LeaseUntil: now.Add(time.Minute),
		CreatedAt:  now,
		UpdatedAt:  now,
		Runs: map[string]*domain.ActionRun{
			"open-door": {ActionKey: "open-door", Status: domain.ActionReady},
		},
	}
	if err := repo.Update(context.Background(), func(tx store.Tx) error {
		tx.PutExecution(execution)
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	gatewayErr := errors.New("facility gateway unavailable")
	service := New(repo, &clock.Fixed{Value: now})
	result, err := service.ApplyAction(
		context.Background(),
		"worker-a",
		"plan-propagation",
		"open-door",
		domain.Device{Key: "door-a", Kind: domain.DeviceDoor, Observed: domain.StateClosed},
		domain.StateOpen,
		failingActionGateway{err: gatewayErr},
	)
	if !errors.Is(err, gatewayErr) {
		t.Fatalf("ApplyAction error = %v, want original gateway error", err)
	}
	if result == nil || result.Runs["open-door"].Status != domain.ActionFailed {
		t.Fatalf("returned execution did not record failure: %#v", result)
	}

	if err := repo.Read(context.Background(), func(view store.View) error {
		stored, err := view.ExecutionByPlan("plan-propagation")
		if err != nil {
			return err
		}
		run := stored.Runs["open-door"]
		if run.Status != domain.ActionFailed || run.Error != gatewayErr.Error() {
			t.Fatalf("stored run = status %q error %q, want failed state and gateway detail", run.Status, run.Error)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
