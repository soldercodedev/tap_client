// Package portal defines the wire contract between this client and the TAP beta portal: the
// version manifest, the identity payload, the desktop login exchange, and the two custom headers
// sent with a run-log upload.
//
// These types are duplicated on the server side. That is deliberate - it is an API contract, so
// each side owns its own copy and neither can break the other's build. Fields are additive in
// practice: an unknown field decodes to nothing rather than failing, so a server that grows a new
// field does not require a client release.
package portal

// Header names the client sets on a run-log upload.
const (
	// LogSHAHeader carries the client-computed SHA-256 of the uploaded run log so the server can
	// verify the payload was not truncated or altered in transit.
	LogSHAHeader = "X-Log-SHA256"
	// ClientVersionHeader carries the desktop client version, for attribution.
	ClientVersionHeader = "X-Client-Version"
)

// Artifact describes one published, downloadable artifact (an addon zip or a client binary).
type Artifact struct {
	Version   string `json:"version"`             // e.g. "1.2.0"
	File      string `json:"file"`                // basename, e.g. "TwistedsAddonPlatform-1.7.1.zip"
	URL       string `json:"url"`                 // server-relative download path
	SHA256    string `json:"sha256"`              // lowercase hex; verified before anything is written
	Size      int64  `json:"size"`                // bytes
	Changelog string `json:"changelog,omitempty"` // markdown, shown as "What's new"
	Published string `json:"published"`           // RFC3339
}

// Manifest is the portal's /api/manifest response. The client reads the Addon slot to install the
// platform and the Client slot to update itself; Installer is offered on the website only.
type Manifest struct {
	Addon     Artifact `json:"addon"`
	Client    Artifact `json:"client"`
	Installer Artifact `json:"installer"`
}

// MeResponse is the /api/me payload: the authenticated user's identity, beta and consent state,
// and their run-log contribution totals.
type MeResponse struct {
	Provider    string `json:"provider"`
	Username    string `json:"username"`
	Avatar      string `json:"avatar,omitempty"`
	Role        string `json:"role"` // "tester" | "admin"
	BetaAllowed bool   `json:"betaAllowed"`
	ShareLogs   bool   `json:"shareLogs"`

	UploadCount int    `json:"uploadCount"`          // distinct logs shared
	RunsShared  int    `json:"runsShared"`           // distinct runs shared, de-duplicated
	LastUpload  string `json:"lastUpload,omitempty"` // RFC3339

	AddonVersion   string `json:"addonVersion,omitempty"`
	ClientVersion  string `json:"clientVersion,omitempty"`
	AddonChangelog string `json:"addonChangelog,omitempty"`
}

// ExchangeResponse is returned when the desktop client redeems its one-time login code: the
// bearer token to store, plus an initial identity snapshot so the UI has something to show
// immediately.
type ExchangeResponse struct {
	Token string     `json:"token"`
	Me    MeResponse `json:"me"`
}
