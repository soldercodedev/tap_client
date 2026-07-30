package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/soldercodedev/tap_client/internal/portal"
)

// errUnauthorized signals an expired/rejected session so the UI can prompt a re-login.
var errUnauthorized = fmt.Errorf("session expired - sign in with Discord again")

// Portal is the client's authenticated view of the beta server.
type Portal struct {
	base  string
	token string
	http  *http.Client
}

func newPortal(base, token string) *Portal {
	return &Portal{
		base:  strings.TrimRight(base, "/"),
		token: token,
		http:  &http.Client{Timeout: 5 * time.Minute},
	}
}

func (p *Portal) auth(req *http.Request) {
	if p.token != "" {
		req.Header.Set("Authorization", "Bearer "+p.token)
	}
}

// Me fetches the authenticated identity + beta/consent state from the portal.
func (p *Portal) Me() (portal.MeResponse, error) {
	var me portal.MeResponse
	req, _ := http.NewRequest(http.MethodGet, p.base+"/api/me", nil)
	p.auth(req)
	resp, err := p.http.Do(req)
	if err != nil {
		return me, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return me, errUnauthorized
	}
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return me, fmt.Errorf("server %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}
	return me, json.NewDecoder(resp.Body).Decode(&me)
}

// Consent records the tester's run-log sharing choice on the server (for dashboard
// transparency) and returns the refreshed identity.
func (p *Portal) Consent(share bool) (portal.MeResponse, error) {
	var me portal.MeResponse
	body, _ := json.Marshal(map[string]bool{"share": share})
	req, _ := http.NewRequest(http.MethodPost, p.base+"/api/me/consent", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	p.auth(req)
	resp, err := p.http.Do(req)
	if err != nil {
		return me, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return me, errUnauthorized
	}
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return me, fmt.Errorf("server %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}
	return me, json.NewDecoder(resp.Body).Decode(&me)
}

// Manifest fetches the current version manifest.
func (p *Portal) Manifest() (portal.Manifest, error) {
	var m portal.Manifest
	req, err := http.NewRequest(http.MethodGet, p.base+"/api/manifest", nil)
	if err != nil {
		return m, err
	}
	p.auth(req)
	resp, err := p.http.Do(req)
	if err != nil {
		return m, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return m, errUnauthorized
	}
	if resp.StatusCode == http.StatusForbidden {
		return m, fmt.Errorf("your account is not in the beta yet - join the Discord")
	}
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return m, fmt.Errorf("server %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}
	return m, json.NewDecoder(resp.Body).Decode(&m)
}

// artifactURL turns a server-relative artifact path from the manifest into an absolute URL on the
// configured portal host.
//
// The manifest is server-supplied, so the path is resolved and re-checked rather than concatenated.
// Plain concatenation lets a value like "@evil.example/x" or "//evil.example/x" extend the URL's
// authority instead of its path, which would send the bearer token to another host.
func (p *Portal) artifactURL(relURL string) (string, error) {
	if !strings.HasPrefix(relURL, "/") || strings.HasPrefix(relURL, "//") {
		return "", fmt.Errorf("refusing artifact path %q: not server-relative", relURL)
	}
	base, err := url.Parse(p.base)
	if err != nil {
		return "", fmt.Errorf("bad portal URL %q: %w", p.base, err)
	}
	ref, err := url.Parse(relURL)
	if err != nil {
		return "", fmt.Errorf("bad artifact path %q: %w", relURL, err)
	}
	if ref.Scheme != "" || ref.Host != "" || ref.User != nil {
		return "", fmt.Errorf("refusing artifact path %q: names a host", relURL)
	}
	out := base.ResolveReference(ref)
	if out.Scheme != base.Scheme || out.Host != base.Host {
		return "", fmt.Errorf("refusing artifact path %q: resolves off-host", relURL)
	}
	return out.String(), nil
}

// DownloadVerified downloads a server-relative artifact URL and checks its SHA-256. The client
// download is public; the addon download requires a beta session - both send the bearer token.
// A missing checksum is a hard error: nothing is ever installed unverified.
func (p *Portal) DownloadVerified(relURL, wantSHA string) ([]byte, error) {
	if wantSHA == "" {
		return nil, fmt.Errorf("refusing download: no checksum published for this artifact")
	}
	abs, err := p.artifactURL(relURL)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest(http.MethodGet, abs, nil)
	if err != nil {
		return nil, err
	}
	p.auth(req)
	resp, err := p.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return nil, errUnauthorized
	}
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("download failed %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	got := sha256.Sum256(data)
	if hex.EncodeToString(got[:]) != strings.ToLower(wantSHA) {
		return nil, fmt.Errorf("checksum mismatch - download corrupted, not applying")
	}
	return data, nil
}

// UploadLog posts the raw SavedVariables file to the ingest endpoint, tagged with its SHA-256
// so the server can reject a corrupted upload. Attribution is by the bearer token (the server
// knows which Discord user this is).
func (p *Portal) UploadLog(clientVer string, data []byte) error {
	req, err := http.NewRequest(http.MethodPost, p.base+"/api/logs", bytes.NewReader(data))
	if err != nil {
		return err
	}
	p.auth(req)
	sum := sha256.Sum256(data)
	req.Header.Set(portal.LogSHAHeader, hex.EncodeToString(sum[:]))
	req.Header.Set(portal.ClientVersionHeader, clientVer)
	req.Header.Set("Content-Type", "application/octet-stream")
	resp, err := p.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return errUnauthorized
	}
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("upload failed %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}
	return nil
}
