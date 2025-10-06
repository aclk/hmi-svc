package background

import (
	"context"
	"fmt"
	"sync"
	"time"

	"go-backend/internal/shared/types"
)

// Runner represents the executable logic of a background job.
type Runner interface {
	Run(ctx context.Context) error
}

// JobConfig exposes dynamic configuration for a job.
type JobConfig interface {
	Interval() time.Duration
	Enabled() bool
}

// Job encapsulates a scheduled background task.
type Job struct {
	Name   string
	Runner Runner
	Config JobConfig
}

// JobState captures runtime telemetry for a job.
type JobState struct {
	LastRun   time.Time `json:"lastRun"`
	LastError string    `json:"lastError,omitempty"`
	Running   bool      `json:"running"`
}

// Scheduler orchestrates registered background jobs.
type Scheduler struct {
	logger  types.Logger
	jobs    []Job
	states  map[string]*JobState
	mu      sync.RWMutex
	cancel  context.CancelFunc
	wg      sync.WaitGroup
	started bool
}

// NewScheduler creates a new background job scheduler.
func NewScheduler(logger types.Logger) *Scheduler {
	return &Scheduler{
		logger: logger,
		jobs:   make([]Job, 0),
		states: make(map[string]*JobState),
	}
}

// Register adds a job to the scheduler. It must be called before Start.
// Returns error if scheduler is already started.
func (s *Scheduler) Register(job Job) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.started {
		return fmt.Errorf("background scheduler already started; register jobs before calling Start")
	}
	s.jobs = append(s.jobs, job)
	s.states[job.Name] = &JobState{}
	return nil
}

// Start launches all registered jobs.
func (s *Scheduler) Start(ctx context.Context) {
	s.mu.Lock()
	if s.started {
		s.mu.Unlock()
		return
	}
	s.started = true
	ctx, cancel := context.WithCancel(ctx)
	s.cancel = cancel
	jobs := make([]Job, len(s.jobs))
	copy(jobs, s.jobs)
	s.mu.Unlock()

	for _, job := range jobs {
		s.wg.Add(1)
		go s.runJob(ctx, job)
	}
}

// Stop signals all jobs to halt and waits for completion.
func (s *Scheduler) Stop() {
	s.mu.Lock()
	if !s.started {
		s.mu.Unlock()
		return
	}
	s.started = false
	cancel := s.cancel
	s.mu.Unlock()

	cancel()
	s.wg.Wait()
}

// Snapshot returns a copy of current job states.
func (s *Scheduler) Snapshot() map[string]JobState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	snapshot := make(map[string]JobState, len(s.states))
	for name, state := range s.states {
		snapshot[name] = *state
	}
	return snapshot
}

func (s *Scheduler) runJob(ctx context.Context, job Job) {
	defer s.wg.Done()

	for {
		interval := job.Config.Interval()
		if interval <= 0 {
			interval = time.Second
		}
		timer := time.NewTimer(interval)
		select {
		case <-ctx.Done():
			if !timer.Stop() {
				<-timer.C
			}
			return
		case <-timer.C:
		}

		if !job.Config.Enabled() {
			continue
		}

		s.setRunning(job.Name, true)
		err := job.Runner.Run(ctx)
		s.setRunning(job.Name, false)
		s.setResult(job.Name, err)

		if err != nil && s.logger != nil {
			s.logger.Error("background job failed", map[string]interface{}{"job": job.Name, "error": err.Error()})
		}
	}
}

func (s *Scheduler) setRunning(name string, running bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	state := s.stateFor(name)
	state.Running = running
	if !running {
		state.LastRun = time.Now()
	}
}

func (s *Scheduler) setResult(name string, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	state := s.stateFor(name)
	if err != nil {
		state.LastError = err.Error()
	} else {
		state.LastError = ""
	}
}

func (s *Scheduler) stateFor(name string) *JobState {
	state, ok := s.states[name]
	if !ok {
		state = &JobState{}
		s.states[name] = state
	}
	return state
}
