// Package profilemenu is the native port of DesignMe's ProfileMenu: the
// account menu behind an avatar, with workspaces, a theme choice, keyboard
// shortcuts and sign out.
package profilemenu

import (
	"fmt"
	"strings"

	"github.com/czn574775237/mygo-designme/internal/glyphs"
	"github.com/czn574775237/mygo-designme/internal/lane1tokens"
	"github.com/czn574775237/mygo-designme/internal/motion"
	"github.com/czn574775237/mygo-designme/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// User is the person signed in.
type User struct {
	Name     string
	Email    string
	Initials string
	// Color is the avatar key: l, m, t, p or b.
	Color string
}

// Workspace is one workspace the account belongs to.
type Workspace struct {
	ID      string
	Name    string
	Detail  string
	Initial string
	// Tint is pb, pl, pr, pk, pm, pt, py or pp; Studio draws every tile grey.
	Tint string
}

// Theme is the theme row's three-way choice.
type Theme string

const (
	System Theme = "system"
	Light  Theme = "light"
	Dark   Theme = "dark"
)

// Shortcut is one row in the shortcuts list.
type Shortcut struct {
	Keys  []string
	Label string
}

// Live holds values that may change after the view is made.
type Live struct {
	Open          *ui.Signal[bool]
	Workspace     *ui.Signal[string]
	Theme         *ui.Signal[Theme]
	SignedIn      *ui.Signal[bool]
	ShortcutsOpen *ui.Signal[bool]
}

// Props is the static configuration of the account menu.
type Props struct {
	User       User
	Workspaces []Workspace
	Workspace  string
	Context    string
	Theme      Theme
	ThemeLabel string
	Shortcuts  []Shortcut
	// SignedOut starts on the Sign in button.
	SignedOut         bool
	Open              bool
	ShortcutsOpen     bool
	OnWorkspaceChange func(string)
	OnThemeChange     func(Theme)
	OnSignedInChange  func(bool)
	OnOpenChange      func(bool)
	OnShortcutsChange func(bool)
	Live              *Live
}

var defaultShortcuts = []Shortcut{
	{Keys: []string{"↑", "↓"}, Label: "Move through the menu"},
	{Keys: []string{"Home", "End"}, Label: "First or last item"},
	{Keys: []string{"Esc"}, Label: "Close the menu"},
	{Keys: []string{"?"}, Label: "Show these shortcuts"},
}

func (p Props) shortcuts() []Shortcut {
	if len(p.Shortcuts) > 0 {
		return p.Shortcuts
	}
	return defaultShortcuts
}

// New builds the bar and its menu. It runs once; changes arrive through
// Props.Live.
func New(t tokens.Theme, p Props) ui.Element {
	if p.ThemeLabel == "" {
		p.ThemeLabel = "Theme"
	}
	if p.Theme == "" {
		p.Theme = System
	}
	wsID := p.Workspace
	if wsID == "" && len(p.Workspaces) > 0 {
		wsID = p.Workspaces[0].ID
	}
	var openSig *ui.Signal[bool]
	var wsSig *ui.Signal[string]
	var signedSig *ui.Signal[bool]
	var keysSig *ui.Signal[bool]
	if p.Live != nil {
		openSig, wsSig, signedSig, keysSig = p.Live.Open, p.Live.Workspace, p.Live.SignedIn, p.Live.ShortcutsOpen
	}
	if openSig == nil {
		openSig = ui.NewSignal(p.Open)
	}
	if wsSig == nil {
		wsSig = ui.NewSignal(wsID)
	}
	if signedSig == nil {
		signedSig = ui.NewSignal(!p.SignedOut)
	}
	if keysSig == nil {
		keysSig = ui.NewSignal(p.ShortcutsOpen)
	}
	themeSig := ui.NewSignal(p.Theme)
	themeOf := func() Theme {
		if p.Live != nil && p.Live.Theme != nil {
			return p.Live.Theme.Get()
		}
		return themeSig.Get()
	}
	setTheme := func(v Theme) {
		if p.Live != nil && p.Live.Theme != nil {
			p.Live.Theme.Set(v)
			return
		}
		themeSig.Set(v)
	}
	note := ui.NewSignal("")
	studio := t.Style == tokens.Studio

	setOpen := func(v bool) {
		openSig.Set(v)
		if p.OnOpenChange != nil {
			p.OnOpenChange(v)
		}
	}
	signIn := func(v bool) {
		signedSig.Set(v)
		if p.OnSignedInChange != nil {
			p.OnSignedInChange(v)
		}
	}
	setShortcuts := func(v bool) {
		keysSig.Set(v)
		if p.OnShortcutsChange != nil {
			p.OnShortcutsChange(v)
		}
	}
	curOf := func() Workspace {
		id := wsSig.Get()
		for _, w := range p.Workspaces {
			if w.ID == id {
				return w
			}
		}
		if len(p.Workspaces) > 0 {
			return p.Workspaces[0]
		}
		return Workspace{}
	}
	initials := p.User.Initials
	if initials == "" {
		parts := strings.Fields(p.User.Name)
		for i, part := range parts {
			if i == 2 {
				break
			}
			initials += strings.ToUpper(part[:1])
		}
	}
	themeChoices := []struct {
		Value Theme
		Label string
		Icon  string
	}{{System, "System", "monitor"}, {Light, "Light", "sun"}, {Dark, "Dark", "moon"}}

	// The component keeps room for its menu below the bar, as Solid measures
	// it, so a centred stage never moves the bar as the menu opens.
	roomFor := func() float32 {
		n := len(p.Workspaces)
		if n == 0 {
			n = 3
		}
		return 446 + float32(n-3)*52
	}
	barRadius := t.RadiusCard
	if t.Style == tokens.Blueprint {
		barRadius = 0
	}
	popR := float32(0)
	itemR := float32(0)
	if t.Style != tokens.Blueprint {
		if t.Style == tokens.Studio {
			popR = 14 * 1.3
			itemR = 9 * 1.4
		} else {
			popR = 14 * t.RK
			itemR = 9 * t.RK
		}
	}
	if studio {
		popR = t.RadiusCard
	}
	avatarRadius := t.RadiusPill
	segRadius := t.RadiusPill
	knobRadius := t.RadiusPill
	if t.Style == tokens.Blueprint {
		avatarRadius, segRadius, knobRadius = 0, 0, 0
	}
	menuHover := tokens.Mix(t.FG, t.Raised, 0.05)

	root := ui.Column().Style(s.Of(
		s.Width(s.Fill), s.MaxWidth(400), s.Position(s.Relative),
		tokens.Font(t, t.WeightRegular), s.FontSize(13), s.TextColor(t.FG),
		s.MinHeight(roomFor), s.Gap(t.Space3),
	)).Role(ui.RoleGroup).Label("Account").OnKey(func(k ui.KeyEvent) bool {
		if k.Key == ui.KeyEscape && openSig.Peek() {
			setOpen(false)
			return true
		}
		if k.Key == ui.KeySlash && k.Mods&ui.Shift != 0 {
			setOpen(false)
			setShortcuts(!keysSig.Peek())
			return true
		}
		return false
	})
	root.Children(func() {
		// the bar
		ui.Dynamic(func() {
			w := curOf()
			ui.Row().Style(s.Of(
				t.CardStyle(), s.MinHeight(64), s.Padding(t.Space4), s.Gap(t.Space3), s.Align(s.Center),
				s.Radius(barRadius),
			)).Children(func() {
				tileRadius := t.RadiusSm
				if t.Style == tokens.Blueprint {
					tileRadius = 0
				}
				bg, ink := tileInk(t, w.Tint)
				ui.Box().Style(s.Of(
					s.Width(28), s.Height(28), s.Radius(tileRadius), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
					s.Background(bg), s.TextColor(ink),
					ui.Animate(motion.Transition(t, "base", ui.Transition{Colors: true})),
				)).Children(func() {
					initial := w.Initial
					if initial == "" && w.Name != "" {
						initial = w.Name[:1]
					}
					ui.Text(initial).Style(tokens.Font(t, t.WeightMedium)).Style(s.FontSize(12))
				})
				ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(0))).Children(func() {
					ui.Text(func() string { return curOf().Name }).Style(tokens.Font(t, t.WeightMedium)).Style(s.Of(
						s.FontSize(13.5), s.FixedLineHeight(18), s.TextColor(t.FG), s.MaxLines(1), s.Ellipsis("…"),
					)).ContentTransition(ui.ContentTransition{})
					if p.Context != "" {
						ui.Text(p.Context).Style(tokens.Font(t, t.WeightRegular)).Style(s.Of(
							s.FontSize(12), s.FixedLineHeight(16), s.TextColor(t.Muted), s.MaxLines(1), s.Ellipsis("…"),
						))
					}
				})
				ui.Show(func() bool { return signedSig.Get() }, func() {
					triggerRadius := t.RadiusPill
					if t.Style == tokens.Blueprint {
						triggerRadius = 0
					}
					trig := ui.ButtonBase().Style(tokens.Font(t, t.WeightRegular)).Label("Account menu, " + p.User.Name).
						Expanded(func() bool { return openSig.Get() }).HasPopup(ui.PopupMenu).
						OnClick(func() { setOpen(!openSig.Get()) }).Style(s.Of(
						s.Height(32), s.Padding(0, 6, 0, 3), s.Gap(4), s.Radius(triggerRadius), s.Align(s.Center),
						s.Background(func() s.Color {
							if openSig.Get() {
								return tokens.Mix(t.FG, t.Surface, 0.05)
							}
							return s.Transparent
						}), s.Hover(s.Background(tokens.Mix(t.FG, t.Surface, 0.05))),
						ui.Animate(motion.Transition(t, "fast", ui.Transition{Colors: true})),
					))
					trig.Children(func() {
						bg, ink := lane1tokens.AvatarInk(p.User.Color)
						ui.Box().Style(s.Of(
							s.Width(26), s.Height(26), s.Radius(avatarRadius), s.Align(s.Center), s.Justify(s.Center),
							s.Background(bg), s.TextColor(ink),
						)).Children(func() {
							ui.Text(initials).Style(tokens.Font(t, t.WeightMedium)).Style(s.Of(s.FontSize(11), s.TextColor(ink)))
						})
						ui.Icon(chevron(studio)).Style(s.Of(
							s.Width(12), s.Height(12), s.TextColor(t.Muted),
							ui.Animate(motion.Transition(t, "base", ui.Transition{Pose: true})),
							s.Pose(func() s.Transform {
								if openSig.Get() {
									return s.Transform{Rotate: 180}
								}
								return s.Transform{}
							}),
						))
					})
				}, func() {
					signRadius := t.RadiusPill
					if t.Style == tokens.Blueprint {
						signRadius = 0
					}
					ui.ButtonBase().Style(tokens.Font(t, t.WeightMedium)).Label("Sign in").OnClick(func() {
						signIn(true)
						note.Set("Signed in as " + p.User.Name)
					}).Style(s.Of(
						s.Height(28), s.Padding(0, 11), s.Radius(signRadius), s.FontSize(12.5),
						s.Background(t.Surface), s.TextColor(t.FG),
						s.Shadow(s.BoxShadow{Inset: true, Spread: 1, Color: tokens.Mix(t.Line, t.Surface, 0.5)}),
						s.Hover(s.Background(t.Row)),
						ui.Animate(motion.Transition(t, "fast", ui.Transition{Colors: true})),
					)).Children(func() {
						ui.Text("Sign in").Style(tokens.Font(t, t.WeightMedium)).Style(s.FontSize(12.5))
					})
				})
			})
		})

		// the menu, over the room kept under the bar
		ui.Show(func() bool { return openSig.Get() }, func() {
			menu := ui.Column().Style(s.Of(
				s.Position(s.Absolute), s.Top(70), s.Right(t.Space4), s.Width(256), s.Padding(6),
				s.Background(t.Raised), s.Radius(popR), s.Shadow(t.ShadowPops), s.ZIndex(50), s.Gap(0),
				ui.Animate(motion.Transition(t, "base", ui.Transition{Pose: true, Opacity: true})),
				s.Enter(s.Opacity(0), s.Y(6), s.Scale(0.98)), s.Exit(s.Opacity(0), s.Y(4), s.Scale(0.98)),
			)).Role(ui.RoleMenu).Label(p.User.Name)
			menu.Children(func() {
				// who is signed in
				ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(10), s.Padding(t.Space2, t.Space2, 6, t.Space2))).Children(func() {
					bg, ink := lane1tokens.AvatarInk(p.User.Color)
					ui.Box().Style(s.Of(
						s.Width(32), s.Height(32), s.Radius(avatarRadius), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
						s.Background(bg), s.TextColor(ink),
					)).Children(func() {
						ui.Text(initials).Style(tokens.Font(t, t.WeightMedium)).Style(s.Of(s.FontSize(12), s.TextColor(ink)))
					})
					ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.FixedLineHeight(18))).Children(func() {
						ui.Text(p.User.Name).Style(tokens.Font(t, t.WeightMedium)).Style(s.Of(s.FontSize(13.5), s.TextColor(t.FG)))
						ui.Text(p.User.Email).Style(tokens.Font(t, t.WeightRegular)).Style(s.Of(s.FontSize(12), s.TextColor(t.Muted), s.MaxLines(1), s.Ellipsis("…")))
					})
				})
				sep(t)
				// workspaces
				ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(0))).Role(ui.RoleGroup).Label("Workspaces").Children(func() {
					ui.Text("Workspaces").Style(tokens.Font(t, t.WeightRegular)).Style(s.Of(
						s.FontSize(11.5), s.FixedLineHeight(17), s.TextColor(t.Muted), s.Padding(6, t.Space2, t.Space1, t.Space2),
					))
					ui.For(func() []Workspace { return p.Workspaces }, func(w Workspace) string { return w.ID }, func(w Workspace) {
						item := func() {
							tileW := float32(0)
							if t.Style != tokens.Blueprint {
								if t.Style == tokens.Studio {
									tileW = 7 * 1.4
								} else {
									tileW = 7 * t.RK
								}
							}
							wb, wi := tileInk(t, w.Tint)
							ui.Box().Style(s.Of(
								s.Width(24), s.Height(24), s.Radius(tileW), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
								s.Background(wb), s.TextColor(wi),
							)).Children(func() {
								initial := w.Initial
								if initial == "" && w.Name != "" {
									initial = w.Name[:1]
								}
								ui.Text(initial).Style(tokens.Font(t, t.WeightMedium)).Style(s.FontSize(11))
							})
							ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.FixedLineHeight(19))).Children(func() {
								ui.Text(w.Name).Style(tokens.Font(t, t.WeightRegular)).Style(s.Of(
									s.FontSize(13), s.TextColor(t.FG),
									s.FontWeight(func() s.Weight {
										if wsSig.Get() == w.ID {
											return s.Weight(t.WeightMedium)
										}
										return s.Weight(t.WeightRegular)
									}),
								))
								if w.Detail != "" {
									ui.Text(w.Detail).Style(tokens.Font(t, t.WeightRegular)).Style(s.Of(s.FontSize(12), s.TextColor(t.Muted), s.NoWrap(true)))
								}
							})
							ui.Box().Style(s.Of(
								s.MarginLeft(s.AutoMargin), s.Width(12), s.Height(12), s.Align(s.Center), s.Justify(s.Center),
								s.Opacity(func() float32 {
									if wsSig.Get() == w.ID {
										return 1
									}
									return 0
								}),
								ui.Animate(motion.Transition(t, "fast", ui.Transition{Opacity: true})),
							)).Children(func() {
								ui.Icon(glyphs.Get("check", studio)).Style(s.Of(s.Width(12), s.Height(12), s.TextColor(t.AccentFG)))
							})
						}
						ui.ButtonBase().Style(tokens.Font(t, t.WeightRegular)).Label(w.Name).Role(ui.RoleMenuItemRadio).
							Checked(func() bool { return wsSig.Get() == w.ID }).OnClick(func() {
							wsSig.Set(w.ID)
							setOpen(false)
							note.Set("Switched to " + w.Name)
							if p.OnWorkspaceChange != nil {
								p.OnWorkspaceChange(w.ID)
							}
						}).Style(menuRow(t, itemR, menuHover)).Children(func() { ui.Dynamic(item) })
					})
				})
				sep(t)
				// the theme row: its icons on a three-way track with a sliding knob
				ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(10), s.Padding(2, 2, 2, t.Space2), s.Height(32))).Role(ui.RoleGroup).Label(p.ThemeLabel).Children(func() {
					ui.Icon(icon(t, "moon", studio)).Style(s.Width(16), s.Height(16), s.TextColor(t.FG2))
					ui.Text(p.ThemeLabel).Style(tokens.Font(t, t.WeightRegular)).Style(s.Of(s.FontSize(13), s.TextColor(t.FG)))
					ui.Box().Style(s.Grow(1))
					segStyle := s.Of(
						s.Position(s.Relative), s.Background(t.Chip), s.Radius(segRadius),
						s.Padding(2), s.Height(28),
					)
					if studio {
						segStyle = s.Of(segStyle, s.Shadow(s.BoxShadow{Inset: true, Spread: 1, Color: t.Hair}))
					}
					ui.Row().Style(segStyle).Children(func() {
						knob := s.Of(
							s.Position(s.Absolute), s.Top(2), s.Width(32), s.Height(24), s.Radius(knobRadius),
							s.Background(t.Surface),
							s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(0, 0, 0, 0.08)}),
							ui.Animate(motion.Transition(t, "base", ui.Transition{Position: true})),
							s.Left(func() float32 {
								idx := 0
								for i, c := range themeChoices {
									if themeOf() == c.Value {
										idx = i
									}
								}
								return 2 + float32(idx*32)
							}),
						)
						if t.Style == tokens.Blueprint {
							knob = s.Of(knob, s.Shadow(s.BoxShadow{Inset: true, Spread: 1, Color: tokens.Mix(t.Rail, t.Surface, 0.5)}))
						}
						ui.Box().Style(knob)
						for _, c := range themeChoices {
							c := c
							btnRadius := t.RadiusPill
							if t.Style == tokens.Blueprint {
								btnRadius = 0
							}
							ui.ButtonBase().Style(tokens.Font(t, t.WeightRegular)).Label(c.Label).Role(ui.RoleMenuItemRadio).
								Checked(func() bool { return themeOf() == c.Value }).OnClick(func() {
								setTheme(c.Value)
								note.Set("Theme set to " + c.Label)
								if p.OnThemeChange != nil {
									p.OnThemeChange(c.Value)
								}
							}).Style(s.Of(
								s.Position(s.Relative), s.ZIndex(1), s.Width(32), s.Height(24), s.Padding(0), s.Radius(btnRadius),
								s.Background(s.Transparent), s.Align(s.Center), s.Justify(s.Center),
								s.TextColor(func() s.Color {
									if themeOf() == c.Value {
										return t.FG
									}
									return t.Muted
								}),
								ui.Animate(motion.Transition(t, "fast", ui.Transition{Colors: true})),
							)).Children(func() {
								ui.Icon(icon(t, c.Icon, studio)).Style(s.Width(14), s.Height(14))
							})
						}
					})
				})
				// keyboard shortcuts
				ui.ButtonBase().Style(tokens.Font(t, t.WeightRegular)).Label("Keyboard shortcuts").Role(ui.RoleMenuItem).OnClick(func() {
					setOpen(false)
					setShortcuts(true)
				}).Style(menuRow(t, itemR, menuHover)).Children(func() {
					ui.Icon(icon(t, "keyboard", studio)).Style(s.Width(16), s.Height(16), s.TextColor(t.FG2))
					ui.Text("Keyboard shortcuts").Style(tokens.Font(t, t.WeightRegular)).Style(s.Of(s.Grow(1), s.FontSize(13), s.TextColor(t.FG)))
					ui.Box().Style(s.Of(
						s.Padding(1, 5), s.Radius(t.RadiusTiny), s.Background(lane1tokens.ChipFill(t)),
						s.Align(s.Center), s.FontSize(11), s.TextColor(t.FG2),
					)).Children(func() {
						ui.Text("?").Style(tokens.Font(t, t.WeightRegular)).Style(s.FontSize(11))
					})
				})
				sep(t)
				ui.ButtonBase().Style(tokens.Font(t, t.WeightRegular)).Label("Sign out").Role(ui.RoleMenuItem).OnClick(func() {
					signIn(false)
					setOpen(false)
					note.Set("Signed out of " + curOf().Name)
				}).Style(menuRow(t, itemR, menuHover)).Children(func() {
					ui.Icon(icon(t, "logout", studio)).Style(s.Width(16), s.Height(16), s.TextColor(t.FG2))
					ui.Text("Sign out").Style(tokens.Font(t, t.WeightRegular)).Style(s.Of(s.FontSize(13), s.TextColor(t.FG)))
				})
			})
		})

		// the shortcuts card under the bar, folded open and shut
		ui.Box().Style(s.Of(
			ui.Animate(&ui.Transition{Animation: motion.Animation(t, "base"), Size: true, Opacity: true}),
			s.Collapse(func() bool { return !keysSig.Get() }),
			s.Opacity(func() float32 {
				if keysSig.Get() {
					return 1
				}
				return 0
			}),
		)).Children(func() {
			cardPad := t.Space4
			keysHead := s.Of(s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(t.Space2), s.Height(20), s.MarginBottom(t.Space3), s.FontSize(13.5))
			keysStyle := s.Of(t.CardStyle(), s.Padding(cardPad), s.Radius(barRadius))
			if studio {
				keysStyle = s.Of(t.CardStyle(), s.Padding(0, t.Space4, t.Space4, t.Space4), s.Radius(barRadius))
				keysHead = s.Of(
					s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(t.Space2),
					s.Margin(0, -t.Space4, t.Space4, -t.Space4),
					s.Padding(t.Space4, t.Space4, t.Space4, t.Space4),
					s.Background(lane1tokens.Strip(t)), s.BorderWidth(0, 0, 1, 0), s.BorderColor(t.Line),
					s.Radius(barRadius, barRadius, 0, 0), s.FixedLineHeight(28),
				)
			}
			ui.Column().Style(keysStyle).Role(ui.RoleRegion).Label("Keyboard shortcuts").Children(func() {
				ui.Row().Style(keysHead).Children(func() {
					ui.Text("Keyboard shortcuts").Style(tokens.Font(t, t.WeightMedium)).Style(s.Of(s.FontSize(13.5), s.Grow(1), s.TextColor(t.FG)))
					closeW := float32(26)
					closeStyle := s.Of(
						s.Width(closeW), s.Height(closeW), s.Margin(-3, -7, -3, 0), s.Radius(avatarRadius),
						s.Align(s.Center), s.Justify(s.Center), s.Background(s.Transparent), s.TextColor(t.FG2),
						s.Hover(s.Background(t.Row), s.TextColor(t.FG)),
						ui.Animate(motion.Transition(t, "fast", ui.Transition{Colors: true})),
					)
					if studio {
						closeStyle = s.Of(
							s.Width(28), s.Height(28), s.Radius(avatarRadius),
							s.Align(s.Center), s.Justify(s.Center), s.Background(s.Transparent), s.TextColor(t.FG2),
							s.Hover(s.Background(t.Row), s.TextColor(t.FG)),
							ui.Animate(motion.Transition(t, "fast", ui.Transition{Colors: true})),
						)
					}
					ui.ButtonBase().Style(tokens.Font(t, t.WeightRegular)).Label("Close shortcuts").OnClick(func() { setShortcuts(false) }).Style(closeStyle).Children(func() {
						ui.Icon(glyphs.Get("x", studio)).Style(s.Width(12), s.Height(12))
					})
				})
				ui.Column().Style(s.Of(s.Gap(t.Space2))).Children(func() {
					for _, sc := range p.shortcuts() {
						ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(t.Space3))).Children(func() {
							ui.Row().Style(s.Of(s.Width(88), s.NoShrink(true), s.Gap(t.Space1))).Children(func() {
								for _, key := range sc.Keys {
									ui.Box().Style(s.Of(
										s.Padding(1, 5), s.Radius(t.RadiusTiny), s.Background(lane1tokens.ChipFill(t)),
										s.Align(s.Center), s.FontSize(11), s.TextColor(t.FG2),
									)).Children(func() {
										ui.Text(key).Style(tokens.Font(t, t.WeightRegular)).Style(s.FontSize(11))
									})
								}
							})
							ui.Text(sc.Label).Style(tokens.Font(t, t.WeightRegular)).Style(s.Of(s.FontSize(12.5), s.TextColor(t.FG2), s.Grow(1)))
						})
					}
				})
			})
		})

		// what changed, for screen readers only
		ui.Box().Style(s.Of(s.Width(1), s.Height(1), s.Overflow(s.Clip), s.Position(s.Absolute), s.Top(0), s.Left(0))).Role(ui.RoleStatus).Children(func() {
			ui.Text(func() string { return note.Get() }).Style(tokens.Font(t, t.WeightRegular)).Style(s.FontSize(1))
		})
	})
	return root
}

