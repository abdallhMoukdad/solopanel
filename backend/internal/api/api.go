package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/abdallhMoukdad/solopanel/internal/auth"
	backupservice "github.com/abdallhMoukdad/solopanel/internal/backup"
	"github.com/abdallhMoukdad/solopanel/internal/deploy"
	envservice "github.com/abdallhMoukdad/solopanel/internal/env"
	"github.com/abdallhMoukdad/solopanel/internal/model"
	"github.com/abdallhMoukdad/solopanel/internal/provision"
	sslservice "github.com/abdallhMoukdad/solopanel/internal/ssl"
	"github.com/abdallhMoukdad/solopanel/internal/store/postgres"
	"github.com/abdallhMoukdad/solopanel/internal/version"
	"github.com/go-chi/chi/v5"
)

type API struct {
	logger    *slog.Logger
	auth      *auth.Service
	sites     *postgres.SiteStore
	env       *envservice.Service
	backups   *backupservice.Service
	deploys   *deploy.Service
	ssl       *sslservice.Service
	audit     *postgres.AuditStore
	dbPinger  DBPinger
	siteRoot  string
	logsRoot  string
	healthTTL time.Duration
}

type DBPinger interface {
	Ping(ctx context.Context) error
}

func New(
	logger *slog.Logger,
	authService *auth.Service,
	sites *postgres.SiteStore,
	env *envservice.Service,
	backups *backupservice.Service,
	deploys *deploy.Service,
	ssl *sslservice.Service,
	audit *postgres.AuditStore,
	dbPinger DBPinger,
	siteRoot string,
	logsRoot string,
) *API {
	return &API{
		logger:    logger,
		auth:      authService,
		sites:     sites,
		env:       env,
		backups:   backups,
		deploys:   deploys,
		ssl:       ssl,
		audit:     audit,
		dbPinger:  dbPinger,
		siteRoot:  siteRoot,
		logsRoot:  logsRoot,
		healthTTL: 2 * time.Second,
	}
}

func (a *API) RegisterRoutes(router chi.Router) {
	router.Get("/health", a.health)
	router.Get("/version", a.version)
	router.Post("/auth/login", a.login)

	router.Group(func(r chi.Router) {
		r.Use(a.requireAuth)

		r.Get("/sites", a.listSites)
		r.Post("/sites", a.createSite)
		r.Get("/sites/{siteID}", a.getSite)
		r.Patch("/sites/{siteID}", a.updateSite)
		r.Delete("/sites/{siteID}", a.deleteSite)
		r.Get("/sites/{siteID}/env", a.getSiteEnv)
		r.Put("/sites/{siteID}/env", a.putSiteEnv)
		r.Get("/sites/{siteID}/backups", a.getBackupConfig)
		r.Put("/sites/{siteID}/backups", a.putBackupConfig)
		r.Post("/sites/{siteID}/backups/run", a.runBackup)
		r.Post("/sites/{siteID}/backups/restore", a.restoreBackup)
		r.Get("/sites/{siteID}/ssl", a.getSSL)
		r.Post("/sites/{siteID}/ssl/issue", a.issueSSL)
		r.Post("/sites/{siteID}/deploy", a.triggerDeploy)
		r.Get("/sites/{siteID}/deploys", a.listDeploys)
		r.Get("/deploys/{deployID}/logs", a.getDeployLogs)
		r.Post("/deploys/{deployID}/rollback", a.rollbackDeploy)
	})
}

func (a *API) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), a.healthTTL)
	defer cancel()

	if err := a.dbPinger.Ping(ctx); err != nil {
		a.writeJSON(w, http.StatusServiceUnavailable, map[string]string{
			"status": "degraded",
			"db":     "unavailable",
		})
		return
	}

	a.writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
		"db":     "ok",
	})
}

func (a *API) version(w http.ResponseWriter, _ *http.Request) {
	a.writeJSON(w, http.StatusOK, map[string]string{"version": version.Version})
}

