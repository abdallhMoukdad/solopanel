package deploy

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/abdallhMoukdad/solopanel/internal/model"
	"github.com/abdallhMoukdad/solopanel/internal/provision"
	"github.com/abdallhMoukdad/solopanel/internal/store/postgres"
)

type Service struct {
	logger  *slog.Logger
	deploys *postgres.DeployStore
	sites   *postgres.SiteStore
}

func NewService(logger *slog.Logger, deploys *postgres.DeployStore, sites *postgres.SiteStore) *Service {
	return &Service{
		logger:  logger,
		deploys: deploys,
		sites:   sites,
	}
}

func (s *Service) Trigger(ctx context.Context, siteID int64) (model.Deploy, error) {
	site, err := s.sites.GetByID(ctx, siteID)
	if err != nil {
		return model.Deploy{}, err
	}

	queued, err := s.deploys.Create(ctx, postgres.DeployCreateParams{
		SiteID: site.ID,
		Status: "queued",
	})
	if err != nil {
		return model.Deploy{}, err
	}

	go s.runDeploy(site, queued)

	return queued, nil
}

func (s *Service) ListBySite(ctx context.Context, siteID int64) ([]model.Deploy, error) {
	return s.deploys.ListBySite(ctx, siteID)
}

func (s *Service) GetByID(ctx context.Context, deployID int64) (model.Deploy, error) {
	return s.deploys.GetByID(ctx, deployID)
}

func (s *Service) RollbackToDeploy(ctx context.Context, deployID int64) (model.Deploy, error) {
	deployRecord, err := s.deploys.GetByID(ctx, deployID)
	if err != nil {
		return model.Deploy{}, err
	}
	if deployRecord.Status != "success" {
		return model.Deploy{}, fmt.Errorf("rollback target must be a successful deploy")
	}
	if deployRecord.ReleasePath == "" {
		return model.Deploy{}, fmt.Errorf("rollback target has no release path")
	}

	site, err := s.sites.GetByID(ctx, deployRecord.SiteID)
	if err != nil {
		return model.Deploy{}, err
	}

	currentPath := filepath.Join(site.RootPath, "current")
	if err := switchCurrentSymlink(currentPath, deployRecord.ReleasePath); err != nil {
		return model.Deploy{}, err
	}

	rolledBack, err := s.deploys.Create(ctx, postgres.DeployCreateParams{
		SiteID:      site.ID,
		CommitSHA:   deployRecord.CommitSHA,
		Status:      "rolled_back",
		ReleasePath: deployRecord.ReleasePath,
	})
	if err != nil {
		return model.Deploy{}, err
	}

	return rolledBack, nil
}

func (s *Service) runDeploy(site model.Site, queued model.Deploy) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()

	now := time.Now()
	_, err := s.deploys.Update(ctx, queued.ID, postgres.DeployUpdateParams{
		Status:    "running",
		StartedAt: &now,
	})
	if err != nil {
		s.logger.Error("deploy status update failed", "deploy_id", queued.ID, "error", err)
		return
	}

	logPath, logFile, err := s.openDeployLog(site, queued.ID)
	if err != nil {
		s.failDeploy(ctx, queued.ID, err, nil)
		return
	}
	defer logFile.Close()

	layout := provision.SiteLayout{
		BasePath:     site.RootPath,
		ReleasesPath: filepath.Join(site.RootPath, "releases"),
		CurrentPath:  filepath.Join(site.RootPath, "current"),
		SharedPath:   filepath.Join(site.RootPath, "shared"),
		LogsPath:     filepath.Join("/var/log/panel", slugify(site.Name)),
	}
	if err := provision.EnsureSiteLayout(layout); err != nil {
		s.failDeploy(ctx, queued.ID, fmt.Errorf("ensure site layout: %w", err), &logPath)
		return
	}

	releasePath := filepath.Join(site.RootPath, "releases", time.Now().UTC().Format("20060102150405"))
	if err := os.MkdirAll(releasePath, 0o750); err != nil {
		s.failDeploy(ctx, queued.ID, fmt.Errorf("create release directory: %w", err), &logPath)
		return
	}

	if site.RepoURL == "" {
		s.failDeploy(ctx, queued.ID, fmt.Errorf("site repository URL is empty"), &logPath)
		return
	}

	if err := runCommand(ctx, logFile, "", "git", "clone", "--depth", "1", site.RepoURL, releasePath); err != nil {
		s.failDeploy(ctx, queued.ID, fmt.Errorf("clone repository: %w", err), &logPath)
		return
	}

	if err := s.runBuildSteps(ctx, logFile, site.Runtime, releasePath); err != nil {
		s.failDeploy(ctx, queued.ID, err, &logPath)
		return
	}

	currentPath := filepath.Join(site.RootPath, "current")
	if err := switchCurrentSymlink(currentPath, releasePath); err != nil {
		s.failDeploy(ctx, queued.ID, fmt.Errorf("switch current symlink: %w", err), &logPath)
		return
	}

	finishedAt := time.Now()
	if _, err := s.deploys.Update(ctx, queued.ID, postgres.DeployUpdateParams{
		Status:      "success",
		FinishedAt:  &finishedAt,
		LogPath:     &logPath,
		ReleasePath: &releasePath,
	}); err != nil {
		s.logger.Error("deploy success update failed", "deploy_id", queued.ID, "error", err)
	}
}

