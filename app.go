package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/soldercodedev/tap_client/internal/portal"
	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// Version is the client version, overridable at build time:
//
//	wails build -ldflags "-X main.Version=1.0.0-beta.6"
var Version = "0.1.0-dev"

// App is the Wails backend bound to the frontend.
type App struct {
	ctx context.Context
	cfg *configStore

	mu           sync.Mutex
	lastManifest portal.Manifest
	lastMe       portal.MeResponse
	connected    bool
	lastErr      string
}

// State is the full snapshot the UI renders. Returned by GetState.
type State struct {
	ClientVersion     string `json:"clientVersion"`
	ClientLatest      string `json:"clientLatest"`
	ClientUpdateAvail bool   `json:"clientUpdateAvail"`

	ServerURL   string `json:"serverURL"`
	LoggedIn    bool   `json:"loggedIn"`
	UserName    string `json:"userName"`
	BetaAllowed bool   `json:"betaAllowed"`
	Connected   bool   `json:"connected"`

	WoWPath      string `json:"wowPath"`
	WoWPathValid bool   `json:"wowPathValid"`
	AddonsDir    string `json:"addonsDir"`

	AddonInstalled   string `json:"addonInstalled"`
	AddonLatest      string `json:"addonLatest"`
	AddonUpdateAvail bool   `json:"addonUpdateAvail"`
	Changelog        string `json:"changelog"` // markdown for the pending build, shown as "What's new"

	ShareLogs         bool   `json:"shareLogs"`
	SavedVarsFound    bool   `json:"savedVarsFound"`
	SavedVarsModified string `json:"savedVarsModified"`
	LastLogUpload     string `json:"lastLogUpload"`
	UploadCount       int    `json:"uploadCount"`
	RunsShared        int    `json:"runsShared"`

	StatusMessage string `json:"statusMessage"`
}

// Result is a simple ok/message envelope for actions.
type Result struct {
	OK      bool   `json:"ok"`
	Message string `json:"message"`
}

func NewApp() *App { return &App{} }

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	cleanupOldBinary()

	cs, err := loadConfig()
	if err != nil {
		a.lastErr = "config: " + err.Error()
	}
	a.cfg = cs

	// First run: auto-detect the WoW path if we don't have one.
	if a.cfg.get().WoWPath == "" {
		if p := detectWoWPath(); p != "" {
			_ = a.cfg.update(func(c *Config) { c.WoWPath = p })
		}
	}

	// Poll the portal on launch and every 5 minutes so addon + client update availability stays
	// current without the user clicking "Check for updates".
	go func() {
		a.Refresh()
		t := time.NewTicker(5 * time.Minute)
		defer t.Stop()
		for range t.C {
			a.Refresh()
		}
	}()

	// Separately, share the run log automatically once an hour - but only when it has actually
	// changed since the last upload (sha256 change-detection) and only if the user opted in.
	go func() {
		time.Sleep(30 * time.Second) // one opportunistic pass shortly after launch
		a.autoShareLog()
		t := time.NewTicker(1 * time.Hour)
		defer t.Stop()
		for range t.C {
			a.autoShareLog()
		}
	}()
}

// GetState composes the UI snapshot from config + the last fetched manifest/identity.
func (a *App) GetState() State {
	cfg := a.cfg.get()
	a.mu.Lock()
	m := a.lastManifest
	me := a.lastMe
	connected := a.connected
	statusErr := a.lastErr
	a.mu.Unlock()

	retail := cfg.WoWPath
	valid := isRetailDir(retail)
	installed := ""
	sv := ""
	svMod := ""
	if valid {
		installed = installedAddonVersion(retail)
		if sv = newestSavedVariables(retail); sv != "" {
			if fi, err := os.Stat(sv); err == nil {
				svMod = fi.ModTime().Format("2006-01-02 15:04")
			}
		}
	}

	return State{
		ClientVersion:     Version,
		ClientLatest:      m.Client.Version,
		ClientUpdateAvail: updateAvailable(m.Client.Version, Version),
		ServerURL:         cfg.ServerURL,
		LoggedIn:          cfg.AuthToken != "",
		UserName:          cfg.UserName,
		BetaAllowed:       me.BetaAllowed,
		Connected:         connected,
		WoWPath:           retail,
		WoWPathValid:      valid,
		AddonsDir:         addonsDir(retail),
		AddonInstalled:    installed,
		AddonLatest:       m.Addon.Version,
		AddonUpdateAvail:  updateAvailable(m.Addon.Version, installed),
		Changelog:         m.Addon.Changelog,
		ShareLogs:         cfg.ShareLogs,
		SavedVarsFound:    sv != "",
		SavedVarsModified: svMod,
		LastLogUpload:     cfg.LastLogUpload,
		UploadCount:       me.UploadCount,
		RunsShared:        me.RunsShared,
		StatusMessage:     statusErr,
	}
}

