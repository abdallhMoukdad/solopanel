package backup

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/abdallhMoukdad/solopanel/internal/model"
	"github.com/abdallhMoukdad/solopanel/internal/store/postgres"
)

type Service struct {
	logger  *slog.Logger
	sites   *postgres.SiteStore
	backups *postgres.BackupStore
}

func NewService(logger *slog.Logger, sites *postgres.SiteStore, backups *postgres.BackupStore) *Service {
	return &Service{
		logger:  logger,
		sites:   sites,
		backups: backups,
	}
}

func (s *Service) Configure(ctx context.Context, siteID int64, schedule string, targetType string, targetConfig map[string]string) (model.Backup, error) {
	if _, err := s.sites.GetByID(ctx, siteID); err != nil {
		return model.Backup{}, err
	}

	if err := validateConfig(schedule, targetType, targetConfig); err != nil {
		return model.Backup{}, err
	}

	return s.backups.Upsert(ctx, postgres.BackupUpsertParams{
		SiteID:       siteID,
		Schedule:     schedule,
		TargetType:   targetType,
		TargetConfig: targetConfig,
		Status:       "idle",
	})
}

func (s *Service) GetBySiteID(ctx context.Context, siteID int64) (model.Backup, error) {
	return s.backups.GetBySiteID(ctx, siteID)
}

func (s *Service) RunNow(ctx context.Context, siteID int64) (model.Backup, error) {
	backupCfg, err := s.backups.GetBySiteID(ctx, siteID)
	if err != nil {
		return model.Backup{}, err
	}

	if err := validateConfig(backupCfg.Schedule, backupCfg.TargetType, backupCfg.TargetConfig); err != nil {
		return model.Backup{}, err
	}

	return s.runSingle(ctx, backupCfg)
}

func (s *Service) RunScheduled(ctx context.Context) error {
	configs, err := s.backups.ListAll(ctx)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	for _, cfg := range configs {
		if strings.TrimSpace(cfg.Schedule) == "" {
			continue
		}

		interval, err := time.ParseDuration(cfg.Schedule)
		if err != nil {
			s.logger.Warn("skip backup with invalid schedule", "site_id", cfg.SiteID, "schedule", cfg.Schedule)
			continue
		}

		if cfg.LastRunAt != nil && cfg.LastRunAt.Add(interval).After(now) {
			continue
		}

		if _, err := s.runSingle(ctx, cfg); err != nil {
			s.logger.Warn("scheduled backup failed", "site_id", cfg.SiteID, "error", err)
		}
	}

	return nil
}

