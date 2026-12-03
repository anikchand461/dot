package ui

import (
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"image"
	"image/color"
	"strings"
	"time"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"golang.org/x/exp/shiny/materialdesign/icons"

	"dot/internal/account"
	"dot/internal/stats"
)

// The account (Sign in with Google, in the avatar menu on Home) and the
// Leaderboard page. Signing in is optional; dot works fully offline.

var (
	gTrophy  = iconGlyph(icons.ActionTrendingUp)
	gAccount = iconGlyph(icons.ActionAccountCircle)
	gRefresh = iconGlyph(icons.NavigationRefresh)
	gSignOut = iconGlyph(icons.ActionExitToApp)
)

// ---- signing in and out ----

// startSignIn opens Google's sign-in in the browser and waits for it in
// the background. While waiting, the avatar menu offers Cancel.
func (a *App) startSignIn() {
	if !account.Available() {
		a.notify("Sign-in isn't set up in this build of dot")
		return
	}
	if a.signCancel != nil {
		return // already waiting
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.signCancel = cancel
	a.notify("Continue in your browser…")
	a.async(func() func() {
		u, err := account.SignIn(ctx, openExternal)
		return func() {
			cancel()
			a.signCancel = nil
			switch {
			case errors.Is(err, context.Canceled):
			case err != nil:
				a.notify(err.Error())
			default:
				a.notify("Signed in as " + displayName(u))
				a.accountChanged()
			}
		}
	})
}

func (a *App) cancelSignIn() {
	if a.signCancel != nil {
		a.signCancel()
	}
}

func (a *App) signOut() {
	account.SignOut()
	a.accountChanged()
	a.notify("Signed out")
}

// accountChanged makes everything that shows the stats read them again:
// another account's (or the guest's) are now in use.
func (a *App) accountChanged() {
	a.homeUI.sumAt, a.statsUI.at, a.levelUI.at = time.Time{}, time.Time{}, time.Time{}
	b := &a.boardUI
	b.have, b.err, b.board = false, "", account.Board{}
	if b.on {
		a.loadBoard(false)
	}
}

func displayName(u account.User) string {
	switch {
	case u.Name != "":
		return u.Name
	case u.Email != "":
		return u.Email
	}
	return "your Google account"
}

// accountItems are the avatar menu's account rows.
func (a *App) accountItems(item func(c *widget.Clickable, g glyph, label string) layout.FlexChild) []layout.FlexChild {
	h := &a.homeUI
	s, in := account.Current()
	var ch []layout.FlexChild
	switch {
	case a.signCancel != nil:
		ch = append(ch, item(&h.avCancel, gClose, "Waiting for the browser… Cancel"))
	case in:
		ch = append(ch, layout.Rigid(func(gtx C) D {
			return layout.Inset{Left: 12, Right: 12, Top: 8, Bottom: 6}.Layout(gtx, func(gtx C) D {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx C) D { return a.text(gtx, displayName(s.User), cText, 13) }),
					layout.Rigid(func(gtx C) D { return a.text(gtx, s.User.Email, cMuted, 12) }),
				)
			})
		}))
		ch = append(ch, item(&h.avSwitch, gAccount, "Switch account…"), item(&h.avSignOut, gSignOut, "Sign out"))
	default:
		ch = append(ch, item(&h.avSignIn, gAccount, "Sign in with Google"))
	}
	return append(ch, item(&h.avBoard, gTrophy, "Leaderboard"))
}

// accountClicks handles the avatar menu's account rows.
func (a *App) accountClicks(gtx C) {
	h := &a.homeUI
	if h.avSignIn.Clicked(gtx) || h.avSwitch.Clicked(gtx) {
		h.avatarMenu = false
		a.startSignIn()
	}
	if h.avCancel.Clicked(gtx) {
		h.avatarMenu = false
		a.cancelSignIn()
	}
	if h.avSignOut.Clicked(gtx) {
		h.avatarMenu = false
		a.signOut()
	}
	if h.avBoard.Clicked(gtx) || h.boardBtn.Clicked(gtx) {
		h.avatarMenu = false
		a.openBoard()
	}
}

