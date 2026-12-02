// Package update finds out whether a newer dot! has been released.
//
// It asks GitHub for the latest release of dot! (a public page: only the
// version number and its link are read; nothing about the user is sent,
// and the client names itself just "dot-app"). Nothing is downloaded or
// installed: the app shows that an update exists and links to it.
package update

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Version is this build's version. Release builds set it with
// -ldflags "-X dot/internal/update.Version=0.7.0" (see scripts/).
var Version = "0.6.0"

// latestURL is GitHub's "latest release" for dot!.
const latestURL = "https://api.github.com/repos/anikchand461/dot/releases/latest"

// Release is a published version.
type Release struct {
	Version string // "0.7.0"
	URL     string // its page, with the downloads
}

// Latest asks GitHub for the newest release.
func Latest(ctx context.Context) (Release, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, latestURL, nil)
	if err != nil {
		return Release{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "dot-app")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return Release{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Release{}, fmt.Errorf("GitHub said %s", resp.Status)
	}
	var r struct {
		Tag  string `json:"tag_name"`
		URL  string `json:"html_url"`
		Pre  bool   `json:"prerelease"`
		Draf bool   `json:"draft"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return Release{}, err
	}
	if r.Pre || r.Draf || r.Tag == "" {
		return Release{}, fmt.Errorf("no release")
	}
	return Release{Version: strings.TrimPrefix(r.Tag, "v"), URL: r.URL}, nil
}

// Newer reports whether version a is newer than b ("0.10.0" > "0.9.2").
// Parts that aren't numbers count as 0.
func Newer(a, b string) bool {
	pa, pb := parts(a), parts(b)
	for i := range max(len(pa), len(pb)) {
		x, y := at(pa, i), at(pb, i)
		if x != y {
			return x > y
		}
	}
	return false
}

func parts(v string) []int {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if i := strings.IndexAny(v, "-+ "); i >= 0 { // "0.7.0-beta"
		v = v[:i]
	}
	var out []int
	for _, p := range strings.Split(v, ".") {
		n, _ := strconv.Atoi(p)
		out = append(out, n)
	}
	return out
}

func at(p []int, i int) int {
	if i < len(p) {
		return p[i]
	}
	return 0
}
