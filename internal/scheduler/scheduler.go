package scheduler

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"time"

	"github.com/robfig/cron/v3"

	"commit2excel/internal/config"
)

// Scheduler wraps robfig/cron to run a single job on a configured schedule.
type Scheduler struct {
	cfg *config.Config
	job func() error
}

// New creates a Scheduler that calls job on the configured cron schedule.
func New(cfg *config.Config, job func() error) *Scheduler {
	return &Scheduler{cfg: cfg, job: job}
}

// Run starts the cron scheduler and blocks until SIGINT.
func (s *Scheduler) Run() error {
	loc, err := time.LoadLocation(s.cfg.Scheduler.Timezone)
	if err != nil {
		return fmt.Errorf("load timezone %q: %w", s.cfg.Scheduler.Timezone, err)
	}

	c := cron.New(cron.WithLocation(loc))
	_, err = c.AddFunc(s.cfg.Scheduler.Cron, func() {
		log.Printf("[scheduler] job starting")
		if jobErr := s.job(); jobErr != nil {
			log.Printf("[scheduler] job error: %v", jobErr)
		} else {
			log.Printf("[scheduler] job completed")
		}
	})
	if err != nil {
		return fmt.Errorf("invalid cron expression %q: %w", s.cfg.Scheduler.Cron, err)
	}

	if s.cfg.Scheduler.RunOnStart {
		log.Printf("[scheduler] run_on_start: executing immediately")
		if jobErr := s.job(); jobErr != nil {
			log.Printf("[scheduler] initial job error: %v", jobErr)
		}
	}

	c.Start()
	log.Printf("[scheduler] started  cron=%q  tz=%s  (Ctrl+C to stop)",
		s.cfg.Scheduler.Cron, s.cfg.Scheduler.Timezone)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	log.Printf("[scheduler] shutting down...")
	ctx := c.Stop()
	<-ctx.Done()
	return nil
}
