package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	mssql "github.com/microsoft/go-mssqldb"

	"github.com/NoranAhmeddd/code-it/backend/internal/config"
	"github.com/NoranAhmeddd/code-it/backend/internal/judge"
	"github.com/NoranAhmeddd/code-it/backend/internal/model"
	"github.com/NoranAhmeddd/code-it/backend/internal/repository"
	"github.com/NoranAhmeddd/code-it/backend/internal/service"
)

type serviceReporter struct {
	svc *service.ContestStandingsService
}

func (r *serviceReporter) ReportJudgeResult(ctx context.Context, submissionID int64, req model.JudgeSubmissionRequest) error {
	_, err := r.svc.JudgeSubmission(ctx, submissionID, req)
	return err
}

func main() {
	buildImages := flag.Bool("build-images", false, "Build all judge Docker images before starting")
	verifyImages := flag.Bool("verify-images", false, "Verify required judge Docker images and exit")
	dockerDir := flag.String("docker-dir", "", "Path to docker/judge directory containing versions.json and Dockerfiles")
	flag.Parse()

	config.LoadEnvFile()
	runner := judge.NewExecCommandRunner()

	contextDir := resolveDockerDir(*dockerDir)
	manifest := loadManifest(contextDir)
	imageMgr := judge.NewImageManager(runner, manifest, contextDir)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if *buildImages {
		log.Printf("Building judge Docker images from %s...", contextDir)
		if err := imageMgr.BuildAll(ctx); err != nil {
			log.Fatalf("Image build failed: %v", err)
		}
		log.Println("All judge Docker images built successfully.")
	}

	if *verifyImages {
		if err := imageMgr.VerifyAll(ctx); err != nil {
			log.Fatalf("Image verification failed: %v", err)
		}
		log.Println("All judge Docker images verified.")
		return
	}

	if err := imageMgr.VerifyAll(ctx); err != nil {
		log.Printf("Warning: judge image verification check failed (%v). Ensure images are built via docker/judge/build.ps1 or -build-images.", err)
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Configuration error: %v", err)
	}

	db, err := openDBWithAzureRetry(ctx, cfg.DB)
	if err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}
	defer db.Close()
	log.Println("Judge worker connected to SQL Server successfully!")

	cleanupMgr, err := judge.NewCleanupManager(runner, os.Getenv("JUDGE_TEMP_DIR"))
	if err != nil {
		log.Fatalf("Cleanup manager initialization failed: %v", err)
	}

	registry := judge.DefaultRuntimeRegistry()
	policy := judge.DefaultSecurityPolicy()
	executor := judge.NewExecutor(runner, imageMgr, registry, cleanupMgr, policy)

	submissionRepo := repository.NewSubmissionRepository(db)
	contestRepo := repository.NewContestRepository(db)
	standingsSvc := service.NewContestStandingsService(contestRepo, submissionRepo, nil)

	directReporter := &serviceReporter{svc: standingsSvc}
	var reporter judge.ResultReporter = directReporter
	if apiBase, callbackToken := strings.TrimSpace(os.Getenv("JUDGE_API_BASE_URL")), strings.TrimSpace(os.Getenv("JUDGE_CALLBACK_TOKEN")); apiBase != "" && len(callbackToken) >= judge.MinimumJudgeCallbackTokenLength {
		reporter = &judge.FallbackResultReporter{
			Primary:   judge.NewHTTPResultReporter(apiBase, callbackToken, nil),
			Secondary: directReporter,
		}
		log.Printf("Judge worker configured with API callback %s (with direct DB fallback)", apiBase)
	} else if strings.TrimSpace(os.Getenv("JUDGE_API_BASE_URL")) != "" {
		log.Printf("JUDGE_API_BASE_URL is set but JUDGE_CALLBACK_TOKEN is missing or shorter than %d characters; using direct DB result reporting", judge.MinimumJudgeCallbackTokenLength)
	}

	workerCfg := judge.DefaultWorkerConfig()
	if rawConc := strings.TrimSpace(os.Getenv("JUDGE_CONCURRENCY")); rawConc != "" {
		if n, err := strconv.Atoi(rawConc); err == nil && n > 0 {
			workerCfg.Concurrency = n
		}
	}
	if rawPoll := strings.TrimSpace(os.Getenv("JUDGE_POLL_INTERVAL")); rawPoll != "" {
		if d, err := time.ParseDuration(rawPoll); err == nil && d > 0 {
			workerCfg.PollInterval = d
		}
	}

	worker := judge.NewWorker(submissionRepo, executor, reporter, cleanupMgr, workerCfg)
	log.Printf("Judge worker started (concurrency=%d, poll=%s)", workerCfg.Concurrency, workerCfg.PollInterval)
	worker.Run(ctx)
	log.Println("Judge worker stopped cleanly.")
}

func resolveDockerDir(flagDir string) string {
	if strings.TrimSpace(flagDir) != "" {
		return flagDir
	}
	candidates := []string{
		filepath.Join("docker", "judge"),
		filepath.Join("backend", "docker", "judge"),
	}
	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && info.IsDir() {
			return c
		}
	}
	return filepath.Join("docker", "judge")
}

func loadManifest(dockerDir string) judge.ImageManifest {
	manifestPath := filepath.Join(dockerDir, "versions.json")
	if m, err := judge.LoadImageManifest(manifestPath); err == nil {
		return m
	}
	return judge.DefaultImageManifest()
}

func openDBWithAzureRetry(ctx context.Context, dbCfg config.DBConfig) (*sql.DB, error) {
	const maxAttempts = 12
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		db, err := config.OpenDBWithConfig(dbCfg)
		if err == nil {
			return db, nil
		}
		if !isAzureResumingError(err) || attempt == maxAttempts {
			return nil, err
		}
		log.Printf("Azure SQL is resuming or temporarily unavailable (40613); retrying in 5s (attempt %d/%d)...", attempt, maxAttempts)
		timer := time.NewTimer(5 * time.Second)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		case <-timer.C:
		}
	}
	return nil, context.DeadlineExceeded
}

func isAzureResumingError(err error) bool {
	var sqlErr mssql.Error
	if errors.As(err, &sqlErr) && sqlErr.Number == 40613 {
		return true
	}
	return strings.Contains(err.Error(), "(40613)")
}