// Refresh fetches the manifest (public) and, when signed in, the identity.
func (a *App) Refresh() Result {
	cfg := a.cfg.get()
	p := newPortal(cfg.ServerURL, cfg.AuthToken)

	// The manifest is public, so fetch it even before sign-in. That keeps the latest version and
	// update availability visible whether or not the tester is logged in.
	m, err := p.Manifest()
	if err != nil {
		a.setConn(false, err.Error())
		return Result{false, err.Error()}
	}
	a.mu.Lock()
	a.lastManifest = m
	a.connected = true
	a.lastErr = ""
	a.mu.Unlock()

	// Identity requires a session; refresh it when signed in.
	if cfg.AuthToken != "" {
		if me, err := p.Me(); err == nil {
			a.mu.Lock()
			a.lastMe = me
			a.mu.Unlock()
		} else if err == errUnauthorized {
			a.mu.Lock()
			a.lastMe = portal.MeResponse{}
			a.mu.Unlock()
			a.setConn(true, "Session expired. Sign in again.")
		}
	}

	// Summarize update availability so "Check for updates" gives a useful result.
	installed := ""
	if isRetailDir(cfg.WoWPath) {
		installed = installedAddonVersion(cfg.WoWPath)
	}
	addonUpd := updateAvailable(m.Addon.Version, installed)
	clientUpd := updateAvailable(m.Client.Version, Version)
	switch {
	case addonUpd && clientUpd:
		return Result{true, fmt.Sprintf("Updates available: addon %s, client %s", m.Addon.Version, m.Client.Version)}
	case addonUpd:
		return Result{true, "Addon update available: " + m.Addon.Version}
	case clientUpd:
		return Result{true, "Client update available: " + m.Client.Version}
	default:
		return Result{true, "You are up to date"}
	}
}

func (a *App) setConn(ok bool, msg string) {
	a.mu.Lock()
	a.connected = ok
	a.lastErr = msg
	a.mu.Unlock()
}

// --- settings mutators ---

// SetShareLogs records consent locally + on the server and, when enabling, uploads immediately.
func (a *App) SetShareLogs(b bool) Result {
	if err := a.cfg.update(func(c *Config) { c.ShareLogs = b }); err != nil {
		return Result{false, err.Error()}
	}
	cfg := a.cfg.get()
	if cfg.AuthToken != "" {
		if me, err := newPortal(cfg.ServerURL, cfg.AuthToken).Consent(b); err == nil {
			a.mu.Lock()
			a.lastMe = me
			a.mu.Unlock()
		}
	}
	if b {
		return a.shareLog(true)
	}
	return Result{true, "run-log sharing disabled"}
}

func (a *App) SetWoWPath(p string) Result {
	np := normalizeRetail(p)
	if np == "" {
		return Result{false, "that folder is not a WoW _retail_ install (no Wow.exe / Interface found)"}
	}
	if err := a.cfg.update(func(c *Config) { c.WoWPath = np }); err != nil {
		return Result{false, err.Error()}
	}
	return Result{true, np}
}

// AutoDetectWoW re-runs detection and saves the result.
func (a *App) AutoDetectWoW() Result {
	p := detectWoWPath()
	if p == "" {
		return Result{false, "Couldn't find WoW automatically - use Browse to select your _retail_ folder."}
	}
	if err := a.cfg.update(func(c *Config) { c.WoWPath = p }); err != nil {
		return Result{false, err.Error()}
	}
	return Result{true, p}
}

// BrowseWoW opens a native folder picker and validates the selection.
func (a *App) BrowseWoW() Result {
	dir, err := wruntime.OpenDirectoryDialog(a.ctx, wruntime.OpenDialogOptions{
		Title: "Select your World of Warcraft _retail_ folder",
	})
	if err != nil {
		return Result{false, err.Error()}
	}
	if dir == "" {
		return Result{false, ""} // cancelled
	}
	return a.SetWoWPath(dir)
}