// ---- the Leaderboard page ----

type boardState struct {
	on        bool
	list      widget.List
	period    string // "all" or "week"
	board     account.Board
	at        time.Time // when board was fetched
	have      bool
	loading   bool
	err       string
	refreshAt time.Time // the last refresh asked for, to space them out

	backBtn, refreshBtn, signInBtn widget.Clickable
	tabAll, tabWeek                widget.Clickable
}

func (a *App) openBoard() {
	b := &a.boardUI
	b.on = true
	if b.period == "" {
		b.period = "all"
	}
	b.list.Position = layout.Position{}
	a.loadBoard(false)
}

// loadBoard shows the saved board at once, then fetches a fresh one in
// the background (sending the latest stats first, so the user's rank is
// current). refresh is the Refresh button: at most one every 5 seconds.
func (a *App) loadBoard(refresh bool) {
	b := &a.boardUI
	if _, in := account.Current(); !in {
		b.have, b.err = false, ""
		return
	}
	if saved, at, ok := account.SavedBoard(b.period); ok {
		b.board, b.at, b.have = saved, at, true
	} else {
		b.have = false
	}
	if b.loading || refresh && time.Since(b.refreshAt) < 5*time.Second {
		return
	}
	b.refreshAt, b.loading, b.err = time.Now(), true, ""
	period := b.period
	a.async(func() func() {
		ctx, cancel := context.WithTimeout(context.Background(), 75*time.Second)
		defer cancel()
		got, err := account.FetchBoard(ctx, period)
		return func() {
			b.loading = false
			if b.period != period {
				a.loadBoard(false) // the tab changed meanwhile
				return
			}
			switch {
			case errors.Is(err, account.ErrSignedOut):
				a.accountChanged()
				a.notify("Signed out: sign in again to see the leaderboard")
			case err != nil:
				b.err = "Couldn't reach the server"
				if b.have {
					b.err += " · showing the last saved board"
				}
			default:
				b.board, b.at, b.have, b.err = got, time.Now(), true, ""
			}
		}
	})
}

func (a *App) boardClicks(gtx C) {
	b := &a.boardUI
	if b.backBtn.Clicked(gtx) {
		b.on = false
	}
	if b.refreshBtn.Clicked(gtx) {
		if time.Since(b.refreshAt) < 5*time.Second {
			a.notify("Just refreshed")
		} else {
			a.loadBoard(true)
		}
	}
	if b.signInBtn.Clicked(gtx) {
		a.startSignIn()
	}
	for _, t := range []struct {
		c *widget.Clickable
		p string
	}{{&b.tabAll, "all"}, {&b.tabWeek, "week"}} {
		if t.c.Clicked(gtx) && b.period != t.p {
			b.period = t.p
			b.list.Position = layout.Position{}
			a.loadBoard(false)
		}
	}
}

