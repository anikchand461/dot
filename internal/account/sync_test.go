package account

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"dot/internal/stats"
)

// A restart with nothing new sends nothing; a change since the last send
// is sent, even when it was made in an earlier run.
func TestSyncSendsOnlyChangesAcrossRestarts(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("AppData", filepath.Join(home, "AppData"))
	inner := fakeServer(t)
	defer inner.Close()
	var puts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/me/stats" && r.Method == "PUT" {
			puts.Add(1)
		}
		req, _ := http.NewRequestWithContext(r.Context(), r.Method, inner.URL+r.URL.Path, r.Body)
		req.Header = r.Header
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			http.Error(w, err.Error(), 502)
			return
		}
		defer resp.Body.Close()
		w.WriteHeader(resp.StatusCode)
		buf := make([]byte, 1<<16)
		for {
			n, err := resp.Body.Read(buf)
			w.Write(buf[:n])
			if err != nil {
				break
			}
		}
	}))
	defer srv.Close()
	t.Setenv("DOT_SERVER_URL", srv.URL)
	t.Setenv("DOT_GOOGLE_CLIENT_ID", "test.apps.googleusercontent.com")
	ctx := context.Background()

	stats.OpenAs(t.TempDir(), "")
	if _, err := SignIn(ctx, browser(t, "S")); err != nil {
		t.Fatal(err)
	}
	stats.Add("stroke", 5)
	restart := func() { syncer.sent = loadSent() } // what Start does
	check := func(want int32, when string) {
		t.Helper()
		before := puts.Load()
		if err := syncOnce(ctx, false); err != nil {
			t.Fatal(err)
		}
		if got := puts.Load() - before; got != want {
			t.Errorf("%s: %d sends, want %d", when, got, want)
		}
	}

	restart()
	check(1, "first run, with progress")
	check(0, "nothing new")
	restart()
	check(0, "after a restart with nothing new")
	stats.Add("stroke", 1)
	restart()
	check(1, "after a restart with a change")

	// Another account doesn't take S's fingerprint.
	if _, err := SignIn(ctx, browser(t, "T")); err != nil {
		t.Fatal(err)
	}
	stats.Add("stroke", 2)
	restart()
	check(1, "a new account's first run")
}

func TestRefreshBoardIfStale(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("AppData", filepath.Join(home, "AppData"))
	inner := fakeServer(t)
	defer inner.Close()
	var gets atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/leaderboard" && r.Method == "GET" {
			gets.Add(1)
			w.Header().Set("ETag", `"v1"`)
			json.NewEncoder(w).Encode(Board{Period: "all", Players: 1})
			return
		}
		req, _ := http.NewRequestWithContext(r.Context(), r.Method, inner.URL+r.URL.Path, r.Body)
		req.Header = r.Header
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			http.Error(w, err.Error(), 502)
			return
		}
		defer resp.Body.Close()
		w.WriteHeader(resp.StatusCode)
		buf := make([]byte, 1<<16)
		for {
			n, err := resp.Body.Read(buf)
			w.Write(buf[:n])
			if err != nil {
				break
			}
		}
	}))
	defer srv.Close()
	t.Setenv("DOT_SERVER_URL", srv.URL)
	t.Setenv("DOT_GOOGLE_CLIENT_ID", "test.apps.googleusercontent.com")
	ctx := context.Background()

	stats.OpenAs(t.TempDir(), "")
	if _, err := SignIn(ctx, browser(t, "B")); err != nil {
		t.Fatal(err)
	}

	if err := refreshBoardIfStale(ctx); err != nil {
		t.Fatal(err)
	}
	if got := gets.Load(); got != 1 {
		t.Fatalf("first refresh: %d calls, want 1", got)
	}
	if _, _, ok := SavedBoard("all"); !ok {
		t.Fatal("expected SavedBoard to be populated")
	}

	// Fresh (< 2h): makes 0 calls.
	if err := refreshBoardIfStale(ctx); err != nil {
		t.Fatal(err)
	}
	if got := gets.Load(); got != 1 {
		t.Fatalf("fresh refresh: %d calls, want 1", got)
	}

	// Stale (>= 2h): makes 1 call.
	boards.Lock()
	sb := boards.m["all"]
	sb.At = time.Now().Add(-BoardRefreshEvery - time.Minute)
	boards.m["all"] = sb
	boards.Unlock()

	if err := refreshBoardIfStale(ctx); err != nil {
		t.Fatal(err)
	}
	if got := gets.Load(); got != 2 {
		t.Fatalf("stale refresh: %d calls, want 2", got)
	}
}
