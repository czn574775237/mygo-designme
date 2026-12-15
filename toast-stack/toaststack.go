// Package toaststack is the native port of DesignMe's ToastStack: toasts that
// sit in a deck and fan out under the pointer, the keyboard focus or a tap.
package toaststack

import (
	"sort"
	"time"

	"github.com/czn574775237/mygo-designme/internal/motion"
	"github.com/czn574775237/mygo-designme/toast"
	"github.com/czn574775237/mygo-designme/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const peek, gap, fanCount = 8, 8, 4

// Live holds the values that may change after the stack is built.
type Live struct {
	Toasts   *ui.Signal[[]*toast.Data]
	Expanded *ui.Signal[bool]
	Disabled *ui.Signal[bool]
}

// Props is the static configuration of the stack.
type Props struct {
	Toasts      []*toast.Data
	OnDismiss   func(id string, reason toast.DismissReason)
	Expanded    *ui.Signal[bool]
	StepsOpen   *ui.Signal[bool]
	Max         int
	ReturnFocus func()
	Disabled    bool
	NoMotion    bool
	Live        *Live
}

func (p Props) toastsOf() []*toast.Data {
	if p.Live != nil && p.Live.Toasts != nil {
		return p.Live.Toasts.Get()
	}
	return p.Toasts
}

func (p Props) disabledOf() bool {
	if p.Live != nil && p.Live.Disabled != nil {
		return p.Live.Disabled.Get()
	}
	return p.Disabled
}

type leaveInfo struct {
	toast  *toast.Data
	at     int
	y      float32
	scale  float32
	height float32
}

func sameLeaving(a, b []leaveInfo) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].toast != b[i].toast || a[i].at != b[i].at {
			return false
		}
	}
	return true
}

// New builds the stack. It stores no element: the deck and its height follow
// the signals in Props.Live.
func New(t tokens.Theme, p Props) ui.Element {
	if p.Max <= 0 {
		p.Max = 6
	}
	hover := ui.NewSignal(false)
	focus := ui.NewSignal(false)
	tapped := ui.NewSignal(false)
	fanSig := ui.NewSignal(false)
	rev := ui.NewSignal(0)
	closed := map[string]bool{}
	// The callbacks read their own signals in an event, then publish one
	// fan signal that the view tracks.
	syncFan := func() {
		if p.Live != nil && p.Live.Expanded != nil || p.Expanded != nil {
			return
		}
		fanSig.Set(hover.Get() || focus.Get() || tapped.Get())
	}
	fanOf := func() bool {
		if p.Live != nil && p.Live.Expanded != nil {
			return p.Live.Expanded.Get()
		}
		if p.Expanded != nil {
			return p.Expanded.Get()
		}
		return fanSig.Get()
	}
	liveOf := func() []*toast.Data {
		all := p.toastsOf()
		out := make([]*toast.Data, 0, len(all))
		for _, d := range all {
			if d == nil || closed[d.ID] {
				continue
			}
			out = append(out, d)
			if len(out) == p.Max {
				break
			}
		}
		return out
	}
	leaving := ui.NewSignalFunc([]leaveInfo(nil), sameLeaving)
	leaveOf := func(id string) (leaveInfo, bool) {
		for _, l := range leaving.Get() {
			if l.toast.ID == id {
				return l, true
			}
		}
		return leaveInfo{}, false
	}
	indexIn := func(list []*toast.Data, id string) int {
		for i, d := range list {
			if d.ID == id {
				return i
			}
		}
		return -1
	}

	dismiss := func(id string, r toast.DismissReason) {
		if p.disabledOf() || closed[id] {
			return
		}
		live := liveOf()
		at := indexIn(live, id)
		if at < 0 {
			return
		}
		front := frontOf(live)
		fi := indexIn(front, id)
		y, scale, _, h := place(fi, fanOf(), front, stepsOpenOf(p))
		closed[id] = true
		next := append([]leaveInfo(nil), leaving.Peek()...)
		next = append(next, leaveInfo{toast: live[at], at: at, y: -y + 8, scale: scale * 0.98, height: h})
		leaving.Set(next)
		rev.Set(rev.Get() + 1)
		if p.OnDismiss != nil {
			p.OnDismiss(id, r)
		}
		remove := func() {
			cur := leaving.Peek()
			kept := cur[:0]
			for _, l := range cur {
				if l.toast.ID != id {
					kept = append(kept, l)
				}
			}
			leaving.Set(kept)
		}
		if c := ui.Current(); c != nil {
			c.After(520*time.Millisecond, remove)
		} else {
			remove()
		}
	}

	// New cards wait briefly, then rise into place; static captures start settled.
	placed := map[string]bool{}
	placedRev := ui.NewSignal(0)
	isPlaced := func(id string) bool {
		placedRev.Get()
		return placed[id]
	}
	if p.NoMotion {
		for _, d := range liveOf() {
			placed[d.ID] = true
		}
	} else if c := ui.Current(); c != nil {
		c.After(40*time.Millisecond, func() {
			for _, d := range liveOf() {
				placed[d.ID] = true
			}
			placedRev.Set(placedRev.Get() + 1)
		})
	}

	// Oldest first, with leaving cards kept at their old position until they fade.
	itemsOf := func() []*toast.Data {
		rev.Get()
		leaving.Get()
		live := liveOf()
		out := make([]*toast.Data, 0, len(live)+len(leaving.Peek()))
		out = append(out, live...)
		lv := append([]leaveInfo(nil), leaving.Get()...)
		sort.SliceStable(lv, func(i, j int) bool { return lv[i].at < lv[j].at })
		for _, l := range lv {
			at := l.at
			if at > len(out) {
				at = len(out)
			}
			out = append(out, nil)
			copy(out[at+1:], out[at:])
			out[at] = l.toast
		}
		return out
	}

	root := ui.Box().Style(s.Of(
		ui.Animate(motion.Transition(t, "in", ui.Transition{Height: true})),
		s.Position(s.Relative), s.Width(s.Fill), s.MaxWidth(380), s.AlignSelf(s.Center),
		s.Height(func() s.Length { return s.Length(stackHeight(frontOf(liveOf()), fanOf(), stepsOpenOf(p))) }),
	)).Role(ui.RoleRegion).Label("Notifications")
	root.Disabled(func() bool { return p.disabledOf() })
	if p.disabledOf() {
		root.Style(s.Disabled(s.Opacity(0.64)))
	}

	root.OnHover(func(in bool) { hover.Set(in); syncFan() })
	root.OnFocus(func(in bool) { focus.Set(in); syncFan() })
	root.OnPress(func(down bool) {
		if down {
			tapped.Set(true)
			syncFan()
		}
	})

	ui.For(itemsOf, func(d *toast.Data) string { return d.ID }, func(d *toast.Data) {
		contentOpacity := func() float32 {
			if _, gone := leaveOf(d.ID); gone {
				return 0
			}
			if fanOf() {
				return 1
			}
			front := frontOf(liveOf())
			if i := indexIn(front, d.ID); i > 0 {
				return 0
			}
			return 1
		}
		wrap := ui.Box().Style(s.Of(
			ui.Animate(&ui.Transition{
				Animation: ui.Animation{Duration: motion.Animation(t, "in").Duration * 14 / 10, Ease: motion.Ease(t)},
				Opacity:   true, Pose: true, Height: true,
			}),
			s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0), s.Origin(0.5, 0),
			s.Dynamic(func() s.Attr {
				if l, gone := leaveOf(d.ID); gone {
					return s.Of(s.Y(l.y), s.Scale(l.scale), s.Opacity(0), s.Height(l.height))
				}
				front := frontOf(liveOf())
				i := indexIn(front, d.ID)
				if i < 0 {
					return s.Opacity(0)
				}
				y, scale, visible, h := place(i, fanOf(), front, stepsOpenOf(p))
				if !isPlaced(d.ID) {
					if !visible {
						return s.Of(s.Opacity(0))
					}
					return s.Of(s.Y(16), s.Scale(0.97), s.Opacity(0), s.ZIndex(100-i))
				}
				attrs := s.Of(s.Y(-y), s.Scale(scale), s.ZIndex(100-i))
				if !visible {
					return s.Of(attrs, s.Opacity(0))
				}
				attrs = s.Of(attrs, s.Opacity(1))
				if h > 0 {
					attrs = s.Of(attrs, s.Height(h))
				}
				return attrs
			}),
		))
		wrap.Children(func() {
			countdown := float32(-1)
			if p.NoMotion {
				countdown = 0
			}
			card := toast.New(t, toast.Props{
				Toast:          d,
				StepsOpen:      p.StepsOpen,
				OnDismiss:      dismiss,
				ReturnFocus:    p.ReturnFocus,
				Disabled:       p.disabledOf(),
				NoMotion:       p.NoMotion,
				Countdown:      countdown,
				ContentOpacity: contentOpacity,
			})
			isGone := func() bool {
				_, gone := leaveOf(d.ID)
				return gone
			}
			card.IgnoreInput(isGone).AccessHidden(isGone)
			card.Style(s.Height(s.Fill))
		})
	})

	return root
}

