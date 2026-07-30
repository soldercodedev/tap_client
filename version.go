package main

import (
	"strconv"
	"strings"
)

// Version comparison for the update checks.
//
// The client used to treat any difference between the published and running version as an update,
// which offered a *downgrade* whenever a locally built binary was newer than what the portal had
// published ("1.2.0 -> 1.1.3, Update client"). Ordering matters, so compare properly.

// semver is the subset of a semantic version that affects precedence. Build metadata is parsed
// off and discarded, since it is explicitly not part of precedence.
type semver struct {
	nums [3]int
	pre  string // prerelease tag without the leading '-', e.g. "beta.6"
}

// parseVersion accepts "1.2.3", "1.2", "v1.2.3-beta.6", "1.0.0-rc.1+build9". It reports false for
// anything it cannot read as a version, which the callers treat as "unknown, fall back".
func parseVersion(v string) (semver, bool) {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, "v")
	if v == "" {
		return semver{}, false
	}
	if i := strings.IndexByte(v, '+'); i >= 0 { // build metadata: ignored for precedence
		v = v[:i]
	}
	var sv semver
	if i := strings.IndexByte(v, '-'); i >= 0 {
		sv.pre = v[i+1:]
		v = v[:i]
	}
	parts := strings.Split(v, ".")
	if len(parts) > 3 {
		return semver{}, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return semver{}, false
		}
		sv.nums[i] = n
	}
	return sv, true
}

// compareVersions returns -1, 0 or 1 for a<b, a==b, a>b.
func compareVersions(a, b semver) int {
	for i := 0; i < 3; i++ {
		if a.nums[i] != b.nums[i] {
			if a.nums[i] < b.nums[i] {
				return -1
			}
			return 1
		}
	}
	return comparePrerelease(a.pre, b.pre)
}

// comparePrerelease implements semver precedence for the prerelease tag: a release outranks any
// prerelease of the same numbers, numeric identifiers compare numerically, numeric sorts below
// alphanumeric, and a shorter identifier list sorts below a longer one that shares its prefix.
func comparePrerelease(a, b string) int {
	if a == b {
		return 0
	}
	if a == "" { // 1.2.0 > 1.2.0-beta.1
		return 1
	}
	if b == "" {
		return -1
	}
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(as) && i < len(bs); i++ {
		if as[i] == bs[i] {
			continue
		}
		an, aerr := strconv.Atoi(as[i])
		bn, berr := strconv.Atoi(bs[i])
		switch {
		case aerr == nil && berr == nil:
			if an < bn {
				return -1
			}
			return 1
		case aerr == nil: // numeric identifiers sort below alphanumeric ones
			return -1
		case berr == nil:
			return 1
		default:
			if as[i] < bs[i] {
				return -1
			}
			return 1
		}
	}
	if len(as) < len(bs) {
		return -1
	}
	if len(as) > len(bs) {
		return 1
	}
	return 0
}

// updateAvailable reports whether `published` is worth offering to someone running `current`:
// true only when it is strictly newer.
//
// Two deliberate fallbacks. An empty `current` means nothing is installed yet, so any published
// version is an install. If either side is unparseable, fall back to "any difference counts", so
// a nonstandard version string can still be updated away from rather than stranding the user.
func updateAvailable(published, current string) bool {
	if published == "" {
		return false
	}
	if current == "" {
		return true
	}
	pv, pok := parseVersion(published)
	cv, cok := parseVersion(current)
	if !pok || !cok {
		return published != current
	}
	return compareVersions(pv, cv) > 0
}
