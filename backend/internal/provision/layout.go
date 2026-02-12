package provision

import (
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
)

type SiteLayout struct {
	BasePath     string
	ReleasesPath string
	CurrentPath  string
	SharedPath   string
	LogsPath     string
}

func BuildSiteLayout(siteName string) SiteLayout {
	base := filepath.Join("/var/www/panel/sites", siteName)
	return SiteLayout{
		BasePath:     base,
		ReleasesPath: filepath.Join(base, "releases"),
		CurrentPath:  filepath.Join(base, "current"),
		SharedPath:   filepath.Join(base, "shared"),
		LogsPath:     filepath.Join("/var/log/panel", siteName),
	}
}

func EnsureSiteLayout(layout SiteLayout) error {
	paths := []string{layout.BasePath, layout.ReleasesPath, layout.SharedPath, layout.LogsPath}
	for _, path := range paths {
		if err := os.MkdirAll(path, 0o750); err != nil {
			return fmt.Errorf("create directory %s: %w", path, err)
		}
	}

	if _, err := os.Lstat(layout.CurrentPath); err != nil {
		if os.IsNotExist(err) {
			if err := os.Symlink(layout.SharedPath, layout.CurrentPath); err != nil {
				return fmt.Errorf("create initial current symlink: %w", err)
			}
			return nil
		}
		return fmt.Errorf("check current symlink: %w", err)
	}

	return nil
}

func EnsureOwnership(layout SiteLayout, unixUser string) error {
	account, err := user.Lookup(unixUser)
	if err != nil {
		return fmt.Errorf("lookup user %s: %w", unixUser, err)
	}

	uid, err := strconv.Atoi(account.Uid)
	if err != nil {
		return fmt.Errorf("parse uid: %w", err)
	}

	gid, err := strconv.Atoi(account.Gid)
	if err != nil {
		return fmt.Errorf("parse gid: %w", err)
	}

	paths := []string{layout.BasePath, layout.ReleasesPath, layout.SharedPath, layout.LogsPath}
	for _, root := range paths {
		err := filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if err := os.Chown(path, uid, gid); err != nil {
				return err
			}
			return nil
		})
		if err != nil {
			return fmt.Errorf("apply ownership on %s: %w", root, err)
		}
	}

	return nil
}
