package ui

import (
	"context"
	"sync"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"

	"dot/internal/settings"
	"dot/internal/stats"
	"dot/internal/update"
)

// Update checks: a few seconds after start, then once a day, dot! asks
// GitHub for its latest release. If it's newer, Home shows an Update
// button, the menu says so, and a card slides in once. Nothing is
// downloaded by itself; the button opens the release page. Checks can be
// turned off in the menu.

// updates is shared by every window.
var updates = struct {
	sync.Mutex
	started  time.Time // when the app started
	checked  time.Time // last check
	checking bool
	latest   update.Release
	newer    bool
	told     string // the version a card was shown for
}{started: time.Now()}

const (
	updateFirst = 5 * time.Second
	updateEvery = 24 * time.Hour
)

// maybeCheckUpdate starts a check when one is due (in the background).
func (a *App) maybeCheckUpdate(gtx C) {
	if a.cfg.NoUpdateCheck {
		return
	}
	updates.Lock()
	due := !updates.checking && gtx.Now.Sub(updates.started) > updateFirst &&
		(updates.checked.IsZero() || gtx.Now.Sub(updates.checked) > updateEvery)
	if due {
		updates.checking = true
	}
	updates.Unlock()
	if due {
		a.checkUpdate(false)
	} else if updates.checked.IsZero() {
		gtx.Execute(op.InvalidateCmd{At: updates.started.Add(updateFirst + time.Second)}) // wake for the first check
	}
	// Announce a newer version once.
	updates.Lock()
	tell := updates.newer && updates.told != updates.latest.Version
	if tell {
		updates.told = updates.latest.Version
	}
	v := updates.latest.Version
	updates.Unlock()
	if tell {
		if len(a.pops) == 0 {
			a.popAt = gtx.Now
		}
		a.pops = append(a.pops, stats.Badge{ID: "update", Kind: "update",
			Name: "dot! " + v + " is out", Desc: "Get it from the Update button on Home"})
	}
}

// checkUpdate asks GitHub; manual checks say what they found.
func (a *App) checkUpdate(manual bool) {
	a.async(func() func() {
		rel, err := update.Latest(context.Background())
		updates.Lock()
		updates.checking, updates.checked = false, time.Now()
		if err == nil {
			updates.latest, updates.newer = rel, update.Newer(rel.Version, update.Version)
		}
		newer, v := updates.newer, updates.latest.Version
		updates.Unlock()
		return func() {
			if !manual {
				return
			}
			switch {
			case err != nil:
				a.notify("Couldn't check for updates (offline?)")
			case newer:
				a.notify("dot! " + v + " is out · use Update on Home to get it")
			default:
				a.notify("dot! " + update.Version + " is the latest version")
			}
		}
	})
}

// newerRelease is the release to update to, if there is one.
func newerRelease() (update.Release, bool) {
	updates.Lock()
	defer updates.Unlock()
	return updates.latest, updates.newer
}

// updateButton is Home's "Update to 0.7.0" (only when there is one).
func (a *App) updateButton(gtx C, c *widget.Clickable) D {
	rel, ok := newerRelease()
	if !ok {
		return D{}
	}
	return layout.Inset{Right: 10}.Layout(gtx, func(gtx C) D {
		return a.gradientButton(gtx, c, gExport, "Update to "+rel.Version, hueTeal, hueGreen)
	})
}

// toggleUpdateChecks turns automatic checks on or off, and keeps it.
func (a *App) toggleUpdateChecks() {
	a.cfg.NoUpdateCheck = !a.cfg.NoUpdateCheck
	settings.Save(a.collectSettings())
	if a.cfg.NoUpdateCheck {
		a.notify("Automatic update checks off")
	} else {
		a.notify("Automatic update checks on")
	}
}
