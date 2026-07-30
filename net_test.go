package main

import "testing"

// artifactURL resolves the manifest's server-relative download path against the configured portal.
// The manifest is server-supplied, so a hostile value must never be able to move the request (and
// with it the Authorization header) to another host.
func TestArtifactURLRejectsOffHostPaths(t *testing.T) {
	p := newPortal("https://tap.soldercode.dev", "secret-token")

	allowed := map[string]string{
		"/download/addon/1.7.1":  "https://tap.soldercode.dev/download/addon/1.7.1",
		"/download/client/1.2.1": "https://tap.soldercode.dev/download/client/1.2.1",
		"/download/x?v=1":        "https://tap.soldercode.dev/download/x?v=1",
	}
	for rel, want := range allowed {
		got, err := p.artifactURL(rel)
		if err != nil {
			t.Errorf("artifactURL(%q) errored: %v", rel, err)
			continue
		}
		if got != want {
			t.Errorf("artifactURL(%q) = %q, want %q", rel, got, want)
		}
	}

	// Each of these, concatenated naively onto the base, extends the URL's AUTHORITY rather than
	// its path - sending the bearer token to a host the portal chose.
	rejected := []string{
		"@evil.example/payload.zip", // userinfo trick: host becomes evil.example
		".evil.example/x",           // host becomes tap.soldercode.dev.evil.example
		"//evil.example/x",          // protocol-relative
		"https://evil.example/x",    // absolute
		"http://evil.example/x",     // absolute, downgraded
		"evil.example/x",            // no leading slash
		"\\\\evil.example\\x",       // backslash authority
		"",                          // empty
		":8080/x",                   // port-only
		"?x=1",                      // query-only, no path
	}
	for _, rel := range rejected {
		if got, err := p.artifactURL(rel); err == nil {
			t.Errorf("artifactURL(%q) = %q with no error, want rejection", rel, got)
		}
	}
}

// A published artifact always carries a checksum. An empty one must fail closed rather than
// silently installing unverified bytes over the running binary.
func TestDownloadVerifiedRequiresChecksum(t *testing.T) {
	p := newPortal("https://tap.soldercode.dev", "secret-token")
	// No network call should happen: the empty checksum is rejected before the request is built.
	if _, err := p.DownloadVerified("/download/client/1.2.1", ""); err == nil {
		t.Fatal("DownloadVerified with an empty checksum returned nil error, want rejection")
	}
}
