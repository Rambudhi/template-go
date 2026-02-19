package scheduler

import (
	"context"
	"time"

	"templateweb/internal/pkg/log"

	"github.com/robfig/cron"
)

type Task struct {
	Func     func()
	Interval time.Duration
}

type Scheduler struct {
	c         *cron.Cron
	onStart   func()
	component string
}

// NewScheduler creates a scheduler.
//
// For stopping & starting the scheduler, you can start or stop them in container.go level.
// It's precisely why there is a onStart & onShutdown methods.
func NewScheduler(component string) *Scheduler {
	return &Scheduler{
		c:         cron.New(),
		component: component,
	}
}

func (s *Scheduler) AddJob(t Task) {
	err := s.c.AddFunc("@every "+t.Interval.String(), t.Func)
	if err != nil {
		panic(err)
	}
}

// OnStart schedules a task to be run on application startup
func (s *Scheduler) OnStart(f func()) {
	s.onStart = f
}

// Start starts the scheduler in its own goroutine. Does not inherit the context.
func (s *Scheduler) Start(ctx context.Context) {
	log.Info(ctx, s.component+"-SCHEDULER: starting")
	if s.onStart != nil {
		log.Info(ctx, s.component+"-SCHEDULER: Running on start function")
		s.onStart()
	}

	go s.c.Run()
}

// Stop stops the scheduler
func (s *Scheduler) Stop(ctx context.Context) {
	log.Info(ctx, s.component+"-SCHEDULER: shutting down")
	shutdownCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	done := make(chan struct{})

	go func() {
		defer func() {
			done <- struct{}{}
		}()

		s.c.Stop()
	}()

	select {
	case <-done:
		log.Info(ctx, s.component+"-SCHEDULER: stopped")

	case <-shutdownCtx.Done():
		log.Warn(ctx, s.component+"-SCHEDULER: failed to stop after 5 seconds")
	}
}
