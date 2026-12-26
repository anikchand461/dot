package ui

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/gpu/headless"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget/material"

	"dot/internal/stats"
)

// Monthly recaps and the year in review: a picture of how a month (or a
// year) went, made by itself once it's over and kept in the notebook
// folder's Recaps folder, ready to share. They can also be seen, and
// saved again, from Analytics.

// The recap is a fixed card, 540 × 690 dp (1080 × 1380 px: compact & punchy),
// with selectable colour themes.
const recapW, recapH = 540, 690

func clampIdx(i, n int) int {
	if i < 0 || i >= n {
		return 0
	}
	return i
}

type recapTheme struct {
	name  string
	bg    color.NRGBA
	card  color.NRGBA
	line  color.NRGBA
	text  color.NRGBA
	muted color.NRGBA
	glow1 color.NRGBA
	glow2 color.NRGBA
	light bool
}

var recapThemes = []recapTheme{
	{name: "Midnight", bg: rgb(0x121318), card: rgb(0x1b1c22), line: rgb(0x2a2b33), text: rgb(0xf1f0f6), muted: rgb(0x9c9bab), glow1: hueViolet, glow2: huePink},
	{name: "Ocean", bg: rgb(0x0d1926), card: rgb(0x142538), line: rgb(0x233b54), text: rgb(0xeef5fc), muted: rgb(0x8ba6c2), glow1: hueBlue, glow2: hueTeal},
	{name: "Forest", bg: rgb(0x0f1f18), card: rgb(0x172e24), line: rgb(0x264738), text: rgb(0xeef7f2), muted: rgb(0x8eb3a2), glow1: hueGreen, glow2: hueTeal},
	{name: "Sunset", bg: rgb(0x1f1318), card: rgb(0x2b1b22), line: rgb(0x422b35), text: rgb(0xfbf0f4), muted: rgb(0xb894a2), glow1: hueOrange, glow2: huePink},
	{name: "Slate", bg: rgb(0x191b22), card: rgb(0x232630), line: rgb(0x343846), text: rgb(0xf1f2f7), muted: rgb(0x9a9fb2), glow1: hueBlue, glow2: hueViolet},
	{name: "Paper", bg: rgb(0xfaf7f2), card: rgb(0xffffff), line: rgb(0xe5dfd5), text: rgb(0x1b1b1e), muted: rgb(0x6a6760), glow1: hueViolet, glow2: hueOrange, light: true},
}

func rcHeat(sec int64, rt recapTheme) color.NRGBA {
	if sec <= 0 {
		return rt.line
	}
	// Blend from soft tint to full theme accent based on writing duration.
	var t float32
	switch {
	case sec >= 3*3600:
		t = 1.0
	case sec >= 3600:
		t = 0.72
	case sec >= 1200:
		t = 0.48
	default:
		t = 0.28
	}
	target := rt.glow1
	if sec >= 3*3600 {
		target = rt.glow2
	}
	return blend(rt.card, target, t)
}

func rcLabel(gtx C, th *material.Theme, s string, col color.NRGBA, size float32, w font.Weight) D {
	l := material.Body1(th, s)
	l.Color, l.TextSize, l.Font.Weight, l.MaxLines = col, unit.Sp(size), w, 1
	return l.Layout(gtx)
}

// recapFile names a recap's picture in the Recaps folder.
func recapFile(r stats.Recap) string {
	if r.Year {
		return r.Key + " Year in review.png"
	}
	return r.Key + " " + r.From.Format("January") + " recap.png"
}

const recapSlideCount = 5

// drawRecap draws recap r as the summary card (in dp, from 0,0) with the default theme.
func drawRecap(gtx C, th *material.Theme, r stats.Recap) D {
	return drawRecapWithTheme(gtx, th, r, recapThemes[0])
}

func drawRecapWithTheme(gtx C, th *material.Theme, r stats.Recap, rt recapTheme) D {
	return drawRecapSlide(gtx, th, r, rt, recapSlideCount-1, false)
}

// drawRecapSlide renders one of the 5 recap story slides (or the share card on slide 4).
// When storyBars is true, thin progress bars are drawn at the top of the card.
func drawRecapSlide(gtx C, th *material.Theme, r stats.Recap, rt recapTheme, slide int, storyBars bool) D {
	return drawRecapSlideAnim(gtx, th, r, rt, slide, slide, 0, 1, storyBars)
}