func (a *API) login(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &request); err != nil {
		a.error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	user, token, expiresAt, err := a.auth.Login(r.Context(), request.Email, request.Password)
	if err != nil {
		status := http.StatusInternalServerError
		message := "login failed"
		if errors.Is(err, auth.ErrInvalidCredentials) {
			status = http.StatusUnauthorized
			message = "invalid email or password"
		}

		a.error(w, status, message)
		return
	}

	if auditErr := a.audit.Log(r.Context(), &user.ID, "auth.login", "user", map[string]any{"email": user.Email}); auditErr != nil {
		a.logger.Warn("failed to write audit log", "error", auditErr)
	}

	a.writeJSON(w, http.StatusOK, map[string]any{
		"token": token,
		"user": map[string]any{
			"id":          user.ID,
			"email":       user.Email,
			"mfa_enabled": user.MFAEnabled,
		},
		"expires_at": expiresAt,
	})
}

func (a *API) listSites(w http.ResponseWriter, r *http.Request) {
	sites, err := a.sites.List(r.Context())
	if err != nil {
		a.error(w, http.StatusInternalServerError, "failed to list sites")
		return
	}

	a.writeJSON(w, http.StatusOK, map[string]any{"items": sites})
}

func (a *API) createSite(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Name    string `json:"name"`
		Domain  string `json:"domain"`
		Runtime string `json:"runtime"`
		RepoURL string `json:"repo_url"`
	}
	if err := decodeJSON(r, &request); err != nil {
		a.error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	request.Name = strings.TrimSpace(request.Name)
	request.Domain = strings.TrimSpace(request.Domain)
	request.Runtime = strings.ToLower(strings.TrimSpace(request.Runtime))

	if request.Name == "" || request.Domain == "" {
		a.error(w, http.StatusBadRequest, "name and domain are required")
		return
	}
	if !isValidRuntime(request.Runtime) {
		a.error(w, http.StatusBadRequest, "runtime must be php, node, or static")
		return
	}

	rootPath := buildRootPath(a.siteRoot, request.Name)
	created, err := a.sites.Create(r.Context(), postgres.SiteCreateParams{
		Name:     request.Name,
		Domain:   request.Domain,
		Runtime:  request.Runtime,
		RepoURL:  request.RepoURL,
		RootPath: rootPath,
		Status:   "active",
	})
	if err != nil {
		if errors.Is(err, postgres.ErrSiteConflict) {
			a.error(w, http.StatusConflict, "site domain already exists")
			return
		}
		a.error(w, http.StatusInternalServerError, "failed to create site")
		return
	}

	layout := provision.SiteLayout{
		BasePath:     created.RootPath,
		ReleasesPath: filepath.Join(created.RootPath, "releases"),
		CurrentPath:  filepath.Join(created.RootPath, "current"),
		SharedPath:   filepath.Join(created.RootPath, "shared"),
		LogsPath:     filepath.Join(a.logsRoot, slugify(created.Name)),
	}
	if err := provision.EnsureSiteLayout(layout); err != nil {
		a.logger.Error("failed to prepare site layout", "site_id", created.ID, "error", err)
		_ = a.sites.Delete(r.Context(), created.ID)
		a.error(w, http.StatusInternalServerError, "failed to prepare site layout")
		return
	}

	user, _ := userFromContext(r.Context())
	if user != nil {
		if auditErr := a.audit.Log(r.Context(), &user.ID, "site.create", "site", map[string]any{"site_id": created.ID, "domain": created.Domain}); auditErr != nil {
			a.logger.Warn("failed to write audit log", "error", auditErr)
		}
	}

	a.writeJSON(w, http.StatusCreated, created)
}

func (a *API) getSite(w http.ResponseWriter, r *http.Request) {
	siteID, err := parseIDParam(r, "siteID")
	if err != nil {
		a.error(w, http.StatusBadRequest, "invalid site id")
		return
	}

	site, err := a.sites.GetByID(r.Context(), siteID)
	if err != nil {
		if errors.Is(err, postgres.ErrSiteNotFound) {
			a.error(w, http.StatusNotFound, "site not found")
			return
		}
		a.error(w, http.StatusInternalServerError, "failed to fetch site")
		return
	}

	a.writeJSON(w, http.StatusOK, site)
}