func (s *Service) Restore(ctx context.Context, siteID int64, source string) (model.Backup, error) {
	backupCfg, err := s.backups.GetBySiteID(ctx, siteID)
	if err != nil {
		return model.Backup{}, err
	}

	site, err := s.sites.GetByID(ctx, siteID)
	if err != nil {
		return model.Backup{}, err
	}

	if strings.TrimSpace(source) == "" {
		source = backupCfg.LastArtifact
	}
	if strings.TrimSpace(source) == "" {
		return model.Backup{}, fmt.Errorf("backup source is required")
	}

	artifactPath, cleanup, err := s.resolveRestoreSource(ctx, source)
	if err != nil {
		return model.Backup{}, err
	}
	if cleanup != nil {
		defer cleanup()
	}

	tmpDir, err := os.MkdirTemp("", "solopanel-restore-")
	if err != nil {
		return model.Backup{}, fmt.Errorf("create restore temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	if err := extractArchive(artifactPath, tmpDir); err != nil {
		return model.Backup{}, fmt.Errorf("extract backup archive: %w", err)
	}

	currentSource := filepath.Join(tmpDir, "current")
	if _, err := os.Stat(currentSource); err != nil {
		return model.Backup{}, fmt.Errorf("backup archive missing current directory")
	}

	releasePath := filepath.Join(site.RootPath, "releases", "restore-"+time.Now().UTC().Format("20060102150405"))
	if err := copyDir(currentSource, releasePath); err != nil {
		return model.Backup{}, fmt.Errorf("restore current directory: %w", err)
	}

	sharedSource := filepath.Join(tmpDir, "shared")
	if _, err := os.Stat(sharedSource); err == nil {
		if err := copyDir(sharedSource, filepath.Join(site.RootPath, "shared")); err != nil {
			return model.Backup{}, fmt.Errorf("restore shared directory: %w", err)
		}
	}

	if err := switchCurrentSymlink(filepath.Join(site.RootPath, "current"), releasePath); err != nil {
		return model.Backup{}, fmt.Errorf("switch current symlink after restore: %w", err)
	}

	now := time.Now().UTC()
	status := "success"
	artifact := source
	return s.backups.UpdateRunStatus(ctx, siteID, postgres.BackupRunUpdateParams{
		Status:       status,
		LastRunAt:    &now,
		LastArtifact: &artifact,
	})
}

func (s *Service) runSingle(ctx context.Context, backupCfg model.Backup) (model.Backup, error) {
	site, err := s.sites.GetByID(ctx, backupCfg.SiteID)
	if err != nil {
		return model.Backup{}, err
	}

	if _, err := s.backups.UpdateRunStatus(ctx, backupCfg.SiteID, postgres.BackupRunUpdateParams{Status: "running"}); err != nil {
		return model.Backup{}, err
	}

	artifact, err := s.createArtifact(ctx, backupCfg, site)
	if err != nil {
		_, _ = s.backups.UpdateRunStatus(ctx, backupCfg.SiteID, postgres.BackupRunUpdateParams{Status: "failed"})
		return model.Backup{}, err
	}

	now := time.Now().UTC()
	status := "success"
	updated, err := s.backups.UpdateRunStatus(ctx, backupCfg.SiteID, postgres.BackupRunUpdateParams{
		Status:       status,
		LastRunAt:    &now,
		LastArtifact: &artifact,
	})
	if err != nil {
		return model.Backup{}, err
	}

	return updated, nil
}

func (s *Service) createArtifact(ctx context.Context, backupCfg model.Backup, site model.Site) (string, error) {
	archiveName := time.Now().UTC().Format("20060102150405") + ".tar.gz"

	switch backupCfg.TargetType {
	case "local":
		basePath := strings.TrimSpace(backupCfg.TargetConfig["path"])
		if basePath == "" {
			basePath = "/var/backups/solopanel"
		}

		destination := filepath.Join(basePath, safeName(site.Name), archiveName)
		if err := createArchiveForSite(site, destination); err != nil {
			return "", err
		}
		return destination, nil
	case "s3":
		bucket := strings.TrimSpace(backupCfg.TargetConfig["bucket"])
		prefix := strings.TrimSpace(backupCfg.TargetConfig["prefix"])
		if bucket == "" {
			return "", fmt.Errorf("backup target bucket is required for s3")
		}

		if _, err := exec.LookPath("aws"); err != nil {
			return "", fmt.Errorf("aws cli is required for s3 backups")
		}

		tmpPath := filepath.Join(os.TempDir(), "solopanel-backup-"+safeName(site.Name)+"-"+archiveName)
		if err := createArchiveForSite(site, tmpPath); err != nil {
			return "", err
		}
		defer os.Remove(tmpPath)

		objectKey := archiveName
		if prefix != "" {
			objectKey = strings.TrimSuffix(prefix, "/") + "/" + archiveName
		}
		uri := "s3://" + bucket + "/" + objectKey

		if err := runCommand(ctx, "", "aws", "s3", "cp", tmpPath, uri); err != nil {
			return "", fmt.Errorf("upload backup to s3: %w", err)
		}

		return uri, nil
	default:
		return "", fmt.Errorf("unsupported backup target type: %s", backupCfg.TargetType)
	}
}

func (s *Service) resolveRestoreSource(ctx context.Context, source string) (string, func(), error) {
	if strings.HasPrefix(source, "s3://") {
		if _, err := exec.LookPath("aws"); err != nil {
			return "", nil, fmt.Errorf("aws cli is required for s3 restore")
		}

		tmpPath := filepath.Join(os.TempDir(), "solopanel-restore-"+time.Now().UTC().Format("20060102150405")+".tar.gz")
		if err := runCommand(ctx, "", "aws", "s3", "cp", source, tmpPath); err != nil {
			return "", nil, fmt.Errorf("download backup from s3: %w", err)
		}

		cleanup := func() {
			_ = os.Remove(tmpPath)
		}
		return tmpPath, cleanup, nil
	}

	if _, err := os.Stat(source); err != nil {
		return "", nil, fmt.Errorf("backup source not found: %w", err)
	}

	return source, nil, nil
}

func validateConfig(schedule string, targetType string, targetConfig map[string]string) error {
	if strings.TrimSpace(schedule) != "" {
		if _, err := time.ParseDuration(schedule); err != nil {
			return fmt.Errorf("invalid backup schedule: %w", err)
		}
	}

	switch targetType {
	case "local":
		return nil
	case "s3":
		if strings.TrimSpace(targetConfig["bucket"]) == "" {
			return fmt.Errorf("s3 backup requires target_config.bucket")
		}
		return nil
	default:
		return fmt.Errorf("target_type must be local or s3")
	}
}

func createArchiveForSite(site model.Site, destination string) error {
	if err := os.MkdirAll(filepath.Dir(destination), 0o750); err != nil {
		return fmt.Errorf("create backup directory: %w", err)
	}

	archiveFile, err := os.Create(destination)
	if err != nil {
		return fmt.Errorf("create backup archive: %w", err)
	}
	defer archiveFile.Close()

	gzw := gzip.NewWriter(archiveFile)
	defer gzw.Close()

	tw := tar.NewWriter(gzw)
	defer tw.Close()

	currentPath := filepath.Join(site.RootPath, "current")
	currentSource := currentPath
	if resolved, err := filepath.EvalSymlinks(currentPath); err == nil {
		currentSource = resolved
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("resolve current path: %w", err)
	}

	if err := addPathToArchive(tw, currentSource, "current"); err != nil {
		return err
	}

	sharedPath := filepath.Join(site.RootPath, "shared")
	if _, err := os.Stat(sharedPath); err == nil {
		if samePath(currentSource, sharedPath) {
			return nil
		}
		if err := addPathToArchive(tw, sharedPath, "shared"); err != nil {
			return err
		}
	}

	return nil
}

func addPathToArchive(tw *tar.Writer, sourcePath string, destPrefix string) error {
	return filepath.Walk(sourcePath, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		rel, err := filepath.Rel(sourcePath, path)
		if err != nil {
			return err
		}
		if rel == "." {
			rel = ""
		}

		header, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}

		header.Name = filepath.ToSlash(filepath.Join(destPrefix, rel))
		if info.IsDir() && !strings.HasSuffix(header.Name, "/") {
			header.Name += "/"
		}

		if err := tw.WriteHeader(header); err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()

		if _, err := io.Copy(tw, file); err != nil {
			return err
		}

		return nil
	})
}