func (a *App) boardView(gtx C) D {
	b := &a.boardUI
	paint.Fill(gtx.Ops, homeBG)
	b.list.Axis = layout.Vertical
	padDp := unit.Dp(40)
	_, in := account.Current()

	rows := []layout.Widget{a.boardHeader}
	switch {
	case !in:
		rows = append(rows, a.boardSignedOut)
	case !b.have && b.loading:
		rows = append(rows, func(gtx C) D { return a.boardNote(gtx, "Loading the leaderboard…") })
	case !b.have:
		rows = append(rows, func(gtx C) D {
			return a.boardNote(gtx, "Couldn't reach the server. Check your connection and press Refresh.")
		})
	case len(b.board.Entries) == 0:
		msg := "No one is on the board yet."
		if b.period == "week" {
			msg = "No one has written this week yet."
		}
		rows = append(rows, func(gtx C) D { return a.boardNote(gtx, msg) })
	default:
		meShown := false
		for _, e := range b.board.Entries {
			e := e
			meShown = meShown || e.IsMe
			rows = append(rows, func(gtx C) D { return a.boardRow(gtx, e) })
		}
		if me := b.board.Me; me != nil && !meShown { // the user, further down
			rows = append(rows, func(gtx C) D {
				return layout.Inset{Top: 4, Bottom: 4}.Layout(gtx, func(gtx C) D {
					return layout.Center.Layout(gtx, func(gtx C) D { return a.text(gtx, "⋯", cMuted, 18) })
				})
			}, func(gtx C) D { return a.boardRow(gtx, *me) })
		}
		if b.board.Me == nil {
			rows = append(rows, func(gtx C) D {
				msg := "Write a little and your place will show here."
				return a.boardNote(gtx, msg)
			})
		}
	}
	rows = append(rows, func(gtx C) D { return D{Size: image.Pt(0, gtx.Dp(40))} })
	return material.List(a.th, &b.list).Layout(gtx, len(rows), func(gtx C, i int) D {
		return layout.Inset{Left: padDp, Right: padDp}.Layout(gtx, func(gtx C) D {
			gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(820))
			return rows[i](gtx)
		})
	})
}

// boardHeader: back, the title and who's signed in, the tabs, Refresh,
// and when the board was fetched.
func (a *App) boardHeader(gtx C) D {
	b := &a.boardUI
	s, in := account.Current()
	return layout.Inset{Top: 26, Bottom: 18}.Layout(gtx, func(gtx C) D {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		m := op.Record(gtx.Ops)
		dims := layout.UniformInset(20).Layout(gtx, func(gtx C) D {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx C) D {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx C) D { return a.flatButton(gtx, &b.backBtn, gLeft, "Home", false) }),
						layout.Rigid(func(gtx C) D { return D{Size: image.Pt(gtx.Dp(20), 0)} }),
						layout.Rigid(func(gtx C) D {
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
								layout.Rigid(func(gtx C) D {
									l := material.H4(a.th, "Leaderboard")
									l.Font.Weight, l.Color = font.Bold, cText
									return l.Layout(gtx)
								}),
								layout.Rigid(func(gtx C) D {
									sub := "Sign in to see where you stand"
									if in {
										sub = "Signed in as " + displayName(s.User)
										if b.have && b.board.Me != nil {
											sub += fmt.Sprintf("  ·  you're #%d", b.board.Me.Rank)
										}
										if b.have && b.board.Players > 0 {
											sub += fmt.Sprintf(" of %d %s", b.board.Players, plural2(b.board.Players, "player", "players"))
											if b.board.Me == nil {
												sub = strings.Replace(sub, " of ", "  ·  ", 1)
											}
										}
									}
									return a.text(gtx, sub, cMuted, 13.5)
								}),
							)
						}),
						layout.Flexed(1, func(gtx C) D { return D{Size: image.Pt(gtx.Constraints.Min.X, 0)} }),
						layout.Rigid(func(gtx C) D {
							if !in {
								return D{}
							}
							label := "Refresh"
							if b.loading {
								label = "Refreshing…"
							}
							return a.flatButton(gtx, &b.refreshBtn, gRefresh, label, false)
						}),
					)
				}),
				layout.Rigid(func(gtx C) D {
					if !in {
						return D{}
					}
					return layout.Inset{Top: 16}.Layout(gtx, func(gtx C) D {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(func(gtx C) D { return a.chip(gtx, &b.tabAll, "All time · XP", b.period == "all") }),
							layout.Rigid(func(gtx C) D { return a.chip(gtx, &b.tabWeek, "This week · time written", b.period == "week") }),
							layout.Flexed(1, func(gtx C) D { return D{Size: image.Pt(gtx.Constraints.Min.X, 0)} }),
							layout.Rigid(func(gtx C) D {
								switch {
								case b.err != "":
									return a.text(gtx, b.err, cDanger, 12.5)
								case b.have:
									return a.text(gtx, "Updated "+updatedAgo(gtx.Now, b.at), cMuted, 12.5)
								}
								return D{}
							}),
						)
					})
				}),
			)
		})
		call := m.Stop()
		r := image.Rectangle{Max: dims.Size}
		rad := gtx.Dp(18)
		paint.FillShape(gtx.Ops, cardBG, clip.UniformRRect(r, rad).Op(gtx.Ops))
		func() {
			defer clip.UniformRRect(r, rad).Push(gtx.Ops).Pop()
			paint.LinearGradientOp{
				Stop1: f32.Pt(0, 0), Color1: withAlpha(hueViolet, 0x38),
				Stop2: f32.Pt(float32(r.Max.X)*0.6, float32(r.Max.Y)), Color2: withAlpha(hueViolet, 0),
			}.Add(gtx.Ops)
			paint.PaintOp{}.Add(gtx.Ops)
		}()
		call.Add(gtx.Ops)
		if b.loading || b.have && gtx.Now.Sub(b.at) < time.Hour {
			gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(30 * time.Second)}) // keep "Updated …" current
		}
		return dims
	})
}