// drawRecapSlideAnim keeps the card background, progress bars, header and footer
// stationary while smoothly cross-fading and sliding only the inner slide content.
func drawRecapSlideAnim(gtx C, th *material.Theme, r stats.Recap, rt recapTheme, fromSlide, slide, dir int, progress float64, storyBars bool) D {
	w, h := gtx.Dp(recapW), gtx.Dp(recapH)
	gtx.Constraints = layout.Exact(image.Pt(w, h))
	all := image.Rect(0, 0, w, h)
	defer clip.UniformRRect(all, gtx.Dp(28)).Push(gtx.Ops).Pop()
	paint.FillShape(gtx.Ops, rt.bg, clip.Rect(all).Op())
	g1Alpha, g2Alpha := uint8(0x48), uint8(0x36)
	if rt.light {
		g1Alpha, g2Alpha = 0x20, 0x1a
	}
	paint.LinearGradientOp{Stop1: f32.Pt(0, 0), Color1: withAlpha(rt.glow1, g1Alpha), Stop2: f32.Pt(float32(w)*0.55, float32(h)*0.55), Color2: withAlpha(rt.glow1, 0)}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
	paint.LinearGradientOp{Stop1: f32.Pt(float32(w), float32(h)*0.15), Color1: withAlpha(rt.glow2, g2Alpha), Stop2: f32.Pt(float32(w)*0.45, float32(h)*0.75), Color2: withAlpha(rt.glow2, 0)}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
	// Decorative geometric rings (Spotify Wrapped / Duolingo style).
	ringAlpha := uint8(0x16)
	if rt.light {
		ringAlpha = 0x1e
	}
	r1 := image.Rect(w-gtx.Dp(170), -gtx.Dp(60), w+gtx.Dp(70), gtx.Dp(180))
	paint.FillShape(gtx.Ops, withAlpha(rt.glow2, ringAlpha), clip.Stroke{Path: clip.Ellipse(r1).Path(gtx.Ops), Width: float32(gtx.Dp(26))}.Op())
	r2 := image.Rect(-gtx.Dp(90), h-gtx.Dp(190), gtx.Dp(130), h+gtx.Dp(30))
	paint.FillShape(gtx.Ops, withAlpha(rt.glow1, ringAlpha), clip.Stroke{Path: clip.Ellipse(r2).Path(gtx.Ops), Width: float32(gtx.Dp(20))}.Op())
	// Subtle dot-grid texture across the card.
	dotStep, dotR := gtx.Dp(22), max(1, gtx.Dp(1))
	dotCol := withAlpha(rt.text, 0x0e)
	for dy := dotStep; dy < h; dy += dotStep {
		for dx := dotStep; dx < w; dx += dotStep {
			paint.FillShape(gtx.Ops, dotCol, clip.Ellipse(image.Rect(dx-dotR, dy-dotR, dx+dotR, dy+dotR)).Op(gtx.Ops))
		}
	}

	kind := "MONTHLY RECAP"
	if r.Year {
		kind = "YEAR IN REVIEW"
	}
	footCol := lighten(rt.glow2)
	if rt.light {
		footCol = rt.glow2
	}
	tile := func(label, value, sub string, c color.NRGBA) layout.Widget {
		return func(gtx C) D {
			m := recordWidget(gtx, func(gtx C) D {
				return layout.Inset{Top: 12, Bottom: 12, Left: 14, Right: 14}.Layout(gtx, func(gtx C) D {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx C) D { return rcLabel(gtx, th, label, c, 11.5, font.Bold) }),
						layout.Rigid(func(gtx C) D {
							return layout.Inset{Top: 3}.Layout(gtx, func(gtx C) D { return rcLabel(gtx, th, value, rt.text, 21, font.Bold) })
						}),
						layout.Rigid(func(gtx C) D { return rcLabel(gtx, th, sub, rt.muted, 12, font.Normal) }),
					)
				})
			})
			rr := image.Rectangle{Max: m.dims.Size}
			paint.FillShape(gtx.Ops, rt.card, clip.UniformRRect(rr, gtx.Dp(14)).Op(gtx.Ops))
			paint.FillShape(gtx.Ops, withAlpha(c, 0x45), clip.Stroke{Path: clip.UniformRRect(rr, gtx.Dp(14)).Path(gtx.Ops), Width: 1}.Op())
			m.call.Add(gtx.Ops)
			return m.dims
		}
	}
	pair := func(a, b layout.Widget) layout.FlexChild {
		return layout.Rigid(func(gtx C) D {
			return layout.Inset{Bottom: 9}.Layout(gtx, func(gtx C) D {
				half := (gtx.Constraints.Max.X - gtx.Dp(9)) / 2
				return layout.Flex{}.Layout(gtx,
					layout.Rigid(func(gtx C) D { gtx.Constraints = layout.Exact(image.Pt(half, gtx.Dp(82))); return a(gtx) }),
					layout.Rigid(func(gtx C) D { return D{Size: image.Pt(gtx.Dp(9), 0)} }),
					layout.Rigid(func(gtx C) D { gtx.Constraints = layout.Exact(image.Pt(half, gtx.Dp(82))); return b(gtx) }),
				)
			})
		})
	}
	best, bestSub := "—", "no writing yet"
	if r.Best > 0 {
		best, bestSub = fmtDur(r.Best), r.BestDay.Format("Mon 2 Jan")
	}
	pen, penSub := "—", "no pens yet"
	if r.Pen != "" {
		pen, penSub = r.Pen, stats.Commas(r.PenStrokes)+" strokes"
	}

	pillBadge := func(gtx C, text string) D {
		m := recordWidget(gtx, func(gtx C) D {
			return layout.Inset{Top: 4, Bottom: 4, Left: 10, Right: 10}.Layout(gtx, func(gtx C) D {
				return rcLabel(gtx, th, text, rt.text, 10.5, font.Bold)
			})
		})
		rr := image.Rectangle{Max: m.dims.Size}
		paint.FillShape(gtx.Ops, withAlpha(rt.text, 0x16), clip.UniformRRect(rr, rr.Dy()/2).Op(gtx.Ops))
		paint.FillShape(gtx.Ops, withAlpha(rt.text, 0x2a), clip.Stroke{Path: clip.UniformRRect(rr, rr.Dy()/2).Path(gtx.Ops), Width: 1}.Op())
		m.call.Add(gtx.Ops)
		return m.dims
	}

	slideBody := func(gtx C, sl int) D {
		statChip := func(gtx C, text string, accent color.NRGBA) D {
			m := recordWidget(gtx, func(gtx C) D {
				return layout.Inset{Top: 5, Bottom: 5, Left: 10, Right: 10}.Layout(gtx, func(gtx C) D {
					return rcLabel(gtx, th, text, rt.text, 11.5, font.SemiBold)
				})
			})
			rr := image.Rectangle{Max: m.dims.Size}
			paint.FillShape(gtx.Ops, rt.card, clip.UniformRRect(rr, rr.Dy()/2).Op(gtx.Ops))
			paint.FillShape(gtx.Ops, withAlpha(accent, 0x55), clip.Stroke{Path: clip.UniformRRect(rr, rr.Dy()/2).Path(gtx.Ops), Width: 1}.Op())
			m.call.Add(gtx.Ops)
			return m.dims
		}
		cardBox := func(gtx C, accent color.NRGBA, inner layout.Widget) D {
			m := recordWidget(gtx, func(gtx C) D {
				return layout.UniformInset(16).Layout(gtx, inner)
			})
			rr := image.Rectangle{Max: m.dims.Size}
			paint.FillShape(gtx.Ops, rt.card, clip.UniformRRect(rr, gtx.Dp(16)).Op(gtx.Ops))
			paint.FillShape(gtx.Ops, withAlpha(accent, 0x45), clip.Stroke{Path: clip.UniformRRect(rr, gtx.Dp(16)).Path(gtx.Ops), Width: 1}.Op())
			m.call.Add(gtx.Ops)
			return m.dims
		}

		personaIcon := func() glyph {
			switch r.Persona {
			case "The Architect":
				return badgeGlyphs["shape"]
			case "The Wordsmith":
				return badgeGlyphs["text"]
			case "The Neon Scholar":
				return badgeGlyphs["highlight"]
			case "Relentless Rhythm":
				return badgeGlyphs["streak"]
			case "Expressive Flow":
				return badgeGlyphs["brush"]
			case "Tool Explorer":
				return badgeGlyphs["rainbow"]
			default:
				return badgeGlyphs["pen"]
			}
		}()

		var ch []layout.FlexChild
		switch sl {
		case 0: // Slide 1: Cover & Aura (Spotify Wrapped style bold hero)
			ch = append(ch,
				layout.Flexed(1, func(gtx C) D { return D{Size: gtx.Constraints.Min} }),
				layout.Rigid(func(gtx C) D { return rcLabel(gtx, th, "YOUR STORY", lighten(rt.glow1), 12, font.Bold) }),
				layout.Rigid(func(gtx C) D {
					return layout.Inset{Top: 4, Bottom: 14}.Layout(gtx, func(gtx C) D { return rcLabel(gtx, th, r.Title, rt.text, 34, font.Bold) })
				}),
				layout.Rigid(func(gtx C) D {
					return cardBox(gtx, rt.glow1, func(gtx C) D {
						gtx.Constraints.Min.X = gtx.Constraints.Max.X
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							layout.Rigid(func(gtx C) D { return rcLabel(gtx, th, "TOTAL TIME WRITTEN", lighten(rt.glow1), 11, font.Bold) }),
							layout.Rigid(func(gtx C) D {
								return layout.Inset{Top: 2}.Layout(gtx, func(gtx C) D {
									return layout.Flex{Alignment: layout.Baseline}.Layout(gtx,
										layout.Rigid(func(gtx C) D { return rcLabel(gtx, th, fmtDur(r.Total), rt.text, 44, font.Bold) }),
										layout.Rigid(func(gtx C) D {
											return layout.Inset{Left: 8}.Layout(gtx, func(gtx C) D { return rcLabel(gtx, th, "on paper", rt.muted, 14, font.Medium) })
										}),
									)
								})
							}),
						)
					})
				}),
				layout.Rigid(func(gtx C) D {
					return layout.Inset{Top: 10}.Layout(gtx, func(gtx C) D {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(func(gtx C) D {
								return statChip(gtx, fmt.Sprintf("%d active %s", r.ActiveDays, plural2(r.ActiveDays, "day", "days")), hueBlue)
							}),
							layout.Rigid(func(gtx C) D { return D{Size: image.Pt(gtx.Dp(8), 0)} }),
							layout.Rigid(func(gtx C) D {
								return statChip(gtx, fmt.Sprintf("%d-day streak", r.Streak), hueOrange)
							}),
							layout.Rigid(func(gtx C) D { return D{Size: image.Pt(gtx.Dp(8), 0)} }),
							layout.Rigid(func(gtx C) D {
								return statChip(gtx, stats.Commas(r.Strokes)+" strokes", huePink)
							}),
						)
					})
				}),
				layout.Rigid(func(gtx C) D {
					return layout.Inset{Top: 10}.Layout(gtx, func(gtx C) D {
						return cardBox(gtx, rt.glow2, func(gtx C) D {
							gtx.Constraints.Min.X = gtx.Constraints.Max.X
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
								layout.Rigid(func(gtx C) D {
									return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
										layout.Rigid(func(gtx C) D {
											sz := gtx.Dp(16)
											personaIcon(gtx, sz, lighten(rt.glow2))
											return D{Size: image.Pt(sz, sz)}
										}),
										layout.Rigid(func(gtx C) D { return D{Size: image.Pt(gtx.Dp(6), 0)} }),
										layout.Rigid(func(gtx C) D { return rcLabel(gtx, th, strings.ToUpper(r.Persona), lighten(rt.glow2), 12, font.Bold) }),
									)
								}),
								layout.Rigid(func(gtx C) D {
									l := material.Body1(th, r.Comment)
									l.Color, l.TextSize, l.Font.Weight, l.MaxLines = rt.text, unit.Sp(14), font.Medium, 3
									return layout.Inset{Top: 5}.Layout(gtx, l.Layout)
								}),
							)
						})
					})
				}),
				layout.Flexed(1, func(gtx C) D { return D{Size: gtx.Constraints.Min} }),
			)
		case 1: // Slide 2: Rhythm & Calendar
			ch = append(ch,
				layout.Rigid(func(gtx C) D {
					return layout.Inset{Top: 12}.Layout(gtx, func(gtx C) D { return rcLabel(gtx, th, "CONSISTENCY", hueBlue, 11.5, font.Bold) })
				}),
				layout.Rigid(func(gtx C) D {
					return layout.Inset{Top: 2, Bottom: 12}.Layout(gtx, func(gtx C) D {
						return rcLabel(gtx, th, "Rhythm & Flow", rt.text, 28, font.Bold)
					})
				}),
				pair(tile("ACTIVE DAYS", fmt.Sprintf("%d of %d", r.ActiveDays, r.Days), "days with writing", hueBlue),
					tile("LONGEST STREAK", fmt.Sprintf("%d %s", r.Streak, plural2(r.Streak, "day", "days")), "in a row", hueOrange)),
				layout.Rigid(func(gtx C) D {
					return layout.Inset{Top: 4, Bottom: 10}.Layout(gtx, func(gtx C) D {
						return cardBox(gtx, rt.glow1, func(gtx C) D {
							if r.Year {
								return recapBars(gtx, th, r, rt)
							}
							return recapCalendar(gtx, th, r, rt)
						})
					})
				}),
				layout.Rigid(func(gtx C) D {
					msg := "Keep the streak going!"
					if r.Best > 0 {
						msg = fmt.Sprintf("Peak day: %s · %s", r.BestDay.Format("Mon 2 Jan"), fmtDur(r.Best))
					}
					return statChip(gtx, msg, hueTeal)
				}),
				layout.Flexed(1, func(gtx C) D { return D{Size: gtx.Constraints.Min} }),
			)
		case 2: // Slide 3: Top 3 Pens, Shapes & Text
			ch = append(ch,
				layout.Rigid(func(gtx C) D {
					return layout.Inset{Top: 12}.Layout(gtx, func(gtx C) D { return rcLabel(gtx, th, "YOUR CRAFT", huePink, 11.5, font.Bold) })
				}),
				layout.Rigid(func(gtx C) D {
					return layout.Inset{Top: 2, Bottom: 10}.Layout(gtx, func(gtx C) D {
						return rcLabel(gtx, th, "Top Pens, Shapes & Text", rt.text, 26, font.Bold)
					})
				}),
				layout.Rigid(func(gtx C) D {
					return layout.Inset{Bottom: 10}.Layout(gtx, func(gtx C) D {
						return cardBox(gtx, huePink, func(gtx C) D {
							gtx.Constraints.Min.X = gtx.Constraints.Max.X
							var rows []layout.FlexChild
							rows = append(rows, layout.Rigid(func(gtx C) D {
								return layout.Inset{Bottom: 8}.Layout(gtx, func(gtx C) D {
									return rcLabel(gtx, th, fmt.Sprintf("TOP PENS · %d USED", r.PensUsed), huePink, 11, font.Bold)
								})
							}))
							if len(r.TopPens) == 0 {
								rows = append(rows, layout.Rigid(func(gtx C) D { return rcLabel(gtx, th, "No pen strokes recorded yet", rt.muted, 13, font.Normal) }))
							}
							topMax := int64(1)
							if len(r.TopPens) > 0 && r.TopPens[0].Strokes > 0 {
								topMax = r.TopPens[0].Strokes
							}
							for idx, tp := range r.TopPens {
								idx, tp := idx, tp
								frac := float32(tp.Strokes) / float32(topMax)
								rows = append(rows, layout.Rigid(func(gtx C) D {
									return layout.Inset{Bottom: 6}.Layout(gtx, func(gtx C) D {
										return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
											layout.Rigid(func(gtx C) D {
												return layout.Flex{Alignment: layout.Baseline}.Layout(gtx,
													layout.Rigid(func(gtx C) D { return rcLabel(gtx, th, fmt.Sprintf("#%d  %s", idx+1, tp.Name), rt.text, 13.5, font.Bold) }),
													layout.Flexed(1, func(gtx C) D { return D{Size: image.Pt(gtx.Constraints.Min.X, 0)} }),
													layout.Rigid(func(gtx C) D { return rcLabel(gtx, th, stats.Commas(tp.Strokes)+" strokes", rt.muted, 12, font.Medium) }),
												)
											}),
											layout.Rigid(func(gtx C) D {
												return layout.Inset{Top: 3}.Layout(gtx, func(gtx C) D {
													bh := gtx.Dp(5)
													bw := gtx.Constraints.Max.X
													track := image.Rect(0, 0, bw, bh)
													paint.FillShape(gtx.Ops, rt.line, clip.UniformRRect(track, bh/2).Op(gtx.Ops))
													if fw := int(float32(bw) * frac); fw > 0 {
														bar := image.Rect(0, 0, max(bh, fw), bh)
														gradient(gtx, bar, rt.glow1, rt.glow2, clip.UniformRRect(bar, bh/2).Op(gtx.Ops))
													}
													return D{Size: image.Pt(bw, bh)}
												})
											}),
										)
									})
								}))
							}
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
						})
					})
				}),
				pair(tile("SHAPES & FILLS", stats.Commas(r.Shapes), stats.Commas(r.Fills)+" filled · "+stats.Commas(r.Lassos)+" lassos", hueOrange),
					tile("TEXT BOXES", stats.Commas(r.Texts), "typed notes & labels", hueGreen)),
				pair(tile("HIGHLIGHTS", stats.Commas(r.Highlights), stats.Commas(r.Strokes)+" total strokes", hueYellow),
					tile("PAGES & PDFS", stats.Commas(r.Pages)+" pages", stats.Commas(r.PDFs)+" PDFs · "+stats.Commas(r.Exports)+" exports", hueTeal)),
				layout.Flexed(1, func(gtx C) D { return D{Size: gtx.Constraints.Min} }),
			)
		case 3: // Slide 4: Milestones & Level
			ch = append(ch,
				layout.Rigid(func(gtx C) D {
					return layout.Inset{Top: 12}.Layout(gtx, func(gtx C) D { return rcLabel(gtx, th, "MILESTONES", lighten(rt.glow1), 11.5, font.Bold) })
				}),
				layout.Rigid(func(gtx C) D {
					return layout.Inset{Top: 2, Bottom: 12}.Layout(gtx, func(gtx C) D {
						return rcLabel(gtx, th, "Level & Badges", rt.text, 28, font.Bold)
					})
				}),
				layout.Rigid(func(gtx C) D {
					return layout.Inset{Bottom: 10}.Layout(gtx, tile("CURRENT LEVEL", fmt.Sprintf("Level %d · %s", r.Level, stats.LevelName(r.Level)), fmt.Sprintf("%d %s earned this period", len(r.Badges), plural2(len(r.Badges), "badge", "badges")), rt.glow1))
				}),
			)
			for i, b := range r.Badges {
				if i == 4 {
					break
				}
				b := b
				ch = append(ch, layout.Rigid(func(gtx C) D {
					return layout.Inset{Bottom: 8}.Layout(gtx, func(gtx C) D {
						m := recordWidget(gtx, func(gtx C) D {
							return layout.UniformInset(10).Layout(gtx, func(gtx C) D {
								return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
									layout.Rigid(func(gtx C) D { return medal(gtx, b, gtx.Dp(34), !rt.light) }),
									layout.Rigid(func(gtx C) D { return D{Size: image.Pt(gtx.Dp(12), 0)} }),
									layout.Flexed(1, func(gtx C) D {
										return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
											layout.Rigid(func(gtx C) D { return rcLabel(gtx, th, b.Name, rt.text, 13.5, font.SemiBold) }),
											layout.Rigid(func(gtx C) D { return rcLabel(gtx, th, b.Desc, rt.muted, 11.5, font.Normal) }),
										)
									}),
								)
							})
						})
						rr := image.Rectangle{Max: m.dims.Size}
						paint.FillShape(gtx.Ops, rt.card, clip.UniformRRect(rr, gtx.Dp(12)).Op(gtx.Ops))
						paint.FillShape(gtx.Ops, withAlpha(rt.glow2, 0x35), clip.Stroke{Path: clip.UniformRRect(rr, gtx.Dp(12)).Path(gtx.Ops), Width: 1}.Op())
						m.call.Add(gtx.Ops)
						return m.dims
					})
				}))
			}
			ch = append(ch, layout.Flexed(1, func(gtx C) D { return D{Size: gtx.Constraints.Min} }))
		default: // Slide 5: Shareable Summary Card
			ch = append(ch,
				layout.Rigid(func(gtx C) D {
					return layout.Inset{Top: 10}.Layout(gtx, func(gtx C) D {
						return layout.Flex{Alignment: layout.Baseline}.Layout(gtx,
							layout.Rigid(func(gtx C) D { return rcLabel(gtx, th, r.Title, rt.text, 28, font.Bold) }),
							layout.Flexed(1, func(gtx C) D { return D{Size: image.Pt(gtx.Constraints.Min.X, 0)} }),
							layout.Rigid(func(gtx C) D { return rcLabel(gtx, th, fmtDur(r.Total), lighten(rt.glow1), 24, font.Bold) }),
						)
					})
				}),
				layout.Rigid(func(gtx C) D {
					return layout.Inset{Top: 8, Bottom: 10}.Layout(gtx, func(gtx C) D {
						return cardBox(gtx, rt.glow1, func(gtx C) D {
							gtx.Constraints.Min.X = gtx.Constraints.Max.X
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
								layout.Rigid(func(gtx C) D {
									return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
										layout.Rigid(func(gtx C) D {
											sz := gtx.Dp(15)
											personaIcon(gtx, sz, lighten(rt.glow2))
											return D{Size: image.Pt(sz, sz)}
										}),
										layout.Rigid(func(gtx C) D { return D{Size: image.Pt(gtx.Dp(6), 0)} }),
										layout.Rigid(func(gtx C) D { return rcLabel(gtx, th, strings.ToUpper(r.Persona), lighten(rt.glow2), 11.5, font.Bold) }),
									)
								}),
								layout.Rigid(func(gtx C) D {
									l := material.Body1(th, r.Comment)
									l.Color, l.TextSize, l.Font.Weight, l.MaxLines = rt.text, unit.Sp(13.5), font.Medium, 2
									return layout.Inset{Top: 4}.Layout(gtx, l.Layout)
								}),
							)
						})
					})
				}),
				pair(tile("ACTIVE DAYS", fmt.Sprintf("%d of %d", r.ActiveDays, r.Days), fmt.Sprintf("%d-day streak", r.Streak), hueBlue),
					tile("FAVOURITE PEN", pen, penSub, huePink)),
				pair(tile("SHAPES & TEXT", fmt.Sprintf("%s · %s", stats.Commas(r.Shapes), stats.Commas(r.Texts)), stats.Commas(r.Highlights)+" highlights · "+stats.Commas(r.Pages)+" pages", hueOrange),
					tile("BUSIEST DAY", best, bestSub, hueTeal)),
				layout.Rigid(func(gtx C) D {
					return layout.Inset{Top: 2, Bottom: 8}.Layout(gtx, func(gtx C) D {
						if r.Year {
							return recapBars(gtx, th, r, rt)
						}
						return recapCalendar(gtx, th, r, rt)
					})
				}),
				layout.Flexed(1, func(gtx C) D { return D{Size: gtx.Constraints.Min} }),
				layout.Rigid(func(gtx C) D {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx C) D {
							msg := fmt.Sprintf("%d %s earned", len(r.Badges), plural2(len(r.Badges), "badge", "badges"))
							return rcLabel(gtx, th, msg, rt.text, 13, font.SemiBold)
						}),
						layout.Rigid(func(gtx C) D { return D{Size: image.Pt(gtx.Dp(10), 0)} }),
						layout.Rigid(func(gtx C) D {
							var ms []layout.FlexChild
							for i, b := range r.Badges {
								if i == 6 {
									break
								}
								ms = append(ms, layout.Rigid(func(gtx C) D {
									return layout.Inset{Right: 5}.Layout(gtx, func(gtx C) D { return medal(gtx, b, gtx.Dp(26), !rt.light) })
								}))
							}
							return layout.Flex{Alignment: layout.Middle}.Layout(gtx, ms...)
						}),
					)
				}),
			)
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, ch...)
	}

	return layout.UniformInset(30).Layout(gtx, func(gtx C) D {
		var frame []layout.FlexChild
		if storyBars {
			frame = append(frame, layout.Rigid(func(gtx C) D {
				return layout.Inset{Bottom: 14}.Layout(gtx, func(gtx C) D {
					gap := gtx.Dp(6)
					bw := (gtx.Constraints.Max.X - (recapSlideCount-1)*gap) / recapSlideCount
					bh := gtx.Dp(3)
					for i := 0; i < recapSlideCount; i++ {
						rr := image.Rect(i*(bw+gap), 0, i*(bw+gap)+bw, bh)
						col := withAlpha(rt.text, 0x2a)
						if i <= slide {
							col = rt.text
						}
						paint.FillShape(gtx.Ops, col, clip.UniformRRect(rr, bh/2).Op(gtx.Ops))
					}
					return D{Size: image.Pt(gtx.Constraints.Max.X, bh)}
				})
			}))
		}
		// Header: dot! + pill badge (stationary).
		frame = append(frame, layout.Rigid(func(gtx C) D {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx C) D {
					was := lightTheme
					lightTheme = rt.light
					defer func() { lightTheme = was }()
					return logoMark(gtx, gtx.Dp(22))
				}),
				layout.Rigid(func(gtx C) D {
					return layout.Inset{Left: 8}.Layout(gtx, func(gtx C) D { return rcLabel(gtx, th, "dot!", rt.text, 15, font.Bold) })
				}),
				layout.Flexed(1, func(gtx C) D { return D{Size: image.Pt(gtx.Constraints.Min.X, 0)} }),
				layout.Rigid(func(gtx C) D { return pillBadge(gtx, kind) }),
			)
		}))
		// Inner slide content (animated when progress < 1).
		frame = append(frame, layout.Flexed(1, func(gtx C) D {
			if progress >= 1 || dir == 0 || fromSlide == slide {
				return slideBody(gtx, slide)
			}
			cl := clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops)
			shift := float32(gtx.Dp(22))
			o1 := paint.PushOpacity(gtx.Ops, float32(1-progress))
			t1 := op.Affine(f32.AffineId().Offset(f32.Pt(float32(-dir)*shift*float32(progress), 0))).Push(gtx.Ops)
			slideBody(gtx, fromSlide)
			t1.Pop()
			o1.Pop()

			o2 := paint.PushOpacity(gtx.Ops, float32(progress))
			t2 := op.Affine(f32.AffineId().Offset(f32.Pt(float32(dir)*shift*float32(1-progress), 0))).Push(gtx.Ops)
			dims := slideBody(gtx, slide)
			t2.Pop()
			o2.Pop()
			cl.Pop()
			return dims
		}))
		// Footer (stationary).
		frame = append(frame, layout.Rigid(func(gtx C) D {
			return layout.Inset{Top: 14}.Layout(gtx, func(gtx C) D {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx C) D {
						return rcLabel(gtx, th, fmt.Sprintf("Level %d · %s", r.Level, stats.LevelName(r.Level)), footCol, 12.5, font.SemiBold)
					}),
					layout.Flexed(1, func(gtx C) D { return D{Size: image.Pt(gtx.Constraints.Min.X, 0)} }),
					layout.Rigid(func(gtx C) D { return rcLabel(gtx, th, "made with dot!", rt.muted, 11.5, font.Normal) }),
				)
			})
		}))
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, frame...)
	})
}