func menuRow(t tokens.Theme, itemR float32, hover s.Color) s.Attr {
	return s.Of(
		s.Width(s.Fill), s.Padding(7, t.Space2), s.Gap(10), s.Radius(itemR), s.Align(s.Center),
		s.Background(s.Transparent), s.Hover(s.Background(hover)),
		ui.Animate(motion.Transition(t, "fast", ui.Transition{Colors: true})),
	)
}

func sep(t tokens.Theme) {
	ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(1), s.Margin(t.Space1, 2), s.Background(t.Line))).Role(ui.RoleSeparator)
}

func actionRadius(t tokens.Theme) float32 {
	if t.Style == tokens.Blueprint {
		return 0
	}
	return t.RadiusPill
}

// tileInk is the workspace tile: the avatar fills for pb/pl/pr/pk/pm/pt/py/pp
// (designme.css:43-44). Studio draws every tile grey.
func tileInk(t tokens.Theme, tint string) (s.Color, s.Color) {
	if t.Style == tokens.Studio {
		return t.Chip, t.FG2
	}
	switch tint {
	case "pb":
		return s.Hex("#126fe6"), s.Hex("#ffffff")
	case "pl":
		return s.Hex("#834ff5"), s.Hex("#ffffff")
	case "pr":
		return s.Hex("#d73341"), s.Hex("#ffffff")
	case "pk":
		return s.Hex("#cf3288"), s.Hex("#ffffff")
	case "pm":
		return s.Hex("#27cf86"), s.Hex("#052616")
	case "pt":
		return s.Hex("#28c9d8"), s.Hex("#042428")
	case "py":
		return s.Hex("#e9ac1a"), s.Hex("#2a1d03")
	case "pp":
		return s.Hex("#fda154"), s.Hex("#301804")
	}
	return t.Chip, t.FG2
}

