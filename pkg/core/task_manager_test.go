package core

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

// collectObserver records every event it receives
type collectObserver struct {
	events []TaskEvent
}

func (c *collectObserver) OnTaskEvent(e TaskEvent) {
	c.events = append(c.events, e)
}

func (c *collectObserver) states() []TaskState {
	states := make([]TaskState, 0, len(c.events))
	for _, e := range c.events {
		states = append(states, e.State)
	}
	return states
}

func okTask(description string) Task {
	return NewTask(description, func() error { return nil })
}

func failTask(description string, err error) Task {
	return NewTask(description, func() error { return err })
}

func skipTask(description string, skip bool) Task {
	return NewTaskWithSkip(description, func() error {
		return errors.New("should not execute")
	}, func() bool { return skip })
}

func TestExecuteTasks_SuccessSequence(t *testing.T) {
	tasks := NewTaskContainer()
	tasks.AddTask(okTask("first"))
	tasks.AddTask(okTask("second"))

	obs := &collectObserver{}
	if err := ExecuteTasks(tasks, obs); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	want := []TaskState{TaskRunning, TaskSucceeded, TaskRunning, TaskSucceeded}
	if !slices.Equal(obs.states(), want) {
		t.Errorf("expected states %v, got %v", want, obs.states())
	}

	for i, e := range obs.events {
		if e.Seq != i {
			t.Errorf("expected seq %d on event %d, got %d", i, i, e.Seq)
		}
	}

	if obs.events[1].Description != "first" {
		t.Errorf("expected first description, got %q", obs.events[1].Description)
	}

	if obs.events[1].Elapsed <= 0 {
		t.Error("expected a positive elapsed time on a succeeded task")
	}
}

func TestExecuteTasks_SkipSequence(t *testing.T) {
	tasks := NewTaskContainer()
	tasks.AddTask(okTask("runs"))
	tasks.AddTask(skipTask("skipped", true))
	tasks.AddTask(okTask("runs again"))

	obs := &collectObserver{}
	if err := ExecuteTasks(tasks, obs); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	want := []TaskState{
		TaskRunning, TaskSucceeded,
		TaskRunning, TaskSkipped,
		TaskRunning, TaskSucceeded,
	}
	if !slices.Equal(obs.states(), want) {
		t.Errorf("expected states %v, got %v", want, obs.states())
	}
}

func TestExecuteTasks_FailFast(t *testing.T) {
	boom := errors.New("boom")

	tasks := NewTaskContainer()
	tasks.AddTask(okTask("first"))
	tasks.AddTask(failTask("second", boom))
	tasks.AddTask(okTask("third"))

	obs := &collectObserver{}
	err := ExecuteTasks(tasks, obs)

	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	if !errors.Is(err, boom) {
		t.Errorf("expected the task error to be wrapped, got %v", err)
	}
	if !strings.Contains(err.Error(), "second") {
		t.Errorf("expected the task description in the error, got %v", err)
	}

	// the TaskError marker lets the CLI tell a task failure - already
	// reported inline by an observer - from any other error
	var taskErr *TaskError
	if !errors.As(err, &taskErr) {
		t.Fatalf("expected a *TaskError, got %T", err)
	}
	if taskErr.Description != "second" || !errors.Is(taskErr.Unwrap(), boom) {
		t.Errorf("task error = %+v", taskErr)
	}

	want := []TaskState{
		TaskRunning, TaskSucceeded,
		TaskRunning, TaskFailed,
	}
	if !slices.Equal(obs.states(), want) {
		t.Errorf("expected fail-fast states %v, got %v", want, obs.states())
	}

	failed := obs.events[3]
	if !errors.Is(failed.Err, boom) {
		t.Errorf("expected the failing error on the TaskFailed event, got %v", failed.Err)
	}
}

func TestExecuteTasks_MultipleObservers(t *testing.T) {
	tasks := NewTaskContainer()
	tasks.AddTask(okTask("first"))

	a := &collectObserver{}
	b := &collectObserver{}

	if err := ExecuteTasks(tasks, a, b); err != nil {
		t.Fatal(err)
	}

	if len(a.events) != 2 || len(b.events) != 2 {
		t.Errorf("expected both observers to receive both events, got %d and %d",
			len(a.events), len(b.events))
	}
}

func TestExecuteTasks_ObserverFunc(t *testing.T) {
	tasks := NewTaskContainer()
	tasks.AddTask(okTask("first"))

	received := make([]TaskEvent, 0)
	obs := ObserverFunc(func(e TaskEvent) {
		received = append(received, e)
	})

	if err := ExecuteTasks(tasks, obs); err != nil {
		t.Fatal(err)
	}

	if len(received) != 2 {
		t.Fatalf("expected 2 events, got %d", len(received))
	}
}

func TestExecuteTasks_NoObservers(t *testing.T) {
	tasks := NewTaskContainer()
	tasks.AddTask(okTask("first"))
	tasks.AddTask(failTask("second", errors.New("boom")))

	if err := ExecuteTasks(tasks); err == nil {
		t.Error("expected the error to propagate without observers")
	}
}

func TestExecuteTasks_EmptyContainer(t *testing.T) {
	obs := &collectObserver{}
	if err := ExecuteTasks(NewTaskContainer(), obs); err != nil {
		t.Fatal(err)
	}
	if len(obs.events) != 0 {
		t.Errorf("expected no events, got %d", len(obs.events))
	}
}

func TestTaskContainer_PreservesInsertionOrder(t *testing.T) {
	tasks := NewTaskContainer()
	tasks.AddTask(okTask("a"))
	tasks.AddTask(okTask("b"))
	tasks.AddTask(okTask("c"))

	got := tasks.Tasks()
	for i, want := range []string{"a", "b", "c"} {
		if got[i].Description != want {
			t.Errorf("expected task %q at index %d, got %q", want, i, got[i].Description)
		}
	}
}

func TestTaskState_String(t *testing.T) {
	for state, want := range map[TaskState]string{
		TaskRunning:   "running",
		TaskSucceeded: "succeeded",
		TaskSkipped:   "skipped",
		TaskFailed:    "failed",
		TaskState(99): "unknown",
	} {
		if state.String() != want {
			t.Errorf("expected %q, got %q", want, state.String())
		}
	}
}
