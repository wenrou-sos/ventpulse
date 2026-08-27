package domain

import "time"

type ActionStatus string

const (
	ActionWaiting     ActionStatus = "等待"
	ActionReady       ActionStatus = "可执行"
	ActionRunning     ActionStatus = "执行中"
	ActionSucceeded   ActionStatus = "已成功"
	ActionRetry       ActionStatus = "重试等待"
	ActionFailed      ActionStatus = "已失败"
	ActionCompensated ActionStatus = "已补偿"
)

type ActionRun struct {
	ActionKey  string       `json:"action_key"`
	DependsOn  []string     `json:"depends_on,omitempty"`
	Status     ActionStatus `json:"status"`
	Attempt    int          `json:"attempt"`
	Output     string       `json:"output,omitempty"`
	Error      string       `json:"error,omitempty"`
	StartedAt  *time.Time   `json:"started_at,omitempty"`
	FinishedAt *time.Time   `json:"finished_at,omitempty"`
}
type Execution struct {
	ID         ID                    `json:"id"`
	PlanID     ID                    `json:"plan_id"`
	Runs       map[string]*ActionRun `json:"runs"`
	LeaseOwner string                `json:"lease_owner"`
	LeaseUntil time.Time             `json:"lease_until"`
	CreatedAt  time.Time             `json:"created_at"`
	UpdatedAt  time.Time             `json:"updated_at"`
}

func NewExecution(id ID, plan Plan, now time.Time) *Execution {
	runs := map[string]*ActionRun{}
	for _, action := range plan.Actions {
		status := ActionWaiting
		if len(action.DependsOn) == 0 {
			status = ActionReady
		}
		runs[action.Key] = &ActionRun{ActionKey: action.Key, DependsOn: append([]string(nil), action.DependsOn...), Status: status}
	}
	return &Execution{ID: id, PlanID: plan.ID, Runs: runs, CreatedAt: now.UTC(), UpdatedAt: now.UTC()}
}

func (e Execution) Clone() Execution {
	runs := make(map[string]*ActionRun, len(e.Runs))
	for key, run := range e.Runs {
		runs[key] = cloneActionRun(run)
	}
	e.Runs = runs
	return e
}

// cloneActionRun returns a deep copy of run so that mutations performed within a
// transaction candidate never leak back into the committed snapshot when the
// transaction is rolled back. Runs are nested under Execution, and their fields
// (status, attempt, error, timestamps, dependencies) are mutated in place by
// the execution lifecycle, so sharing the pointed-to struct across snapshots
// breaks transaction isolation.
func cloneActionRun(run *ActionRun) *ActionRun {
	if run == nil {
		return nil
	}
	cp := *run
	if len(run.DependsOn) > 0 {
		cp.DependsOn = append([]string(nil), run.DependsOn...)
	}
	if run.StartedAt != nil {
		started := *run.StartedAt
		cp.StartedAt = &started
	}
	if run.FinishedAt != nil {
		finished := *run.FinishedAt
		cp.FinishedAt = &finished
	}
	return &cp
}

func (e *Execution) Claim(owner string, duration time.Duration, now time.Time) error {
	if e.LeaseOwner != "" && e.LeaseOwner != owner && e.LeaseUntil.After(now) {
		return ErrConflict
	}
	e.LeaseOwner = owner
	e.LeaseUntil = now.Add(duration).UTC()
	e.UpdatedAt = now.UTC()
	return nil
}
func (e *Execution) CheckLease(owner string, now time.Time) error {
	if e.LeaseOwner != owner || !e.LeaseUntil.After(now) {
		return ErrLeaseLost
	}
	return nil
}
func (e *Execution) Start(key, owner string, now time.Time) error {
	if err := e.CheckLease(owner, now); err != nil {
		return err
	}
	run, ok := e.Runs[key]
	if !ok {
		return ErrNotFound
	}
	if run.Status != ActionReady && run.Status != ActionRetry {
		return ErrConflict
	}
	run.Status = ActionRunning
	run.Attempt++
	started := now.UTC()
	run.StartedAt = &started
	e.UpdatedAt = started
	return nil
}
func (e *Execution) Complete(action Action, owner, output string, runErr error, now time.Time) error {
	if err := e.CheckLease(owner, now); err != nil {
		return err
	}
	run := e.Runs[action.Key]
	if run == nil || run.Status != ActionRunning {
		return ErrConflict
	}
	if runErr == nil {
		run.Status = ActionSucceeded
		run.Output = output
		finished := now.UTC()
		run.FinishedAt = &finished
	} else if run.Attempt < action.MaxAttempts {
		run.Status = ActionRetry
		run.Error = runErr.Error()
	} else {
		run.Status = ActionFailed
		run.Error = runErr.Error()
	}
	e.Refresh(action.Key, now)
	e.UpdatedAt = now.UTC()
	return nil
}
func (e *Execution) Refresh(completed string, now time.Time) {
	if completed != "" && e.Runs[completed].Status != ActionSucceeded {
		return
	}
	for _, run := range e.Runs {
		if run.Status != ActionWaiting {
			continue
		}
		ready := true
		blocked := false
		for _, dependency := range run.DependsOn {
			status, ok := e.Runs[dependency]
			if !ok || status.Status == ActionFailed {
				blocked = true
				break
			}
			if status.Status != ActionSucceeded && status.Status != ActionCompensated {
				ready = false
			}
		}
		if blocked {
			run.Status = ActionFailed
			run.Error = "依赖动作失败"
		} else if ready {
			run.Status = ActionReady
		}
	}
	e.UpdatedAt = now.UTC()
}
func (e *Execution) AllSucceeded() bool {
	for _, run := range e.Runs {
		if run.Status != ActionSucceeded {
			return false
		}
	}
	return true
}
