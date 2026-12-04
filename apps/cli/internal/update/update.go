// Package update finds, downloads and verifies toa releases published on the
// toa website.
package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"toa/internal/atomicfile"
)

// DefaultBase is the website that publishes releases; the TOA_UPDATE_URL
// environment variable overrides it, e.g. for a mirror or a test server.
const DefaultBase = "https://toa-switch.pages.dev"

// BaseEnv names the environment variable that overrides [DefaultBase].
const BaseEnv = "TOA_UPDATE_URL"

const (
	manifestPath = "/download/latest.json"
	maxManifest  = 1 << 20
	maxExe       = 128 << 20
	exePerm      = 0o755
	filePerm     = 0o600
)

// ErrNoManifest means the website publishes no readable release manifest.
var ErrNoManifest = errors.New("the website publishes no release information")

// ErrNoBuild means the release has no build for this operating system and CPU.
var ErrNoBuild = errors.New("no build of this release for this computer")

// File is one published executable.
type File struct {
	OS     string `json:"os"`
	Arch   string `json:"arch"`
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

// Release is the content of /download/latest.json.
type Release struct {
	Version string `json:"version"`
	Files   []File `json:"files"`
}

// FileFor returns the build for goos and goarch.
func (r Release) FileFor(goos, goarch string) (File, bool) {
	for _, f := range r.Files {
		if f.OS == goos && f.Arch == goarch {
			return f, true
		}
	}
	return File{}, false
}

// Base returns the website to use: the value of [BaseEnv] if set, else [DefaultBase].
func Base(getenv func(string) string) string {
	if b := strings.TrimSpace(getenv(BaseEnv)); b != "" {
		return strings.TrimRight(b, "/")
	}
	return DefaultBase
}

// Latest fetches the release manifest from base.
func Latest(ctx context.Context, client *http.Client, base string) (Release, error) {
	data, err := get(ctx, client, base+manifestPath, maxManifest)
	if err != nil {
		return Release{}, err
	}

	// The website answers unknown paths with its home page, so check the content.
	var r Release
	if err := json.Unmarshal(data, &r); err != nil {
		return Release{}, ErrNoManifest
	}
	if _, ok := Parse(r.Version); !ok || len(r.Files) == 0 {
		return Release{}, ErrNoManifest
	}
	return r, nil
}

// Download saves f from base into dir, checks its size and SHA-256 against the
// manifest and returns the path of the executable.
func Download(ctx context.Context, client *http.Client, base string, f File, dir string) (string, error) {
	if !strings.HasPrefix(f.Path, "/download/") || strings.Contains(f.Path, "..") {
		return "", fmt.Errorf("unexpected download path %q", f.Path)
	}
	// The CDN keeps files for a few minutes, so right after a release the
	// plain address may still give the previous build while the manifest is
	// already new. A query naming this build is an address the CDN has not
	// cached yet; the website ignores it.
	data, err := get(ctx, client, base+f.Path+"?v="+url.QueryEscape(cacheKey(f.SHA256)), maxExe)
	if err != nil {
		return "", err
	}

	sum := sha256.Sum256(data)
	if got := hex.EncodeToString(sum[:]); !strings.EqualFold(got, f.SHA256) || (f.Size > 0 && int64(len(data)) != f.Size) {
		return "", fmt.Errorf("checksum mismatch for %s; the download was not installed", f.Path)
	}

	dst := filepath.Join(dir, path.Base(f.Path))
	if err := atomicfile.Write(dst, data, exePerm); err != nil {
		return "", err
	}
	return dst, nil
}

// cacheKey is short but unique per build: the start of its SHA-256.
func cacheKey(sha string) string {
	if len(sha) > 16 {
		return sha[:16]
	}
	return sha
}

func get(ctx context.Context, client *http.Client, addr string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, addr, http.NoBody)
	if err != nil {
		return nil, err
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", addr, res.Status)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("GET %s: response too large", addr)
	}
	return data, nil
}

// Version is a parsed toa version: a release tag, plus the number of commits
// after it for a build made with 'git describe'.
type Version struct {
	Major, Minor, Patch, Ahead int
}

var versionPattern = regexp.MustCompile(`^v?(\d+)\.(\d+)\.(\d+)(?:-(\d+)-g[0-9a-f]+)?(?:-dirty)?$`)

// Parse reads "v1.9.0" or "v1.9.0-11-g7a47dd3-dirty"; it reports false for
// anything else, such as "dev".
func Parse(s string) (Version, bool) {
	m := versionPattern.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return Version{}, false
	}
	n := func(s string) int {
		v, _ := strconv.Atoi(s)
		return v
	}
	return Version{Major: n(m[1]), Minor: n(m[2]), Patch: n(m[3]), Ahead: n(m[4])}, true
}

// Compare returns -1, 0 or +1 as v is older than, the same as or newer than w.
func (v Version) Compare(w Version) int {
	for _, d := range [...]int{v.Major - w.Major, v.Minor - w.Minor, v.Patch - w.Patch, v.Ahead - w.Ahead} {
		switch {
		case d < 0:
			return -1
		case d > 0:
			return 1
		}
	}
	return 0
}

// Newer reports whether latest is a newer version than current. It is false
// when either cannot be parsed, so development builds are never nagged.
func Newer(latest, current string) bool {
	l, ok1 := Parse(latest)
	c, ok2 := Parse(current)
	return ok1 && ok2 && l.Compare(c) > 0
}

// Cache remembers the last check so toa asks the website at most once a day.
type Cache struct {
	CheckedAt time.Time `json:"checkedAt"`
	Latest    string    `json:"latest,omitempty"`
}

// LoadCache returns the zero Cache if the file is missing or unreadable.
func LoadCache(file string) Cache {
	var c Cache
	if data, err := os.ReadFile(file); err == nil {
		_ = json.Unmarshal(data, &c)
	}
	return c
}

// SaveCache writes c to file.
func SaveCache(file string, c Cache) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return err
	}
	return atomicfile.Write(file, append(data, '\n'), filePerm)
}