func (a *API) updateSite(w http.ResponseWriter, r *http.Request) {
	siteID, err := parseIDParam(r, "siteID")
	if err != nil {
		a.error(w, http.StatusBadRequest, "invalid site id")
		return
	}

	var request struct {
		Name    *string `json:"name"`
		Domain  *string `json:"domain"`
		RepoURL *string `json:"repo_url"`
		Status  *string `json:"status"`
	}
	if err := decodeJSON(r, &request); err != nil {
		a.error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if request.Status != nil {
		status := strings.ToLower(strings.TrimSpace(*request.Status))
		if status != "active" && status != "disabled" && status != "provisioning" && status != "failed" {
			a.error(w, http.StatusBadRequest, "invalid status")
			return
		}
		request.Status = &status
	}

	updated, err := a.sites.Update(r.Context(), siteID, postgres.SiteUpdateParams{
		Name:    request.Name,
		Domain:  request.Domain,
		RepoURL: request.RepoURL,
		Status:  request.Status,
	})
	if err != nil {
		if errors.Is(err, postgres.ErrSiteNotFound) {
			a.error(w, http.StatusNotFound, "site not found")
			return
		}
		if errors.Is(err, postgres.ErrSiteConflict) {
			a.error(w, http.StatusConflict, "site domain already exists")
			return
		}
		a.error(w, http.StatusInternalServerError, "failed to update site")
		return
	}

	user, _ := userFromContext(r.Context())
	if user != nil {
		if auditErr := a.audit.Log(r.Context(), &user.ID, "site.update", "site", map[string]any{"site_id": updated.ID}); auditErr != nil {
			a.logger.Warn("failed to write audit log", "error", auditErr)
		}
	}

	a.writeJSON(w, http.StatusOK, updated)
}

func (a *API) deleteSite(w http.ResponseWriter, r *http.Request) {
	siteID, err := parseIDParam(r, "siteID")
	if err != nil {
		a.error(w, http.StatusBadRequest, "invalid site id")
		return
	}

	if err := a.sites.Delete(r.Context(), siteID); err != nil {
		if errors.Is(err, postgres.ErrSiteNotFound) {
			a.error(w, http.StatusNotFound, "site not found")
			return
		}
		a.error(w, http.StatusInternalServerError, "failed to delete site")
		return
	}

	user, _ := userFromContext(r.Context())
	if user != nil {
		if auditErr := a.audit.Log(r.Context(), &user.ID, "site.delete", "site", map[string]any{"site_id": siteID}); auditErr != nil {
			a.logger.Warn("failed to write audit log", "error", auditErr)
		}
	}

	w.WriteHeader(http.StatusNoContent)
}

func (a *API) getSiteEnv(w http.ResponseWriter, r *http.Request) {
	siteID, err := parseIDParam(r, "siteID")
	if err != nil {
		a.error(w, http.StatusBadRequest, "invalid site id")
		return
	}

	vars, err := a.env.GetBySiteID(r.Context(), siteID)
	if err != nil {
		if errors.Is(err, postgres.ErrSiteNotFound) {
			a.error(w, http.StatusNotFound, "site not found")
			return
		}
		a.error(w, http.StatusInternalServerError, "failed to load environment variables")
		return
	}

	a.writeJSON(w, http.StatusOK, map[string]any{"items": vars})
}

func (a *API) putSiteEnv(w http.ResponseWriter, r *http.Request) {
	siteID, err := parseIDParam(r, "siteID")
	if err != nil {
		a.error(w, http.StatusBadRequest, "invalid site id")
		return
	}

	var request struct {
		Vars map[string]string `json:"vars"`
	}
	if err := decodeJSON(r, &request); err != nil {
		a.error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if request.Vars == nil {
		request.Vars = map[string]string{}
	}

	updated, err := a.env.ReplaceBySiteID(r.Context(), siteID, request.Vars)
	if err != nil {
		if errors.Is(err, postgres.ErrSiteNotFound) {
			a.error(w, http.StatusNotFound, "site not found")
			return
		}
		a.error(w, http.StatusBadRequest, err.Error())
		return
	}

	user, _ := userFromContext(r.Context())
	if user != nil {
		keys := make([]string, 0, len(updated))
		for _, variable := range updated {
			keys = append(keys, variable.Key)
		}
		if auditErr := a.audit.Log(r.Context(), &user.ID, "env.replace", "env", map[string]any{"site_id": siteID, "keys": keys}); auditErr != nil {
			a.logger.Warn("failed to write audit log", "error", auditErr)
		}
	}

	a.writeJSON(w, http.StatusOK, map[string]any{"items": updated})
}

func (a *API) getBackupConfig(w http.ResponseWriter, r *http.Request) {
	siteID, err := parseIDParam(r, "siteID")
	if err != nil {
		a.error(w, http.StatusBadRequest, "invalid site id")
		return
	}

	backup, err := a.backups.GetBySiteID(r.Context(), siteID)
	if err != nil {
		if errors.Is(err, postgres.ErrBackupNotFound) {
			a.error(w, http.StatusNotFound, "backup config not found")
			return
		}
		a.error(w, http.StatusInternalServerError, "failed to fetch backup config")
		return
	}

	a.writeJSON(w, http.StatusOK, backup)
}

func (a *API) putBackupConfig(w http.ResponseWriter, r *http.Request) {
	siteID, err := parseIDParam(r, "siteID")
	if err != nil {
		a.error(w, http.StatusBadRequest, "invalid site id")
		return
	}

	var request struct {
		Schedule     string            `json:"schedule"`
		TargetType   string            `json:"target_type"`
		TargetConfig map[string]string `json:"target_config"`
	}
	if err := decodeJSON(r, &request); err != nil {
		a.error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	configured, err := a.backups.Configure(r.Context(), siteID, request.Schedule, request.TargetType, request.TargetConfig)
	if err != nil {
		if errors.Is(err, postgres.ErrSiteNotFound) {
			a.error(w, http.StatusNotFound, "site not found")
			return
		}
		a.error(w, http.StatusBadRequest, err.Error())
		return
	}

	user, _ := userFromContext(r.Context())
	if user != nil {
		if auditErr := a.audit.Log(r.Context(), &user.ID, "backup.configure", "backup", map[string]any{"site_id": siteID, "target_type": configured.TargetType}); auditErr != nil {
			a.logger.Warn("failed to write audit log", "error", auditErr)
		}
	}

	a.writeJSON(w, http.StatusOK, configured)
}

func (a *API) runBackup(w http.ResponseWriter, r *http.Request) {
	siteID, err := parseIDParam(r, "siteID")
	if err != nil {
		a.error(w, http.StatusBadRequest, "invalid site id")
		return
	}

	updated, err := a.backups.RunNow(r.Context(), siteID)
	if err != nil {
		if errors.Is(err, postgres.ErrBackupNotFound) {
			a.error(w, http.StatusNotFound, "backup config not found")
			return
		}
		if errors.Is(err, postgres.ErrSiteNotFound) {
			a.error(w, http.StatusNotFound, "site not found")
			return
		}
		a.error(w, http.StatusBadRequest, err.Error())
		return
	}

	user, _ := userFromContext(r.Context())
	if user != nil {
		if auditErr := a.audit.Log(r.Context(), &user.ID, "backup.run", "backup", map[string]any{"site_id": siteID, "status": updated.Status}); auditErr != nil {
			a.logger.Warn("failed to write audit log", "error", auditErr)
		}
	}

	a.writeJSON(w, http.StatusAccepted, updated)
}

func (a *API) restoreBackup(w http.ResponseWriter, r *http.Request) {
	siteID, err := parseIDParam(r, "siteID")
	if err != nil {
		a.error(w, http.StatusBadRequest, "invalid site id")
		return
	}

	var request struct {
		Source string `json:"source"`
	}
	if err := decodeJSON(r, &request); err != nil {
		a.error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	updated, err := a.backups.Restore(r.Context(), siteID, request.Source)
	if err != nil {
		if errors.Is(err, postgres.ErrBackupNotFound) {
			a.error(w, http.StatusNotFound, "backup config not found")
			return
		}
		if errors.Is(err, postgres.ErrSiteNotFound) {
			a.error(w, http.StatusNotFound, "site not found")
			return
		}
		a.error(w, http.StatusBadRequest, err.Error())
		return
	}

	user, _ := userFromContext(r.Context())
	if user != nil {
		if auditErr := a.audit.Log(r.Context(), &user.ID, "backup.restore", "backup", map[string]any{"site_id": siteID}); auditErr != nil {
			a.logger.Warn("failed to write audit log", "error", auditErr)
		}
	}

	a.writeJSON(w, http.StatusAccepted, updated)
}

func (a *API) getSSL(w http.ResponseWriter, r *http.Request) {
	siteID, err := parseIDParam(r, "siteID")
	if err != nil {
		a.error(w, http.StatusBadRequest, "invalid site id")
		return
	}

	cert, err := a.ssl.GetBySiteID(r.Context(), siteID)
	if err != nil {
		if errors.Is(err, postgres.ErrSSLCertNotFound) {
			a.error(w, http.StatusNotFound, "ssl cert not found")
			return
		}
		a.error(w, http.StatusInternalServerError, "failed to fetch ssl status")
		return
	}

	a.writeJSON(w, http.StatusOK, cert)
}

func (a *API) issueSSL(w http.ResponseWriter, r *http.Request) {
	siteID, err := parseIDParam(r, "siteID")
	if err != nil {
		a.error(w, http.StatusBadRequest, "invalid site id")
		return
	}

	cert, err := a.ssl.Issue(r.Context(), siteID)
	if err != nil {
		if errors.Is(err, postgres.ErrSiteNotFound) {
			a.error(w, http.StatusNotFound, "site not found")
			return
		}
		a.error(w, http.StatusBadRequest, err.Error())
		return
	}

	user, _ := userFromContext(r.Context())
	if user != nil {
		if auditErr := a.audit.Log(r.Context(), &user.ID, "ssl.issue", "ssl", map[string]any{"site_id": siteID, "status": cert.Status}); auditErr != nil {
			a.logger.Warn("failed to write audit log", "error", auditErr)
		}
	}

	a.writeJSON(w, http.StatusAccepted, cert)
}

func (a *API) triggerDeploy(w http.ResponseWriter, r *http.Request) {
	siteID, err := parseIDParam(r, "siteID")
	if err != nil {
		a.error(w, http.StatusBadRequest, "invalid site id")
		return
	}

	deployRecord, err := a.deploys.Trigger(r.Context(), siteID)
	if err != nil {
		if errors.Is(err, postgres.ErrSiteNotFound) {
			a.error(w, http.StatusNotFound, "site not found")
			return
		}
		a.error(w, http.StatusInternalServerError, "failed to trigger deploy")
		return
	}

	user, _ := userFromContext(r.Context())
	if user != nil {
		if auditErr := a.audit.Log(r.Context(), &user.ID, "deploy.trigger", "deploy", map[string]any{"site_id": siteID, "deploy_id": deployRecord.ID}); auditErr != nil {
			a.logger.Warn("failed to write audit log", "error", auditErr)
		}
	}

	a.writeJSON(w, http.StatusAccepted, deployRecord)
}

func (a *API) listDeploys(w http.ResponseWriter, r *http.Request) {
	siteID, err := parseIDParam(r, "siteID")
	if err != nil {
		a.error(w, http.StatusBadRequest, "invalid site id")
		return
	}

	deploys, err := a.deploys.ListBySite(r.Context(), siteID)
	if err != nil {
		a.error(w, http.StatusInternalServerError, "failed to list deploys")
		return
	}

	a.writeJSON(w, http.StatusOK, map[string]any{"items": deploys})
}

func (a *API) getDeployLogs(w http.ResponseWriter, r *http.Request) {
	deployID, err := parseIDParam(r, "deployID")
	if err != nil {
		a.error(w, http.StatusBadRequest, "invalid deploy id")
		return
	}

	deployRecord, err := a.deploys.GetByID(r.Context(), deployID)
	if err != nil {
		if errors.Is(err, postgres.ErrDeployNotFound) {
			a.error(w, http.StatusNotFound, "deploy not found")
			return
		}
		a.error(w, http.StatusInternalServerError, "failed to fetch deploy")
		return
	}

	if deployRecord.LogPath == "" {
		a.error(w, http.StatusNotFound, "deploy log not available")
		return
	}

	data, err := os.ReadFile(deployRecord.LogPath)
	if err != nil {
		a.error(w, http.StatusInternalServerError, "failed to read deploy log")
		return
	}

	a.writeJSON(w, http.StatusOK, map[string]any{
		"deploy_id": deployRecord.ID,
		"log":       string(data),
	})
}

func (a *API) rollbackDeploy(w http.ResponseWriter, r *http.Request) {
	deployID, err := parseIDParam(r, "deployID")
	if err != nil {
		a.error(w, http.StatusBadRequest, "invalid deploy id")
		return
	}

	rolledBack, err := a.deploys.RollbackToDeploy(r.Context(), deployID)
	if err != nil {
		if errors.Is(err, postgres.ErrDeployNotFound) {
			a.error(w, http.StatusNotFound, "deploy not found")
			return
		}
		a.error(w, http.StatusBadRequest, err.Error())
		return
	}

	user, _ := userFromContext(r.Context())
	if user != nil {
		if auditErr := a.audit.Log(r.Context(), &user.ID, "deploy.rollback", "deploy", map[string]any{"deploy_id": deployID}); auditErr != nil {
			a.logger.Warn("failed to write audit log", "error", auditErr)
		}
	}

	a.writeJSON(w, http.StatusOK, rolledBack)
}

func (a *API) writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if payload == nil {
		return
	}
	_ = json.NewEncoder(w).Encode(payload)
}

func (a *API) error(w http.ResponseWriter, status int, message string) {
	a.writeJSON(w, status, map[string]string{"error": message})
}

func decodeJSON(r *http.Request, dest any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dest); err != nil {
		return err
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return errors.New("multiple json values are not allowed")
	}

	return nil
}

func parseIDParam(r *http.Request, key string) (int64, error) {
	value := chi.URLParam(r, key)
	return strconv.ParseInt(value, 10, 64)
}

func isValidRuntime(runtime string) bool {
	return runtime == "php" || runtime == "node" || runtime == "static"
}

func buildRootPath(basePath, name string) string {
	normalized := slugify(name)
	if normalized == "" {
		normalized = "site"
	}
	return filepath.Join(basePath, normalized)
}

var nonSlugChars = regexp.MustCompile(`[^a-z0-9-]+`)

func slugify(input string) string {
	normalized := strings.ToLower(strings.TrimSpace(input))
	normalized = strings.ReplaceAll(normalized, " ", "-")
	normalized = nonSlugChars.ReplaceAllString(normalized, "")
	normalized = strings.Trim(normalized, "-")
	return normalized
}

type contextKey string

const userContextKey = contextKey("user")

func withUser(ctx context.Context, user model.User) context.Context {
	return context.WithValue(ctx, userContextKey, user)
}

func userFromContext(ctx context.Context) (*model.User, bool) {
	user, ok := ctx.Value(userContextKey).(model.User)
	if !ok {
		return nil, false
	}
	return &user, true
}