func extractArchive(archivePath string, destination string) error {
	archiveFile, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer archiveFile.Close()

	gzr, err := gzip.NewReader(archiveFile)
	if err != nil {
		return err
	}
	defer gzr.Close()

	tr := tar.NewReader(gzr)
	for {
		header, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}

		targetPath := filepath.Join(destination, filepath.Clean(header.Name))
		if !strings.HasPrefix(targetPath, filepath.Clean(destination)+string(os.PathSeparator)) && targetPath != filepath.Clean(destination) {
			return fmt.Errorf("invalid archive path: %s", header.Name)
		}

		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(targetPath, 0o750); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(targetPath), 0o750); err != nil {
				return err
			}
			file, err := os.OpenFile(targetPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, os.FileMode(header.Mode))
			if err != nil {
				return err
			}
			if _, err := io.Copy(file, tr); err != nil {
				file.Close()
				return err
			}
			if err := file.Close(); err != nil {
				return err
			}
		}
	}

	return nil
}

func copyDir(source string, destination string) error {
	if err := os.MkdirAll(destination, 0o750); err != nil {
		return err
	}

	return filepath.Walk(source, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		rel, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}

		targetPath := filepath.Join(destination, rel)
		if info.IsDir() {
			return os.MkdirAll(targetPath, 0o750)
		}

		return copyFile(path, targetPath, info.Mode())
	})
}

func copyFile(source string, destination string, mode os.FileMode) error {
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()

	if err := os.MkdirAll(filepath.Dir(destination), 0o750); err != nil {
		return err
	}

	out, err := os.OpenFile(destination, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}

	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}

	return out.Close()
}

func switchCurrentSymlink(currentPath string, target string) error {
	tempPath := currentPath + ".tmp"
	_ = os.Remove(tempPath)
	if err := os.Symlink(target, tempPath); err != nil {
		return err
	}
	return os.Rename(tempPath, currentPath)
}

func runCommand(ctx context.Context, workdir string, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = workdir
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	return cmd.Run()
}

func safeName(name string) string {
	if strings.TrimSpace(name) == "" {
		return "site"
	}
	out := make([]rune, 0, len(name))
	for _, r := range strings.ToLower(name) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			out = append(out, r)
			continue
		}
		if r == ' ' || r == '_' {
			out = append(out, '-')
		}
	}
	if len(out) == 0 {
		return "site"
	}
	return string(out)
}

func samePath(a, b string) bool {
	cleanA := filepath.Clean(a)
	cleanB := filepath.Clean(b)
	return cleanA == cleanB
}