func icon(t tokens.Theme, name string, studio bool) *ui.SVG {
	path := icons[name]
	_ = t
	return ui.MustParseSVG([]byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">%s</svg>`, path)))
}

func chevron(studio bool) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><polyline points="4 6 8 10 12 6"/></svg>`))
}

var icons = map[string]string{
	"monitor":  `<rect x="2" y="3" width="12" height="8.5" rx="1"/><path d="M5.5 14h5M8 11.5V14"/>`,
	"sun":      `<circle cx="8" cy="8" r="3"/><path d="M8 1.5v1.6M8 12.9v1.6M1.5 8h1.6M12.9 8h1.6M3.4 3.4l1.1 1.1M11.5 11.5l1.1 1.1M12.6 3.4l-1.1 1.1M4.5 11.5l-1.1 1.1"/>`,
	"moon":     `<path d="M13 9.6A5.5 5.5 0 0 1 6.4 3a5.5 5.5 0 1 0 6.6 6.6z"/>`,
	"keyboard": `<rect x="1.5" y="3.5" width="13" height="9" rx="1.2"/><path d="M4 6h.5M7 6h.5M10 6h.5M4 8.5h.5M7 8.5h.5M10 8.5h.5M5 11h6"/>`,
	"logout":   `<path d="M9.5 2.5H4a1 1 0 0 0-1 1v9a1 1 0 0 0 1 1h5.5"/><path d="M10.5 5.5 13 8l-2.5 2.5M13 8H7"/>`,
}