// boardSignedOut invites signing in.
func (a *App) boardSignedOut(gtx C) D {
	b := &a.boardUI
	return layout.Inset{Top: 30}.Layout(gtx, func(gtx C) D {
		return layout.Center.Layout(gtx, func(gtx C) D {
			return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx C) D {
					return a.text(gtx, "Sign in with Google to join the leaderboard.", cText, 16)
				}),
				layout.Rigid(func(gtx C) D {
					return layout.Inset{Top: 6, Bottom: 16}.Layout(gtx, func(gtx C) D {
						return a.text(gtx, "Only your Analytics numbers are shared. Your notebooks never leave this computer.", cMuted, 13)
					})
				}),
				layout.Rigid(func(gtx C) D {
					if a.signCancel != nil {
						return a.text(gtx, "Waiting for the browser…", cMuted, 13)
					}
					return a.gradientButton(gtx, &b.signInBtn, gAccount, "Sign in with Google", hueViolet, huePink)
				}),
			)
		})
	})
}

func (a *App) boardNote(gtx C, msg string) D {
	return layout.Inset{Top: 24, Bottom: 8}.Layout(gtx, func(gtx C) D {
		return layout.Center.Layout(gtx, func(gtx C) D { return a.text(gtx, msg, cMuted, 14) })
	})
}

// medal colours for the top three.
var medals = []color.NRGBA{{0xf5, 0xc5, 0x42, 0xff}, {0xc0, 0xc6, 0xd0, 0xff}, {0xd9, 0x8c, 0x52, 0xff}}

