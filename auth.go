package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/soldercodedev/tap_client/internal/portal"
	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

const loginTimeout = 3 * time.Minute

// Login runs the desktop OAuth handshake: it opens the system browser to the portal, which
// runs the Discord login and redirects back to a one-shot loopback listener with a one-time
// code. The code is exchanged (with a PKCE verifier) for a bearer token, which is saved.
func (a *App) Login() Result {
	cfg := a.cfg.get()
	base := strings.TrimRight(cfg.ServerURL, "/")
	if base == "" {
		return Result{false, "set a portal URL first"}
	}

	// PKCE: bind the one-time code to a secret only this process knows.
	verifier := randHex(32)
	sum := sha256.Sum256([]byte(verifier))
	challenge := hex.EncodeToString(sum[:])

	// A per-attempt state, carried in the callback URL itself so the portal round-trips it for
	// free (it appends "code=" to whatever cb it was handed). Without it, any page in any browser
	// on this machine could spray the loopback port range with a code of its choosing while the
	// listener is open, and the first arrival would win the buffered channel below.
	state := randHex(16)

	// One-shot loopback listener on an ephemeral port.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return Result{false, "could not start local listener: " + err.Error()}
	}
	port := ln.Addr().(*net.TCPAddr).Port
	codeCh := make(chan string, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("/done", func(w http.ResponseWriter, r *http.Request) {
		// Only accept the callback this attempt asked for; ignore anything else that finds the port.
		if subtle.ConstantTimeCompare([]byte(r.URL.Query().Get("state")), []byte(state)) != 1 {
			http.Error(w, "unexpected callback", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(closeTabHTML))
		select {
		case codeCh <- r.URL.Query().Get("code"):
		default:
		}
	})
	srv := &http.Server{Handler: mux}
	go srv.Serve(ln)
	defer srv.Close()

	cb := fmt.Sprintf("http://127.0.0.1:%d/done?state=%s", port, state)
	loginURL := base + "/auth/discord/login?client=desktop" +
		"&cb=" + url.QueryEscape(cb) +
		"&challenge=" + challenge
	wruntime.BrowserOpenURL(a.ctx, loginURL)

	var code string
	select {
	case code = <-codeCh:
	case <-time.After(loginTimeout):
		return Result{false, "login timed out - please try again"}
	}
	if code == "" {
		return Result{false, "login was cancelled"}
	}

	// Redeem the one-time code for a bearer token.
	resp, err := a.exchange(base, code, verifier)
	if err != nil {
		return Result{false, err.Error()}
	}
	if err := a.cfg.update(func(c *Config) {
		c.AuthToken = resp.Token
		c.UserName = resp.Me.Username
	}); err != nil {
		return Result{false, err.Error()}
	}
	a.Refresh()
	name := resp.Me.Username
	if !resp.Me.BetaAllowed {
		return Result{true, "Signed in as " + name + " - but your account isn't in the beta yet. Join the Discord."}
	}
	return Result{true, "Signed in as " + name}
}

func (a *App) exchange(base, code, verifier string) (portal.ExchangeResponse, error) {
	var out portal.ExchangeResponse
	body, _ := json.Marshal(map[string]string{"code": code, "verifier": verifier})
	req, _ := http.NewRequest(http.MethodPost, base+"/auth/desktop/exchange", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return out, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return out, fmt.Errorf("sign-in failed %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}
	return out, json.NewDecoder(resp.Body).Decode(&out)
}

// Logout revokes the session on the server (best-effort) and clears the local token.
func (a *App) Logout() Result {
	cfg := a.cfg.get()
	if cfg.AuthToken != "" {
		base := strings.TrimRight(cfg.ServerURL, "/")
		req, _ := http.NewRequest(http.MethodPost, base+"/auth/logout", nil)
		req.Header.Set("Authorization", "Bearer "+cfg.AuthToken)
		client := &http.Client{Timeout: 15 * time.Second}
		if resp, err := client.Do(req); err == nil {
			resp.Body.Close()
		}
	}
	_ = a.cfg.update(func(c *Config) {
		c.AuthToken = ""
		c.UserName = ""
	})
	a.setConn(false, "Signed out.")
	a.mu.Lock()
	a.lastMe = portal.MeResponse{}
	a.mu.Unlock()
	return Result{true, "Signed out"}
}

func randHex(n int) string {
	buf := make([]byte, n)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}

const closeTabHTML = `<!doctype html><meta charset="utf-8">
<title>Signed in</title>
<body style="font-family:system-ui;background:#08080A;color:#EBEDF1;display:flex;height:100vh;margin:0;align-items:center;justify-content:center">
<div style="text-align:center">
<div style="font-size:20px;margin-bottom:8px">You're signed in ✓</div>
<div style="color:#8A8F99">You can close this tab and return to the TAP Beta Client.</div>
</div></body>`