// --- actions ---

// UpdateAddon downloads the latest package, verifies it, and installs it into AddOns.
func (a *App) UpdateAddon() Result {
	cfg := a.cfg.get()
	if !isRetailDir(cfg.WoWPath) {
		return Result{false, "set a valid WoW path first"}
	}
	a.mu.Lock()
	m := a.lastManifest
	a.mu.Unlock()
	if m.Addon.Version == "" {
		return Result{false, "no addon build published yet"}
	}
	data, err := newPortal(cfg.ServerURL, cfg.AuthToken).DownloadVerified(m.Addon.URL, m.Addon.SHA256)
	if err != nil {
		return Result{false, err.Error()}
	}
	folders, err := extractAddon(data, addonsDir(cfg.WoWPath))
	if err != nil {
		return Result{false, "install: " + err.Error()}
	}
	return Result{true, fmt.Sprintf("Installed %s (%d folders). Type /reload in game to load it.", m.Addon.Version, len(folders))}
}

// UpdateClient downloads the newer client binary, verifies it, and swaps + relaunches.
func (a *App) UpdateClient() Result {
	cfg := a.cfg.get()
	a.mu.Lock()
	m := a.lastManifest
	a.mu.Unlock()
	if !updateAvailable(m.Client.Version, Version) {
		return Result{false, "client is already up to date"}
	}
	data, err := newPortal(cfg.ServerURL, cfg.AuthToken).DownloadVerified(m.Client.URL, m.Client.SHA256)
	if err != nil {
		return Result{false, err.Error()}
	}
	// applySelfUpdate relaunches and exits on success; a return means it failed.
	if err := applySelfUpdate(data); err != nil {
		return Result{false, err.Error()}
	}
	return Result{true, "updating…"}
}

// ShareLogNow uploads the newest run log immediately (manual button), regardless of whether the
// content changed.
func (a *App) ShareLogNow() Result { return a.shareLog(true) }

// autoShareLog is the hourly job: upload only if sharing is on and the run log's sha256 has
// changed since the last upload.
func (a *App) autoShareLog() {
	if a.cfg == nil {
		return
	}
	cfg := a.cfg.get()
	if !cfg.ShareLogs || cfg.AuthToken == "" {
		return
	}
	_ = a.shareLog(false)
}

// shareLog performs the upload. When force is false it skips the upload if the file's sha256
// matches the last uploaded one (nothing new to contribute).
func (a *App) shareLog(force bool) Result {
	cfg := a.cfg.get()
	if !cfg.ShareLogs {
		return Result{false, "run-log sharing is off"}
	}
	if cfg.AuthToken == "" {
		return Result{false, "sign in with Discord first"}
	}
	if !isRetailDir(cfg.WoWPath) {
		return Result{false, "set a valid WoW path first"}
	}
	sv := newestSavedVariables(cfg.WoWPath)
	if sv == "" {
		return Result{false, "no run log found yet - play a key and /reload or log out so WoW saves it"}
	}
	data, err := os.ReadFile(sv)
	if err != nil {
		return Result{false, err.Error()}
	}
	sum := sha256.Sum256(data)
	sha := hex.EncodeToString(sum[:])
	if !force && sha == cfg.LastLogSHA256 {
		return Result{true, "run log unchanged since last share - nothing to upload"}
	}
	if err := newPortal(cfg.ServerURL, cfg.AuthToken).UploadLog(Version, data); err != nil {
		return Result{false, err.Error()}
	}
	now := time.Now().Format("2006-01-02 15:04")
	_ = a.cfg.update(func(c *Config) {
		c.LastLogUpload = now
		c.LastLogSHA256 = sha
	})
	// Refresh identity so the upload count updates in the UI.
	if me, err := newPortal(cfg.ServerURL, cfg.AuthToken).Me(); err == nil {
		a.mu.Lock()
		a.lastMe = me
		a.mu.Unlock()
	}
	return Result{true, "run log shared - thank you!"}
}

// OpenURL opens a link in the default browser.
func (a *App) OpenURL(u string) { wruntime.BrowserOpenURL(a.ctx, u) }
