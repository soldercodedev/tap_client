package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/soldercodedev/tap_client/internal/portal"
)

// TestClientE2E exercises the real client pipeline (login → manifest → verified download →
// extract → read installed version → locate + upload run log) against a live portal. It is
// skipped unless TAP_E2E_SERVER is set, so it never runs in a normal `go test`.
//
// The portal must be started with DEV_AUTH=1 (so the test can mint a bearer without Discord),
// or a pre-issued token can be supplied via TAP_E2E_TOKEN.
//
//	TAP_E2E_SERVER=http://127.0.0.1:8099 go test ./client -run E2E -v
func TestClientE2E(t *testing.T) {
	server := os.Getenv("TAP_E2E_SERVER")
	if server == "" {
		t.Skip("set TAP_E2E_SERVER to run the client integration test")
	}
	server = strings.TrimRight(server, "/")
	token := devDesktopToken(t, server)
	p := newPortal(server, token)

	// identity: the dev-auth user is beta-allowed
	me, err := p.Me()
	if err != nil {
		t.Fatalf("me: %v", err)
	}
	if !me.BetaAllowed {
		t.Fatal("expected dev-auth user to be beta-allowed")
	}

	m, err := p.Manifest()
	if err != nil {
		t.Fatalf("manifest: %v", err)
	}
	if m.Addon.Version == "" {
		t.Fatal("no addon published on the server")
	}
	t.Logf("latest addon = %s (%s)", m.Addon.Version, m.Addon.SHA256[:12])

	// verified download
	data, err := p.DownloadVerified(m.Addon.URL, m.Addon.SHA256)
	if err != nil {
		t.Fatalf("download+verify: %v", err)
	}

	// a wrong checksum must be rejected
	if _, err := p.DownloadVerified(m.Addon.URL, "deadbeef"); err == nil {
		t.Fatal("expected checksum mismatch to fail, got nil")
	}

	// extract into a fake retail install
	retail := t.TempDir()
	addons := addonsDir(retail)
	folders, err := extractAddon(data, addons)
	if err != nil {
		t.Fatalf("extract: %v", err)
	}
	if len(folders) != 6 {
		t.Fatalf("expected 6 addon folders, got %d: %v", len(folders), folders)
	}
	if !isRetailDir(retail) {
		t.Fatal("extracted install not recognised as retail (no Interface dir?)")
	}

	// installed version read from the deployed TAP hub must equal the published version
	if got := installedAddonVersion(retail); got != m.Addon.Version {
		t.Fatalf("installed version = %q, want %q", got, m.Addon.Version)
	}

	// run-log discovery + upload
	svDir := filepath.Join(retail, "WTF", "Account", "354264231#1", "SavedVariables")
	if err := os.MkdirAll(svDir, 0o755); err != nil {
		t.Fatal(err)
	}
	svFile := filepath.Join(svDir, "TAP_MythicLedger.lua")
	sample := []byte(`TAP_MythicLedgerDB = { ["runs"] = { { ["id"] = "run-1721160000-7" } } }`)
	if err := os.WriteFile(svFile, sample, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := newestSavedVariables(retail); got != svFile {
		t.Fatalf("newestSavedVariables = %q, want %q", got, svFile)
	}
	if err := p.UploadLog("0.1.0-test", sample); err != nil {
		t.Fatalf("upload log: %v", err)
	}
	// re-upload identical content: server de-dupes but still returns success.
	if err := p.UploadLog("0.1.0-test", sample); err != nil {
		t.Fatalf("re-upload log: %v", err)
	}

	// a payload whose X-Log-SHA256 doesn't match the body must be rejected.
	if code := rawUpload(t, server, token, sample, "deadbeef"); code == http.StatusOK {
		t.Fatal("expected bad X-Log-SHA256 to be rejected")
	}

	t.Log("client pipeline OK: login, manifest, verified download, extract, version read, log upload + dedupe + sha reject")
}

// devDesktopToken performs the desktop dev-auth handshake (no browser) to obtain a bearer.
// If TAP_E2E_TOKEN is set it is used directly instead.
func devDesktopToken(t *testing.T, server string) string {
	t.Helper()
	if tok := os.Getenv("TAP_E2E_TOKEN"); tok != "" {
		return tok
	}
	verifier := randHex(32)
	sum := sha256.Sum256([]byte(verifier))
	challenge := hex.EncodeToString(sum[:])

	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	loginURL := server + "/auth/discord/login?client=desktop&cb=" +
		url.QueryEscape("http://127.0.0.1:1/done") + "&challenge=" + challenge +
		"&subject=e2e&username=E2E"
	resp, err := client.Get(loginURL)
	if err != nil {
		t.Fatalf("dev login: %v", err)
	}
	resp.Body.Close()
	loc := resp.Header.Get("Location")
	if loc == "" {
		t.Skip("server is not in DEV_AUTH mode and no TAP_E2E_TOKEN provided")
	}
	i := strings.Index(loc, "code=")
	if i < 0 {
		t.Fatalf("no code in redirect: %s", loc)
	}
	code := loc[i+len("code="):]

	body, _ := json.Marshal(map[string]string{"code": code, "verifier": verifier})
	r2, err := http.Post(server+"/auth/desktop/exchange", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("exchange: %v", err)
	}
	defer r2.Body.Close()
	if r2.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(r2.Body)
		t.Fatalf("exchange %d: %s", r2.StatusCode, b)
	}
	var out portal.ExchangeResponse
	if err := json.NewDecoder(r2.Body).Decode(&out); err != nil {
		t.Fatalf("decode exchange: %v", err)
	}
	return out.Token
}

// rawUpload posts a run log with a caller-chosen X-Log-SHA256 and returns the status code.
func rawUpload(t *testing.T, server, token string, data []byte, sha string) int {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPost, server+"/api/logs", bytes.NewReader(data))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set(portal.LogSHAHeader, sha)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("raw upload: %v", err)
	}
	defer resp.Body.Close()
	return resp.StatusCode
}
