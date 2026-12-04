package cli

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"toa/internal/install"
	"toa/internal/update"
)

const (
	// noUpdateCheckEnv turns off the daily check for a new version.
	noUpdateCheckEnv = "TOA_NO_UPDATE_CHECK"

	updateCheckEvery   = 24 * time.Hour
	updateCheckTimeout = 2 * time.Second
	updateTimeout      = 2 * time.Minute
)

// defaultUpdater returns the hooks that read the release manifest and install
// a release from the website named by TOA_UPDATE_URL or the default one.
func defaultUpdater(getenv func(string) string) (
	latest func(context.Context) (update.Release, error),
	installRelease func(context.Context, update.Release) (install.Result, error),
) {
	base := update.Base(getenv)
	client := &http.Client{Timeout: updateTimeout}

	latest = func(ctx context.Context) (update.Release, error) {
		return update.Latest(ctx, client, base)
	}
	installRelease = func(ctx context.Context, rel update.Release) (install.Result, error) {
		f, ok := rel.FileFor(runtime.GOOS, runtime.GOARCH)
		if !ok {
			return install.Result{}, update.ErrNoBuild
		}
		dir, err := os.MkdirTemp("", "toa-update-")
		if err != nil {
			return install.Result{}, err
		}
		defer os.RemoveAll(dir)

		exe, err := update.Download(ctx, client, base, f, dir)
		if err != nil {
			return install.Result{}, err
		}
		return install.From(exe, rel.Version)
	}
	return latest, installRelease
}

func (a *App) cmdUpdate(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, updateTimeout)
	defer cancel()

	a.writeln(a.t(msgUpdateChecking))
	rel, err := a.latestRelease(ctx)
	if err != nil {
		return errors.New(a.t(msgErrUpdateCheck, err))
	}
	a.saveUpdateCache(rel.Version)

	if _, ok := update.Parse(a.version); !ok {
		a.writeln(a.t(msgUpdateDevBuild, a.version, rel.Version))
	} else if !update.Newer(rel.Version, a.version) {
		a.writeln(a.t(msgUpToDate, a.version))
		return nil
	}

	a.writeln(a.t(msgUpdating, a.version, rel.Version))
	res, err := a.installRelease(ctx, rel)
	if err != nil {
		return errors.New(a.t(msgErrUpdateFailed, err))
	}
	a.writeln(a.t(msgUpdated, rel.Version, res.Exe))
	a.ensureSchedule()
	a.ensureTray(true)
	return nil
}

// notifyUpdate prints a one-line hint when a newer release exists. It asks the
// website at most once a day, briefly, and stays silent on any failure.
func (a *App) notifyUpdate(ctx context.Context) {
	if !a.updateHints || a.latestRelease == nil {
		return
	}
	if _, ok := update.Parse(a.version); !ok {
		return // Development builds are not nagged.
	}

	cache := update.LoadCache(a.updateCachePath())
	if time.Since(cache.CheckedAt) > updateCheckEvery {
		ctx, cancel := context.WithTimeout(ctx, updateCheckTimeout)
		rel, err := a.latestRelease(ctx)
		cancel()
		if err == nil {
			cache.Latest = rel.Version
		}
		// Remember failures too, so an offline machine is not slowed down every run.
		cache.CheckedAt = time.Now()
		_ = update.SaveCache(a.updateCachePath(), cache)
	}

	if update.Newer(cache.Latest, a.version) {
		a.writeln(a.style(styleYellow, "↑") + " " + a.t(msgUpdateAvailable, cache.Latest))
	}
}

func (a *App) saveUpdateCache(latest string) {
	_ = update.SaveCache(a.updateCachePath(), update.Cache{CheckedAt: time.Now(), Latest: latest})
}

func (a *App) updateCachePath() string {
	return filepath.Join(a.store.Root(), "update.json")
}
