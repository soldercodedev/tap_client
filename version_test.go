package main

import "testing"

func TestUpdateAvailable(t *testing.T) {
	cases := []struct {
		published, current string
		want               bool
		why                string
	}{
		// The bug this fixes: a locally built client newer than the published one was offered
		// an "update" that would have downgraded it.
		{"1.1.3", "1.2.0", false, "older published version is not an update"},
		{"1.2.0", "1.1.3", true, "newer published version is an update"},
		{"1.2.0", "1.2.0", false, "same version is not an update"},

		// Ordering has to be numeric, not lexical: "1.10.0" > "1.9.0" even though "1.1" < "1.9".
		{"1.10.0", "1.9.0", true, "minor compared numerically"},
		{"1.9.0", "1.10.0", false, "minor compared numerically, reversed"},
		{"2.0.0", "1.99.99", true, "major wins"},
		{"1.2.10", "1.2.9", true, "patch compared numerically"},

		// Prerelease precedence.
		{"1.2.0", "1.2.0-beta.6", true, "release supersedes its own prerelease"},
		{"1.2.0-beta.6", "1.2.0", false, "prerelease does not supersede the release"},
		{"1.2.0-beta.7", "1.2.0-beta.6", true, "prerelease numbering"},
		{"1.2.0-beta.6", "1.2.0-beta.7", false, "prerelease numbering, reversed"},
		{"1.2.0-beta.10", "1.2.0-beta.9", true, "prerelease numbers are numeric, not lexical"},
		{"1.2.0-rc.1", "1.2.0-beta.9", true, "rc outranks beta alphabetically"},
		{"1.2.0-beta.1.2", "1.2.0-beta.1", true, "longer identifier list outranks its prefix"},

		// Shapes the portal and the packer actually produce.
		{"1.0.0-beta.6", "0.1.0-dev", true, "dev build sees a published beta"},
		{"1.7.1", "1.7.0", true, "addon version bump"},
		{"1.2", "1.1.9", true, "two-part version parses"},
		{"v1.3.0", "1.2.0", true, "leading v tolerated"},
		{"1.2.0+build9", "1.2.0", false, "build metadata is not precedence"},

		// Fallbacks.
		{"1.7.1", "", true, "nothing installed means install available"},
		{"", "1.2.0", false, "nothing published means no update"},
		{"", "", false, "neither side known"},
		{"weird-build", "1.2.0", true, "unparseable published falls back to difference"},
		{"1.2.0", "weird-build", true, "unparseable current falls back to difference"},
		{"weird-build", "weird-build", false, "unparseable but identical is not an update"},
	}
	for _, c := range cases {
		if got := updateAvailable(c.published, c.current); got != c.want {
			t.Errorf("updateAvailable(%q, %q) = %v, want %v (%s)", c.published, c.current, got, c.want, c.why)
		}
	}
}

func TestCompareVersionsIsAntisymmetric(t *testing.T) {
	versions := []string{
		"0.1.0-dev", "1.0.0-beta.6", "1.0.0-rc.1", "1.0.0", "1.1.3", "1.2.0", "1.9.0", "1.10.0", "2.0.0",
	}
	for i, a := range versions {
		av, ok := parseVersion(a)
		if !ok {
			t.Fatalf("parseVersion(%q) failed", a)
		}
		for j, b := range versions {
			bv, ok := parseVersion(b)
			if !ok {
				t.Fatalf("parseVersion(%q) failed", b)
			}
			got := compareVersions(av, bv)
			want := 0
			if i < j {
				want = -1
			} else if i > j {
				want = 1
			}
			if got != want {
				t.Errorf("compareVersions(%q, %q) = %d, want %d (list order is ascending)", a, b, got, want)
			}
		}
	}
}