// recapCalendar is the month as a grid: a column per weekday, with day numbers
// and a ring on the busiest day.
func recapCalendar(gtx C, th *material.Theme, r stats.Recap, rt recapTheme) D {
	gap := gtx.Dp(6)
	cell := min((gtx.Constraints.Max.X-6*gap)/7, gtx.Dp(30))
	x0 := (gtx.Constraints.Max.X - (7*cell + 6*gap)) / 2 // centred
	rows := 0
	lead := int(r.From.Weekday()+6) % 7 // Monday first
	bestKey := ""
	if r.Best > 0 {
		bestKey = r.BestDay.Format("2006-01-02")
	}
	for day := r.From; !day.After(r.To); day = day.AddDate(0, 0, 1) {
		i := lead + day.Day() - 1
		row, col := i/7, i%7
		rows = max(rows, row+1)
		k := day.Format("2006-01-02")
		sec := r.Daily[k]
		rr := image.Rectangle{Min: image.Pt(x0+col*(cell+gap), gtx.Dp(20)+row*(cell+gap))}
		rr.Max = rr.Min.Add(image.Pt(cell, cell))
		paint.FillShape(gtx.Ops, rcHeat(sec, rt), clip.UniformRRect(rr, gtx.Dp(5)).Op(gtx.Ops))
		if k == bestKey {
			paint.FillShape(gtx.Ops, rt.text, clip.Stroke{Path: clip.UniformRRect(rr, gtx.Dp(5)).Path(gtx.Ops), Width: float32(gtx.Dp(1.5))}.Op())
		}
		numCol := withAlpha(rt.muted, 0xaa)
		if sec > 0 {
			numCol = withAlpha(rt.text, 0xd8)
		}
		t := offset(gtx, rr.Min.X+gtx.Dp(5), rr.Min.Y+gtx.Dp(4))
		g := gtx
		g.Constraints = layout.Constraints{Max: image.Pt(cell, cell)}
		rcLabel(g, th, fmt.Sprint(day.Day()), numCol, 9, font.SemiBold)
		t.Pop()
	}
	for i, n := range []string{"M", "T", "W", "T", "F", "S", "S"} {
		t := offset(gtx, x0+i*(cell+gap)+cell/2-gtx.Dp(4), 0)
		g := gtx
		g.Constraints = layout.Constraints{Max: image.Pt(gtx.Dp(24), gtx.Dp(20))}
		rcLabel(g, th, n, rt.muted, 10.5, font.Normal)
		t.Pop()
	}
	return D{Size: image.Pt(gtx.Constraints.Max.X, gtx.Dp(20)+rows*(cell+gap)-gap)}
}

