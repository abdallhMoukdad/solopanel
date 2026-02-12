package ssl

import (
	"context"
	"crypto/x509"
	"encoding/pem"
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

type CommandRunner interface {
	Run(ctx context.Context, output io.Writer, workdir string, name string, args ...string) error
}

type execRunner struct{}

func (r execRunner) Run(ctx context.Context, output io.Writer, workdir string, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdout = output
	cmd.Stderr = output
	if workdir != "" {
		cmd.Dir = workdir
	}
	return cmd.Run()
}

type Service struct {
	logger         *slog.Logger
	sites          *postgres.SiteStore
	certs          *postgres.SSLCertStore
	runner         CommandRunner
	acmeEmail      string
	renewBefore    time.Duration
	nginxReloadCmd string
}

func NewService(
	logger *slog.Logger,
	sites *postgres.SiteStore,
	certs *postgres.SSLCertStore,
	acmeEmail string,
	renewBefore time.Duration,
	nginxReloadCmd string,
) *Service {
	return &Service{
		logger:         logger,
		sites:          sites,
		certs:          certs,
		runner:         execRunner{},
		acmeEmail:      acmeEmail,
		renewBefore:    renewBefore,
		nginxReloadCmd: nginxReloadCmd,
	}
}

func (s *Service) Issue(ctx context.Context, siteID int64) (model.SSLCert, error) {
	site, err := s.sites.GetByID(ctx, siteID)
	if err != nil {
		return model.SSLCert{}, err
	}

	if s.acmeEmail == "" {
		return model.SSLCert{}, fmt.Errorf("PANEL_LETSENCRYPT_EMAIL is required")
	}

	if _, err := exec.LookPath("certbot"); err != nil {
		return model.SSLCert{}, fmt.Errorf("certbot is not installed")
	}

	_, err = s.certs.Upsert(ctx, postgres.SSLCertUpsertParams{
		SiteID: site.ID,
		Status: "pending",
	})
	if err != nil {
		return model.SSLCert{}, err
	}

	webRoot := filepath.Join(site.RootPath, "current", "public")
	if _, err := os.Stat(webRoot); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return s.fail(ctx, site.ID, fmt.Errorf("webroot does not exist: %s", webRoot))
		}
		return s.fail(ctx, site.ID, fmt.Errorf("check webroot: %w", err))
	}

	logPath := filepath.Join("/var/log/panel", safeName(site.Name), "ssl.log")
	logFile, err := openLog(logPath)
	if err != nil {
		return s.fail(ctx, site.ID, fmt.Errorf("open ssl log: %w", err))
	}
	defer logFile.Close()

	args := []string{
		"certonly",
		"--webroot",
		"-w", webRoot,
		"-d", site.Domain,
		"--non-interactive",
		"--agree-tos",
		"--email", s.acmeEmail,
		"--keep-until-expiring",
	}

	if err := s.runner.Run(ctx, logFile, "", "certbot", args...); err != nil {
		return s.fail(ctx, site.ID, fmt.Errorf("certbot issue failed: %w", err))
	}

	expiry, err := readLeafCertificateExpiry(filepath.Join("/etc/letsencrypt/live", site.Domain, "fullchain.pem"))
	if err != nil {
		return s.fail(ctx, site.ID, fmt.Errorf("read certificate expiry: %w", err))
	}

	now := time.Now().UTC()
	record, err := s.certs.Upsert(ctx, postgres.SSLCertUpsertParams{
		SiteID:    site.ID,
		Status:    "issued",
		IssuedAt:  &now,
		ExpiresAt: &expiry,
	})
	if err != nil {
		return model.SSLCert{}, err
	}

	if err := s.reloadNginx(ctx, logFile); err != nil {
		s.logger.Warn("nginx reload after ssl issue failed", "site_id", site.ID, "error", err)
	}

	return record, nil
}

func (s *Service) GetBySiteID(ctx context.Context, siteID int64) (model.SSLCert, error) {
	return s.certs.GetBySiteID(ctx, siteID)
}

func (s *Service) RenewExpiring(ctx context.Context) error {
	before := time.Now().Add(s.renewBefore)
	expiring, err := s.certs.ListExpiring(ctx, before)
	if err != nil {
		return err
	}

	for _, cert := range expiring {
		_, issueErr := s.Issue(ctx, cert.SiteID)
		if issueErr != nil {
			s.logger.Warn("ssl renewal failed", "site_id", cert.SiteID, "error", issueErr)
			continue
		}
		s.logger.Info("ssl renewed", "site_id", cert.SiteID)
	}

	return nil
}

func (s *Service) fail(ctx context.Context, siteID int64, cause error) (model.SSLCert, error) {
	_, upsertErr := s.certs.Upsert(ctx, postgres.SSLCertUpsertParams{
		SiteID: siteID,
		Status: "failed",
	})
	if upsertErr != nil {
		return model.SSLCert{}, fmt.Errorf("ssl failure: %v (additionally failed to record status: %w)", cause, upsertErr)
	}
	return model.SSLCert{}, cause
}

func (s *Service) reloadNginx(ctx context.Context, output io.Writer) error {
	parts := strings.Fields(strings.TrimSpace(s.nginxReloadCmd))
	if len(parts) == 0 {
		return fmt.Errorf("empty nginx reload command")
	}
	return s.runner.Run(ctx, output, "", parts[0], parts[1:]...)
}

func readLeafCertificateExpiry(certPath string) (time.Time, error) {
	data, err := os.ReadFile(certPath)
	if err != nil {
		return time.Time{}, err
	}

	var block *pem.Block
	for {
		block, data = pem.Decode(data)
		if block == nil {
			break
		}
		if block.Type != "CERTIFICATE" {
			continue
		}

		cert, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return time.Time{}, err
		}
		return cert.NotAfter.UTC(), nil
	}

	return time.Time{}, fmt.Errorf("no certificate block found")
}

func openLog(path string) (*os.File, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return nil, err
	}
	return os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o640)
}

func safeName(name string) string {
	if name == "" {
		return "site"
	}
	out := make([]rune, 0, len(name))
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z':
			out = append(out, r)
		case r >= 'A' && r <= 'Z':
			out = append(out, r+32)
		case r >= '0' && r <= '9':
			out = append(out, r)
		case r == '-':
			out = append(out, r)
		case r == ' ' || r == '_':
			out = append(out, '-')
		}
	}
	if len(out) == 0 {
		return "site"
	}
	return string(out)
}