// boardRow is one player: rank, initials, name and level, score.
func (a *App) boardRow(gtx C, e account.Entry) D {
	b := &a.boardUI
	return layout.Inset{Bottom: 8}.Layout(gtx, func(gtx C) D {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		m := op.Record(gtx.Ops)
		dims := layout.Inset{Top: 12, Bottom: 12, Left: 16, Right: 18}.Layout(gtx, func(gtx C) D {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx C) D {
					gtx.Constraints.Min.X = gtx.Dp(46)
					col := cMuted
					if e.Rank >= 1 && e.Rank <= len(medals) {
						col = medals[e.Rank-1]
					}
					l := material.Body1(a.th, fmt.Sprintf("#%d", e.Rank))
					l.Font.Weight, l.Color, l.TextSize = font.Bold, col, unit.Sp(16)
					return l.Layout(gtx)
				}),
				layout.Rigid(func(gtx C) D { return initialsDot(gtx, a, e.Name, gtx.Dp(36)) }),
				layout.Rigid(func(gtx C) D { return D{Size: image.Pt(gtx.Dp(12), 0)} }),
				layout.Flexed(1, func(gtx C) D {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx C) D {
							name := e.Name
							if e.IsMe {
								name += "  (you)"
							}
							l := material.Body1(a.th, name)
							l.Font.Weight, l.Color, l.TextSize, l.MaxLines = font.SemiBold, cText, unit.Sp(15), 1
							return l.Layout(gtx)
						}),
						layout.Rigid(func(gtx C) D {
							return a.text(gtx, fmt.Sprintf("Level %d · %s", e.Level, stats.LevelName(e.Level)), cMuted, 12.5)
						}),
					)
				}),
				layout.Rigid(func(gtx C) D {
					score := stats.Commas(e.XP) + " XP"
					if b.period == "week" {
						score = minutesText(e.WeekSeconds)
					}
					l := material.Body1(a.th, score)
					l.Font.Weight, l.Color, l.TextSize = font.Bold, cText, unit.Sp(15)
					return l.Layout(gtx)
				}),
			)
		})
		call := m.Stop()
		r := image.Rectangle{Max: dims.Size}
		rad := gtx.Dp(14)
		bg := cardBG
		paint.FillShape(gtx.Ops, bg, clip.UniformRRect(r, rad).Op(gtx.Ops))
		if e.IsMe {
			paint.FillShape(gtx.Ops, withAlpha(hueViolet, 0x30), clip.UniformRRect(r, rad).Op(gtx.Ops))
			paint.FillShape(gtx.Ops, hueViolet, clip.Stroke{Path: clip.UniformRRect(r, rad).Path(gtx.Ops), Width: float32(gtx.Dp(1.5))}.Op())
		}
		call.Add(gtx.Ops)
		return dims
	})
}

// initialsDot is a coloured circle with a name's initials (the colour
// comes from the name, so each player keeps theirs).
func initialsDot(gtx C, a *App, name string, sz int) D {
	h := fnv.New32a()
	h.Write([]byte(name))
	hues := []color.NRGBA{hueViolet, huePink, {0x3b, 0x82, 0xf6, 0xff}, {0x10, 0xb9, 0x81, 0xff}, {0xf5, 0x9e, 0x0b, 0xff}, {0x06, 0xb6, 0xd4, 0xff}}
	col := hues[h.Sum32()%uint32(len(hues))]
	r := image.Rectangle{Max: image.Pt(sz, sz)}
	paint.FillShape(gtx.Ops, col, clip.Ellipse(r).Op(gtx.Ops))
	ini := initials(name)
	gtx.Constraints = layout.Exact(r.Max)
	layout.Center.Layout(gtx, func(gtx C) D {
		l := material.Body1(a.th, ini)
		l.Font.Weight, l.Color, l.TextSize = font.Bold, cWhite, unit.Sp(float32(sz)/gtx.Metric.PxPerSp*0.38)
		return l.Layout(gtx)
	})
	return D{Size: r.Max}
}

func initials(name string) string {
	var out []rune
	for _, w := range strings.Fields(name) {
		for _, r := range w {
			out = append(out, r)
			break
		}
		if len(out) == 2 {
			break
		}
	}
	if len(out) == 0 {
		return "?"
	}
	return strings.ToUpper(string(out))
}

func minutesText(sec int64) string {
	m := sec / 60
	if m < 60 {
		return fmt.Sprintf("%d min", m)
	}
	return fmt.Sprintf("%dh %02dm", m/60, m%60)
}

// updatedAgo says how long ago t was: "just now", "5 min ago", "3 h ago".
func updatedAgo(now, t time.Time) string {
	d := now.Sub(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%d min ago", int(d.Minutes()))
	case d < 48*time.Hour:
		return fmt.Sprintf("%d h ago", int(d.Hours()))
	}
	return t.Format("2 Jan")
}