// recapBars is the year as twelve bars, one per month.
func recapBars(gtx C, th *material.Theme, r stats.Recap, rt recapTheme) D {
	var top int64
	for _, v := range r.Months {
		top = max(top, v)
	}
	gap := gtx.Dp(8)
	bw := (gtx.Constraints.Max.X - 11*gap) / 12
	hMax := gtx.Dp(120)
	for m, v := range r.Months {
		x := m * (bw + gap)
		bh := 0
		if top > 0 {
			bh = max(gtx.Dp(6), int(float64(hMax)*float64(v)/float64(top)))
		}
		track := image.Rect(x, 0, x+bw, hMax)
		paint.FillShape(gtx.Ops, rt.line, clip.UniformRRect(track, gtx.Dp(6)).Op(gtx.Ops))
		if v > 0 {
			bar := image.Rect(x, hMax-bh, x+bw, hMax)
			gradient(gtx, bar, rt.glow1, rt.glow2, clip.UniformRRect(bar, gtx.Dp(6)).Op(gtx.Ops))
		}
		t := offset(gtx, x+bw/2-gtx.Dp(4), hMax+gtx.Dp(6))
		g := gtx
		g.Constraints = layout.Constraints{Max: image.Pt(gtx.Dp(24), gtx.Dp(20))}
		rcLabel(g, th, time.Month(m + 1).String()[:1], rt.muted, 10.5, font.Normal)
		t.Pop()
	}
	return D{Size: image.Pt(gtx.Constraints.Max.X, hMax+gtx.Dp(22))}
}

