package ui

import (
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"

	"dot/internal/document"
)

// The focus-mode hint: whenever a notebook opens in the editor (a new
// one, a template, a PDF, or one from Home), "Press F for focus mode"
// shows at the bottom for a few seconds. Focus mode hides the panels,
// and badges, level-ups and other pop-ups wait until it ends.

const (
	focusHintFor  = 3 * time.Second
	focusHintFade = 400 * time.Millisecond
)

type focusHint struct {
	doc   *document.Document // the notebook it was last shown for
	until time.Time
}

// focusHintView shows the hint above the toast (if one is up) the first
// frames a notebook is on screen.
func (a *App) focusHintView(gtx C, toastUp bool) {
	h := &a.focusHint
	if a.doc != h.doc {
		h.doc = a.doc
		h.until = time.Time{}
		if !a.focus && a.doc != nil {
			h.until = gtx.Now.Add(focusHintFor)
		}
	}
	if a.focus || !gtx.Now.Before(h.until) {
		return
	}
	left := h.until.Sub(gtx.Now)
	alpha := uint8(255)
	if left < focusHintFade {
		alpha = uint8(255 * float64(left) / float64(focusHintFade))
		gtx.Execute(op.InvalidateCmd{})
	} else {
		gtx.Execute(op.InvalidateCmd{At: h.until.Add(-focusHintFade)})
	}
	bottom := layout.Inset{Bottom: 18}
	if toastUp {
		bottom.Bottom = 58 // above the toast
	}
	at(gtx, layout.S, bottom, func(gtx C) D {
		m := op.Record(gtx.Ops)
		d := pill(gtx, func(gtx C) D {
			return layout.Inset{Top: 6, Bottom: 6, Left: 12, Right: 12}.Layout(gtx, func(gtx C) D {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx C) D { return a.text(gtx, "Press ", cMuted, 13) }),
					layout.Rigid(func(gtx C) D { return a.text(gtx, keyLabel(actFocus), cAccent, 13) }),
					layout.Rigid(func(gtx C) D {
						return a.text(gtx, " for focus mode · no badges or pop-ups while you write", cMuted, 13)
					}),
				)
			})
		})
		call := m.Stop()
		if alpha < 255 {
			defer paint.PushOpacity(gtx.Ops, float32(alpha)/255).Pop()
		}
		call.Add(gtx.Ops)
		return d
	})
}