func (s *Service) failDeploy(ctx context.Context, deployID int64, reason error, logPath *string) {
	s.logger.Error("deploy failed", "deploy_id", deployID, "error", reason)

	finishedAt := time.Now()
	_, err := s.deploys.Update(ctx, deployID, postgres.DeployUpdateParams{
		Status:     "failed",
		FinishedAt: &finishedAt,
		LogPath:    logPath,
	})
	if err != nil {
		s.logger.Error("deploy failure update failed", "deploy_id", deployID, "error", err)
	}
}

func (s *Service) openDeployLog(site model.Site, deployID int64) (string, *os.File, error) {
	safeName := slugify(site.Name)
	if safeName == "" {
		safeName = fmt.Sprintf("site-%d", site.ID)
	}

	dir := filepath.Join("/var/log/panel", safeName)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return "", nil, fmt.Errorf("create log directory: %w", err)
	}

	path := filepath.Join(dir, fmt.Sprintf("deploy-%d.log", deployID))
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o640)
	if err != nil {
		return "", nil, fmt.Errorf("open deploy log: %w", err)
	}

	return path, file, nil
}

func (s *Service) runBuildSteps(ctx context.Context, output io.Writer, runtime, releasePath string) error {
	switch runtime {
	case "php":
		if _, err := os.Stat(filepath.Join(releasePath, "composer.json")); err == nil {
			if err := runCommand(ctx, output, releasePath, "composer", "install", "--no-dev", "--no-interaction", "--prefer-dist"); err != nil {
				return fmt.Errorf("composer install: %w", err)
			}
		}
	case "node":
		if _, err := os.Stat(filepath.Join(releasePath, "package.json")); err == nil {
			if err := runCommand(ctx, output, releasePath, "npm", "ci"); err != nil {
				return fmt.Errorf("npm ci: %w", err)
			}
			if err := runCommand(ctx, output, releasePath, "npm", "run", "build", "--if-present"); err != nil {
				return fmt.Errorf("npm run build: %w", err)
			}
		}
	case "static":
		return nil
	default:
		return fmt.Errorf("unsupported runtime %q", runtime)
	}

	return nil
}

func runCommand(ctx context.Context, output io.Writer, workdir string, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdout = output
	cmd.Stderr = output
	if workdir != "" {
		cmd.Dir = workdir
	}
	return cmd.Run()
}

func switchCurrentSymlink(currentPath, target string) error {
	tmp := currentPath + ".tmp"
	_ = os.Remove(tmp)
	if err := os.Symlink(target, tmp); err != nil {
		return fmt.Errorf("create temporary symlink: %w", err)
	}
	if err := os.Rename(tmp, currentPath); err != nil {
		return fmt.Errorf("replace current symlink: %w", err)
	}
	return nil
}

var nonSlugChars = regexp.MustCompile(`[^a-z0-9-]+`)

func slugify(input string) string {
	normalized := strings.ToLower(strings.TrimSpace(input))
	normalized = strings.ReplaceAll(normalized, " ", "-")
	normalized = nonSlugChars.ReplaceAllString(normalized, "")
	normalized = strings.Trim(normalized, "-")
	return normalized
}