// recapPNG draws recap r into a 1080 × 1350 picture, with the same GPU
// renderer as the screen. It runs on the UI goroutine (icons and the
// text shaper aren't safe to share with another).
func (a *App) recapPNG(r stats.Recap) ([]byte, error) {
	const px = 2
	w, h := recapW*px, recapH*px
	win, err := headless.NewWindow(w, h)
	if err != nil {
		return nil, err
	}
	defer win.Release()
	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: px, PxPerSp: px}, Now: time.Now(),
		Constraints: layout.Exact(image.Pt(w, h))}
	rt := recapThemes[clampIdx(a.statsUI.recapTheme, len(recapThemes))]
	paint.Fill(gtx.Ops, rt.bg) // the rounded corners sit on the card's own colour
	drawRecapWithTheme(gtx, a.th, r, rt)
	if err := win.Frame(&ops); err != nil {
		return nil, err
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	if err := win.Screenshot(img); err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	err = png.Encode(&buf, img)
	return buf.Bytes(), err
}

// recapDir is where recaps are kept: Recaps in the notebook folder.
func (a *App) recapDir() string { return filepath.Join(a.cfg.Dir(), "Recaps") }

// checkRecaps makes the recap of a month (or year) that has ended, one
// at a time, a minute apart, and says so with a slide-in card.
func (a *App) checkRecaps(gtx C) {
	if a.recapCheck.IsZero() {
		a.recapCheck = gtx.Now.Add(-50 * time.Second) // first look a few seconds after start
		return
	}
	if gtx.Now.Sub(a.recapCheck) < time.Minute {
		return
	}
	a.recapCheck = gtx.Now
	d := stats.Snapshot()
	// Remove auto-saved recap PNGs once their 6-day window expires.
	for _, k := range stats.MadeRecaps(d) {
		if stats.RecapExpired(d, k, gtx.Now) {
			_ = os.Remove(filepath.Join(a.recapDir(), recapFile(stats.RecapFor(d, k, gtx.Now.Location()))))
		}
	}
	due := stats.DueRecaps(d, gtx.Now)
	if len(due) == 0 {
		return
	}
	r := stats.RecapFor(d, due[0], gtx.Now.Location())
	data, err := a.recapPNG(r)
	if err != nil {
		return // try again later
	}
	dir := a.recapDir()
	if os.MkdirAll(dir, 0o755) != nil || writeAtomic(filepath.Join(dir, recapFile(r)), data) != nil {
		return
	}
	stats.RecapMade(r.Key)
	a.homeUI.sumAt = time.Time{}
	name := r.Title + " recap"
	if r.Year {
		name = r.Title + " · Year in review"
	}
	if len(a.pops) == 0 {
		a.popAt = gtx.Now
	}
	a.pops = append(a.pops, stats.Badge{ID: "recap", Kind: "recap", Name: name, Desc: "Saved in Recaps · see it in Analytics"})
}
