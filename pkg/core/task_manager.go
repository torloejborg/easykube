package core

import (
	"slices"
	"time"

	"github.com/google/uuid"
)

// Task is a unit of work executed by ExecuteTasks. Tasks run in the order they
// were added to a TaskContainer; the first failure aborts the remaining tasks.
type Task struct {
	Name          string
	Description   string
	SkipCondition func() bool
	Execute       func() error
}

// TaskState describes the lifecycle position of a task as reported by TaskEvents
type TaskState int

const (
	// TaskRunning is emitted when a task is about to be evaluated or executed
	TaskRunning TaskState = iota
	// TaskSucceeded is emitted when a task executed without error
	TaskSucceeded
	// TaskSkipped is emitted when a tasks skip condition evaluated to true
	TaskSkipped
	// TaskFailed is emitted when a task returned an error, execution then aborts
	TaskFailed
)

func (s TaskState) String() string {
	switch s {
	case TaskRunning:
		return "running"
	case TaskSucceeded:
		return "succeeded"
	case TaskSkipped:
		return "skipped"
	case TaskFailed:
		return "failed"
	}
	return "unknown"
}

// TaskEvent is the emission of a single state change for a task, observers
// consume the event stream to render or forward task progress
type TaskEvent struct {
	// Seq is the sequence number of the event within one ExecuteTasks run
	Seq int
	// Description is the human readable task description
	Description string
	// State the task transitioned into
	State TaskState
	// Elapsed time spent in the task, zero for running and skipped events
	Elapsed time.Duration
	// Err set on TaskFailed events
	Err error
}

// TaskObserver consumes task events, implementations render them to a
// terminal, forward them over the wire, or record them in tests
type TaskObserver interface {
	OnTaskEvent(TaskEvent)
}

// ObserverFunc adapts a plain function into a TaskObserver
type ObserverFunc func(TaskEvent)

func (f ObserverFunc) OnTaskEvent(e TaskEvent) {
	f(e)
}

// TaskContainer holds the tasks of a single ExecuteTasks run
type TaskContainer struct {
	tasks []Task
}

func NewTaskContainer() *TaskContainer {
	return &TaskContainer{tasks: make([]Task, 0)}
}

// AddTask appends a task, tasks execute in the order they were added
func (t *TaskContainer) AddTask(task Task) {
	t.tasks = append(t.tasks, task)
}

// Tasks returns a copy of the contained tasks
func (t *TaskContainer) Tasks() []Task {
	return slices.Clone(t.tasks)
}

func NewTask(description string, execute func() error) Task {

	u, _ := uuid.NewUUID()

	return Task{
		Name:          u.String(),
		Description:   description,
		SkipCondition: func() bool { return false },
		Execute:       execute,
	}
}

func NewTaskWithSkip(description string, execute func() error, skip func() bool) Task {

	u, _ := uuid.NewUUID()

	return Task{
		Name:          u.String(),
		Description:   description,
		SkipCondition: skip,
		Execute:       execute,
	}
}

// TaskError is what ExecuteTasks returns when a task failed. It carries the
// task description alongside the error so renderers can tell the failure was
// already reported inline by a TaskObserver (the spinner observer prints the
// error block under the failed task) and skip printing it a second time; the
// CLI's root error handler does exactly that check.
type TaskError struct {
	// Description is the human readable description of the failing task
	Description string
	// Err is the error the task returned
	Err error
}

func (e *TaskError) Error() string {
	return e.Description + "\n" + e.Err.Error()
}

func (e *TaskError) Unwrap() error {
	return e.Err
}

// ExecuteTasks runs the tasks of the container in insertion order, emitting a
// TaskEvent stream to every observer. Execution is fail-fast; the first task
// that returns an error emits a TaskFailed event and its error is returned
// wrapped in a TaskError carrying the task description.
func ExecuteTasks(taskContainer *TaskContainer, observers ...TaskObserver) error {

	emit := func(seq int, task Task, state TaskState, elapsed time.Duration, err error) {
		e := TaskEvent{
			Seq:         seq,
			Description: task.Description,
			State:       state,
			Elapsed:     elapsed,
			Err:         err,
		}
		for _, o := range observers {
			o.OnTaskEvent(e)
		}
	}

	seq := 0

	for _, task := range taskContainer.tasks {

		start := time.Now()
		emit(seq, task, TaskRunning, 0, nil)
		seq++

		if task.SkipCondition != nil && task.SkipCondition() {
			emit(seq, task, TaskSkipped, time.Since(start), nil)
			seq++
			continue
		}

		if err := task.Execute(); err != nil {
			emit(seq, task, TaskFailed, time.Since(start), err)
			return &TaskError{Description: task.Description, Err: err}
		}

		emit(seq, task, TaskSucceeded, time.Since(start), nil)
		seq++
	}

	return nil
}