// frontOf reverses the oldest-first list: index 0 is the card on top.
func frontOf(live []*toast.Data) []*toast.Data {
	front := make([]*toast.Data, 0, len(live))
	for i := len(live) - 1; i >= 0; i-- {
		front = append(front, live[i])
	}
	return front
}

// place is the native form of upstream's place(): a deck where the two cards
// behind the front one peek out 8px, or a fan 8px apart showing four cards.
func place(i int, fan bool, live []*toast.Data, stepsOpen bool) (y, scale float32, visible bool, height float32) {
	if fan {
		if i >= fanCount {
			return 0, 1, false, 0
		}
		var off float32
		for k := 0; k < i; k++ {
			off += estimate(live[k], stepsOpen) + gap
		}
		return off, 1, true, estimate(live[i], stepsOpen)
	}
	j := i
	if j > 2 {
		return 0, 1, false, 0
	}
	if j == 0 {
		return 0, 1, true, 0
	}
	return float32(j * peek), 1 - float32(j)*0.05, true, estimate(live[0], stepsOpen)
}

func stackHeight(live []*toast.Data, fan bool, stepsOpen bool) float32 {
	if len(live) == 0 {
		return 0
	}
	if fan {
		n := len(live)
		if n > fanCount {
			n = fanCount
		}
		var h float32
		for i := range n {
			h += estimate(live[i], stepsOpen) + gap
		}
		return h - gap
	}
	return estimate(live[0], stepsOpen) + float32(min(len(live)-1, 2)*peek)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// estimate is the settled height of one card: its head, its opened steps and
// its action strip. The native stack moves cards together on these heights.
func estimate(d *toast.Data, stepsOpen bool) float32 {
	if d == nil {
		return 0
	}
	head := float32(68)
	if d.Deck != nil {
		head = 72
	}
	h := head
	if stepsOpen && len(d.Steps) > 0 {
		h += 24 + float32(len(d.Steps))*28 + 1
	}
	if len(d.Actions) > 0 {
		h += 1 + 32 + 28
	}
	return h
}

func stepsOpenOf(p Props) bool { return p.StepsOpen != nil && p.StepsOpen.Get() }
