// Command fyphost-worker runs Asynq tasks (saves, thumbnails, cleanups,
// OTP email sends) and the periodic scheduler.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/Fyphost/fyphost/backend/internal/app"
	"github.com/Fyphost/fyphost/backend/internal/config"
	"github.com/Fyphost/fyphost/backend/internal/queue"
	"github.com/Fyphost/fyphost/backend/internal/queue/handlers"
	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		_, _ = os.Stderr.WriteString("config: " + err.Error() + "\n")
		os.Exit(1)
	}

	rootCtx, stop := signal.NotifyContext(context.Background(),
		os.Interrupt, syscall.SIGTERM)
	defer stop()

	deps, cleanup, err := app.Build(rootCtx, cfg)
	if err != nil {
		_, _ = os.Stderr.WriteString("boot: " + err.Error() + "\n")
		os.Exit(1)
	}
	defer cleanup()

	rOpt, err := redisAsynqOpt(cfg.RedisURL)
	if err != nil {
		deps.Logger.Fatal().Err(err).Msg("asynq redis opt")
	}

	// Server (consumer side).
	srv := asynq.NewServer(rOpt, asynq.Config{
		Concurrency: 10,
		Queues: map[string]int{
			queue.QueueCritical: 4,
			queue.QueueDefault:  4,
			queue.QueueLow:      2,
		},
		StrictPriority: true,
	})

	mux := asynq.NewServeMux()
	mux.HandleFunc(queue.TaskAuthEmailOTP, handlers.AuthEmailOTP(deps))
	mux.HandleFunc(queue.TaskMediaSave, handlers.MediaSave(deps))
	mux.HandleFunc(queue.TaskThumbnailFetch, handlers.ThumbnailFetch(deps))
	mux.HandleFunc(queue.TaskCleanupTmp, handlers.CleanupTmp(deps))
	mux.HandleFunc(queue.TaskCleanupCache, handlers.CleanupCache(deps))
	mux.HandleFunc(queue.TaskCleanupOrphans, handlers.CleanupOrphans(deps))
	mux.HandleFunc(queue.TaskMediaIntegrity, handlers.MediaIntegrity(deps))

	// Periodic schedule.
	scheduler := asynq.NewScheduler(rOpt, &asynq.SchedulerOpts{})
	mustRegister(scheduler, "@every 15m", queue.TaskCleanupTmp, queue.QueueLow)
	mustRegister(scheduler, "@hourly", queue.TaskCleanupCache, queue.QueueLow)
	mustRegister(scheduler, "@daily", queue.TaskCleanupOrphans, queue.QueueLow)
	mustRegister(scheduler, "@daily", queue.TaskMediaIntegrity, queue.QueueLow)

	// Run server + scheduler. Both block until rootCtx cancels.
	go func() {
		deps.Logger.Info().Msg("worker: scheduler starting")
		if err := scheduler.Run(); err != nil {
			deps.Logger.Error().Err(err).Msg("worker: scheduler exited")
		}
	}()

	go func() {
		<-rootCtx.Done()
		deps.Logger.Info().Msg("worker: shutdown signal")
		srv.Shutdown()
		scheduler.Shutdown()
	}()

	deps.Logger.Info().Msg("worker: server starting")
	if err := srv.Run(mux); err != nil {
		deps.Logger.Fatal().Err(err).Msg("worker: run failed")
	}
}

func mustRegister(s *asynq.Scheduler, cron, taskType, queueName string) {
	if _, err := s.Register(cron, asynq.NewTask(taskType, nil), asynq.Queue(queueName)); err != nil {
		// Scheduler not running yet, best-effort.
		// In practice Register only fails on bad cron strings.
		panic(err)
	}
}

func redisAsynqOpt(url string) (asynq.RedisClientOpt, error) {
	opt, err := redis.ParseURL(url)
	if err != nil {
		return asynq.RedisClientOpt{}, err
	}
	return asynq.RedisClientOpt{
		Addr:      opt.Addr,
		Username:  opt.Username,
		Password:  opt.Password,
		DB:        opt.DB,
		TLSConfig: opt.TLSConfig,
	}, nil
}
