package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

const defaultServer = "https://tap.soldercode.dev"

// Config is the persisted client configuration, stored at %APPDATA%/TAP/client-config.json.
type Config struct {
	ServerURL string `json:"serverURL"`

	// Auth: a bearer token issued by the portal after Discord login, plus the display name
	// for the UI. Uploads are attributed server-side by the token, never by the machine.
	AuthToken string `json:"authToken,omitempty"`
	UserName  string `json:"userName,omitempty"`

	WoWPath   string `json:"wowPath"`   // the _retail_ folder
	ShareLogs bool   `json:"shareLogs"` // consent, default false

	LastLogUpload string `json:"lastLogUpload,omitempty"` // human time of last successful share
	LastLogSHA256 string `json:"lastLogSha256,omitempty"` // sha of the last uploaded run log, for hourly change-detection
}

type configStore struct {
	mu   sync.Mutex
	path string
	cfg  Config
}

func configPath() (string, error) {
	base, err := os.UserConfigDir() // %APPDATA% on Windows
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, "TAP")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return filepath.Join(dir, "client-config.json"), nil
}

// loadConfig always returns a usable store, even when the config path cannot be resolved: the
// callers (startup, GetState) dereference it unconditionally, so a nil here would crash the app on
// launch. On a path error the store is in-memory only - settings work for the session but do not
// persist - and the error is surfaced to the caller to show.
func loadConfig() (*configStore, error) {
	path, err := configPath()
	cs := &configStore{path: path, cfg: Config{ServerURL: defaultServer}}
	if err != nil {
		return cs, err
	}
	if b, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(b, &cs.cfg)
	}
	if cs.cfg.ServerURL == "" {
		cs.cfg.ServerURL = defaultServer
	}
	// Tidy a path saved by an older build, which kept the registry's trailing separator.
	if cs.cfg.WoWPath != "" {
		cs.cfg.WoWPath = filepath.Clean(cs.cfg.WoWPath)
	}
	return cs, nil
}

func (cs *configStore) get() Config {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	return cs.cfg
}

func (cs *configStore) update(fn func(*Config)) error {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	fn(&cs.cfg)
	return cs.saveLocked()
}

func (cs *configStore) saveLocked() error {
	b, _ := json.MarshalIndent(cs.cfg, "", "  ")
	tmp := cs.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, cs.path)
}
