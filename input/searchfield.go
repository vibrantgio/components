package input

import (
	"image"
	"image/color"
	"math"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"

	"github.com/reactivego/rx"
	"github.com/vibrantgio/components/icons"
	"github.com/vibrantgio/components/internal/control"
	"github.com/vibrantgio/components/internal/focus"
	"github.com/vibrantgio/components/pointershape"
	"github.com/vibrantgio/mvu"
	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/theme"
	"github.com/vibrantgio/theme/tokens"
	"github.com/vibrantgio/theme/typeset"
)

// It is centred on the mark and free to overhang the field. It is larger than
// the mark is drawn, because a mark a few dp across is not something a pointer
// can be asked to land on, and small enough not to reach past the field's own
// top and bottom. The dismissible chip's mark takes the same number, for the
// same reason.
const ClearHitDp = 24

// The two squares are different numbers because the platform draws the two
// marks at different sizes, and each square is chosen to land its own mark's
// measured extent. clearTrailDp is the clear space the platform leaves past
// the xmark-circle mark.
const (
	markDp        unit.Dp = 18
	clearMarkDp   unit.Dp = 24
	clearTrailDp  unit.Dp = 14
	sidebarLeadDp unit.Dp = 9
	sidebarGapDp  unit.Dp = 5
	toolbarLeadDp unit.Dp = 10
	toolbarGapDp  unit.Dp = 8
	formLeadDp    unit.Dp = 7
	formGapDp     unit.Dp = 4
	findBarLeadDp unit.Dp = 9
	findBarGapDp  unit.Dp = 5
	// findBarClearTrailDp is the clear mark's clear space to the field's edge,
	// and findBarCountGapDp its space from the count's box. The count's box
	// holds one clear column after a digit's last pixel, so a box gap of 3
	// gives the 4 clear columns the platform draws.
	findBarClearTrailDp unit.Dp = 6
	findBarCountGapDp   unit.Dp = 3
	// The find bar field's clear mark disc, across.
	findBarDiscDp unit.Dp = 11
)

type SearchFieldProps struct {
	Placeholder string

	// The zero value is Form. State Surface with it: the recess is opaque,
	// but the focus ring and the marks around it still composite onto the
	// chrome material the field stands on.
	Variant Variant

	// It is read only where Variant is [Chrome]. State [Toolbar] for a field
	// standing in a toolbar band; the zero value is [Sidebar], the recess a
	// sidebar carries.
	Region Region

	// It is a function of the colour set rather than a colour because a live
	// field outlives a change of scheme, and the fill it stands on is a
	// different colour on the other side of one. Leave it nil where the field
	// stands on the window's own plane; state it where the field stands on
	// something else, such as a chrome rail's material or a card.
	Surface func(tokens.PlatformColors) color.NRGBA

	// It is the screen-reader label. Empty falls back to
	// Placeholder.
	Description string

	// It pre-fills the editor only when the field instance is created; the
	// field stays uncontrolled.
	Seed string

	// If non-nil, it is called once when the field instance is created, with
	// the editor's focus tag.
	FocusTag func(tag event.Tag)

	// If non-nil, it is called once when the field instance is created, with a
	// function that empties the field. Emptying the field this way reports the
	// empty query on the next frame, through OnChange and Message like any
	// other edit.
	Clear func(clear func())

	// If non-nil, it is called once when the field instance is created, with a
	// function that replaces the field's text and selects all of it, with the
	// caret at its end. A platform field selects its text so when it takes the
	// keyboard, and the next key typed replaces the whole text. Setting the
	// text this way reports the new query on the next frame, through OnChange
	// and Message like any other edit.
	SetText func(set func(text string))

	// It gives the field's Undo and Redo as
	// [BorderlessTextFieldProps.OnTyping] gives them. The clear mark and
	// Escape are typing: the user made the field empty. A text that Clear or
	// SetText puts in the field leaves it with no typing. The field gives the
	// keys that it holds no typing for to the window's Undo, see
	// [WithWindowUndo].
	OnTyping func(gtx layout.Context, typing Typing)

	// If non-nil, it disables the field when it emits true. A disabled field
	// draws its marks faded with the rest of it and offers no clear.
	Disabled rx.Observable[bool]

	// Clearing emits an empty string through this callback like any other
	// edit.
	OnChange func(gtx layout.Context, text string)

	// If non-nil, the field emits mvu.MessageOp{Message} on every text change.
	Message any

	// If non-nil, it is emitted in addition to Message when the clear mark or
	// Escape empties the field. A nil ClearMessage means clearing is reported
	// as the change it is and nothing more.
	ClearMessage any

	// It is asked on every frame. An empty answer draws nothing and takes no
	// room. It is a function rather than a value because the count changes
	// with the content being searched and not with the theme, and a field
	// instance outlives both: what it reports has to be read on the frame it
	// is drawn on.
	Count func() string

	// OnNext and OnPrevious are called when Enter and Shift+Enter are pressed
	// in the field, and NextMessage and PreviousMessage are emitted as
	// mvu.MessageOp at the same time. They are read in the [FindBar] variant
	// alone.
	OnNext          func(gtx layout.Context)
	OnPrevious      func(gtx layout.Context)
	NextMessage     any
	PreviousMessage any

	// It overrides the theme's shaper. Leave it nil in normal use.
	Shaper *text.Shaper
}

// Escape in a field with text empties it, and the keyboard stays in the field;
// Escape in an empty field is not taken. Gio gives a key event to the first
// request in the frame that matches it, so a handler around the field that
// takes Escape when the field is empty asks for the key after the field has
// laid out. In the [FindBar] variant the field does not take Escape at all, so
// the handler that closes the find gets it with text typed or none.
func SearchField(th rx.Observable[theme.Theme], props SearchFieldProps) rx.Observable[layout.Widget] {
	disabled := props.Disabled
	if disabled == nil {
		disabled = rx.Of(false)
	}

	resolved := rx.SwitchMap(th, func(t theme.Theme) rx.Observable[resolvedTokens] {
		return rx.Map(
			rx.CombineLatest5(t.Platform, t.Typography, t.Spacing, t.Radius, t.Density),
			func(n rx.Tuple5[tokens.PlatformColors, tokens.Typography, tokens.SpacingScale, tokens.RadiusScale, tokens.Density]) resolvedTokens {
				typ := n.Second
				return resolvedTokens{
					platform: n.First,
					body:     typ.SystemFont,
					capBand:  typ.FaceMetrics(typ.SystemFont).CapHeight,
					spacing:  n.Third,
					radius:   n.Fourth,
					density:  n.Fifth,
					shaper:   typ.Shaper(),
				}
			},
		)
	})

	inputs := rx.CombineLatest2(resolved, disabled)

	return rx.Defer(func() rx.Observable[layout.Widget] {
		editor := &widget.Editor{SingleLine: true}
		hitTag := new(int)
		in := newInsertion()
		clear := &widget.Clickable{}
		if props.Seed != "" {
			editor.SetText(props.Seed)
		}
		typed := newTyping(editor.Text())
		if props.FocusTag != nil {
			props.FocusTag(editor)
		}
		if props.Clear != nil {
			props.Clear(func() {
				editor.SetText("")
				typed.reset("")
			})
		}
		if props.SetText != nil {
			props.SetText(func(text string) {
				editor.SetText(text)
				editor.SetCaret(editor.Len(), 0)
				typed.reset(editor.Text())
			})
		}

		return rx.Map(inputs, func(next rx.Tuple2[resolvedTokens, bool]) layout.Widget {
			tok, dis := next.First, next.Second

			shaper := props.Shaper
			if shaper == nil {
				shaper = tok.shaper
			}

			return func(gtx layout.Context) layout.Dimensions {
				if dis {
					gtx = gtx.Disabled()
				}
				in.begin(gtx, editor, !dis && gtx.Focused(editor))

				emit := func(val string) {
					if props.OnChange != nil {
						props.OnChange(gtx, val)
					}
					if props.Message != nil {
						mvu.MessageOp{Message: props.Message}.Add(gtx.Ops)
					}
				}

				// The mark is read before the editor is updated, so the
				// editor's update posts the empty change once, on the frame
				// the mark was pressed on. A double click on a mark is one
				// dismissal, so the presses collapse.
				typing := gtx.Focused(editor)
				cleared := false
				for clear.Clicked(gtx) {
					cleared = true
				}
				if cleared && !dis && editor.Len() > 0 {
					editor.SetText("")
					typed.alone(editor)
					if props.ClearMessage != nil {
						mvu.MessageOp{Message: props.ClearMessage}.Add(gtx.Ops)
					}
					if typing {
						// Pressing the mark takes the focus, and a reader who
						// was typing a query means to go on typing it. The
						// mark takes back what was searched for, not the
						// keyboard.
						gtx.Execute(key.FocusCmd{Tag: editor})
					}
				}

				// The find bar field reads Return and Enter before the editor
				// is updated: the editor asks for both keys too, and Gio gives
				// a key event to the first request in the frame that matches
				// it.
				if props.Variant == FindBar && !dis {
					for _, name := range []key.Name{key.NameReturn, key.NameEnter} {
						for {
							ev, ok := gtx.Event(key.Filter{Focus: editor, Name: name, Optional: key.ModShift})
							if !ok {
								break
							}
							ke, isKey := ev.(key.Event)
							if !isKey || ke.State != key.Press {
								continue
							}
							fn, msg := props.OnNext, props.NextMessage
							if ke.Modifiers.Contain(key.ModShift) {
								fn, msg = props.OnPrevious, props.PreviousMessage
							}
							if fn != nil {
								fn(gtx)
							}
							if msg != nil {
								mvu.MessageOp{Message: msg}.Add(gtx.Ops)
							}
						}
					}
				}

				typed.keys(gtx, editor)
				update := func() {
					for {
						ev, ok := editor.Update(gtx)
						if !ok {
							break
						}
						if _, isChange := ev.(widget.ChangeEvent); isChange {
							typed.changed(editor)
							emit(editor.Text())
						}
					}
				}
				update()

				// The filter is asked for only while there is text, read after
				// the editor has taken this frame's edits, because a key event
				// no filter asked for on the previous frame is not delivered
				// at all. On an empty field the key is not taken and is
				// delivered to the handlers around the field. The editor is
				// updated again after it is emptied, so it posts the empty
				// change once, on this frame.
				if !dis && editor.Len() > 0 && props.Variant != FindBar {
					escaped := false
					for {
						ev, ok := gtx.Event(key.Filter{Focus: editor, Name: key.NameEscape})
						if !ok {
							break
						}
						if ke, isKey := ev.(key.Event); isKey && ke.State == key.Press {
							escaped = true
						}
					}
					if escaped {
						editor.SetText("")
						typed.alone(editor)
						if props.ClearMessage != nil {
							mvu.MessageOp{Message: props.ClearMessage}.Add(gtx.Ops)
						}
						update()
					}
				}
				typed.report(gtx, props.OnTyping)

				for {
					ev, ok := gtx.Event(pointer.Filter{Target: hitTag, Kinds: pointer.Press})
					if !ok {
						break
					}
					if _, isPtr := ev.(pointer.Event); isPtr && !dis {
						gtx.Execute(key.FocusCmd{Tag: editor})
					}
				}

				desc := props.Description
				if desc == "" {
					desc = props.Placeholder
				}

				foc := !dis && gtx.Focused(editor)
				in.presses(gtx)

				// The focus band straddles the field's own box, so it is
				// collected inside whatever clips the field and painted here.
				return focus.Around(gtx, func(gtx layout.Context) layout.Dimensions {
					return drawTextFieldLive(gtx, shaper, editor, hitTag, in, props.Placeholder, desc, tok, RenderState{
						Focused:  foc,
						Disabled: dis,
						Surface:  standsOn(props.Surface, tok.platform),
						Variant:  props.Variant,
						Region:   props.Region,
					}, adorn{
						search:    true,
						clear:     true,
						showClear: !dis && editor.Len() > 0,
						clearBtn:  clear,
						clearDesc: desc,
						count:     count(props.Count),
					})
				})
			}
		})
	})
}

// Production code uses [SearchField]. The parameters are [Render]'s, and mean
// the same things.
func RenderSearch(
	shaper *text.Shaper,
	placeholder string,
	p tokens.PlatformColors,
	sp tokens.SpacingScale,
	rad tokens.RadiusScale,
	body tokens.TextStyle,
	d tokens.Density,
	s RenderState,
) layout.Widget {
	tok := resolvedTokens{platform: p, spacing: sp, radius: rad, body: body, capBand: body.FaceMetrics().CapHeight, density: d}
	ad := adorn{search: true, clear: true, showClear: !s.Disabled && s.Text != "", count: s.Count}
	return func(gtx layout.Context) layout.Dimensions {
		return focus.Around(gtx, func(gtx layout.Context) layout.Dimensions {
			return drawTextFieldStatic(gtx, shaper, placeholder, tok, s, ad)
		})
	}
}

func count(f func() string) string {
	if f == nil {
		return ""
	}
	return f()
}

func (a adorn) capsule(s RenderState) bool { return a.search || s.Variant == Chrome }

// The zero value is a plain text field: it reserves no width and draws
// nothing, which is what keeps one drawing serving both controls.
type adorn struct {
	search bool
	// The slot is held whether or not the mark is in it, so the text the
	// reader is typing never reflows when the field stops being empty.
	clear     bool
	showClear bool
	// Nil on the static path, which registers no target.
	clearBtn *widget.Clickable
	// It names, for a reader who cannot see the mark, the field the mark
	// empties.
	clearDesc string

	// Empty draws nothing and reserves nothing.
	count string
	// They are recorded before the field's insets are worked out, because the
	// room the count stands in is taken out of the text's width.
	countCall op.CallOp
	countDims layout.Dimensions
}

// It runs before the insets are worked out: the count stands inside the field
// and the room it takes comes out of the text's width, the way the two marks'
// does.
func (a adorn) shapeCount(gtx layout.Context, shaper *text.Shaper, tok resolvedTokens, s RenderState) adorn {
	if a.count == "" || shaper == nil {
		a.count = ""
		return a
	}
	fill := fieldFill(tok.platform, s)
	col := vgcolor.Flatten(tok.platform.SecondaryLabel, fill)
	if s.Variant == FindBar {
		col = control.Placeholder(tok.platform, fill)
	}
	if s.Disabled {
		col = vgcolor.Flatten(tok.platform.DisabledControlText, fill)
	}
	inner := typeset.WithFill(gtx, fill)
	inner.Constraints = layout.Constraints{Max: image.Pt(gtx.Constraints.Max.X, gtx.Constraints.Max.Y)}
	m := op.Record(gtx.Ops)
	a.countDims = typeset.Text(inner, shaper, a.count, tok.body, col, 1)
	a.countCall = m.Stop()
	return a
}

// It is the field's own number, not the density's control icon size, because
// the platform draws this symbol at a size of its own. MEASURED,
// mail-window.png (x 878-890) and voicememos-window.png (x 657-669): the
// magnifier covers 12.33 px across its marks, its lens 10.29 px across outside
// and its band 1.32 px. DERIVED: icons draws the search mark from unit 3.9 to
// unit 20.095 of its 24-unit grid and widens its band to the measured device
// width, half of that past each edge, so a square of S dp covers 16.195S/24 +
// 1.32 - 1.4S/24 px. The square that lands 12.33 is 17.86 dp; 18 is the whole
// dp nearest it and covers 12.27 px read off a render. Density does not move
// it: no stored capture holds a search field at the platform's small size.
func (a adorn) markPx(gtx layout.Context) int { return gtx.Dp(markDp) }

// The disc is a round form, so icons draws it to the set's measured round and
// curved allowance of 13 of its 24 units. At 24 dp one unit is one device
// pixel, so the disc comes out 13 px across against the 13.04 MEASURED off
// voicememos-multi-folder-search-2026-09-18.png (x 996-1009). The mark lays
// down no band and so takes none of the set's widening.
func (a adorn) clearPx(gtx layout.Context) int { return gtx.Dp(clearMarkDp) }

// clearEndPx is the field's own trailing edge to the last pixel the clear
// mark's disc covers, and clearLeadPx the same edge to its first. MEASURED,
// voicememos-multi-folder-search-2026-09-18.png: the disc runs x 996-1009 in a
// fill that runs to x=1023, so the mark ends 14 clear columns inside the
// field's own trailing edge. No other stored capture holds a clear control at
// all, so 14 is the one reading there is and it is spent as read. A field with
// an edge spends that edge's width before the clearance; the sidebar recess
// has no edge to spend. MEASURED, textedit-find-match-{light,dark}.png: the
// find bar field's disc ends at x=406 and its edge column is at x=413, so the
// find bar's mark ends 6 clear columns inside the edge.
func (a adorn) clearEndPx(gtx layout.Context, s RenderState) int {
	switch {
	case s.Variant == Chrome && s.Region == Sidebar:
		return gtx.Dp(clearTrailDp)
	case s.Variant == FindBar:
		return gtx.Dp(hairlineDp) + gtx.Dp(findBarClearTrailDp)
	}
	return gtx.Dp(hairlineDp) + gtx.Dp(clearTrailDp)
}

func (a adorn) clearLeadPx(gtx layout.Context, s RenderState) int {
	disc := float64(a.discPx(gtx, s))
	return a.clearEndPx(gtx, s) + int(math.Ceil(disc))
}

// In device pixels. MEASURED, textedit-find-match-{light,dark}.png: the find
// bar field's disc covers x 396–406 and y 43–54. The edge coverage puts its
// extent at 10.8 px across and 10.95 px down, so the disc is 11 px round; its
// centre falls on a row boundary, so it covers 12 rows. The other variants
// keep the 13 px disc that [adorn.clearPx] lands.
func (a adorn) discPx(gtx layout.Context, s RenderState) float32 {
	if s.Variant == FindBar {
		return float32(gtx.Dp(findBarDiscDp))
	}
	return icons.XmarkCircleDiscSizePx(a.clearPx(gtx))
}

// It includes the band's own widening: below 24 dp the set draws its band at a
// device width, and the drawing reaches half of that past each edge.
func (a adorn) drawingPx(gtx layout.Context) float32 {
	return icons.MagnifyingGlassDrawingSizePx(gtx, a.markPx(gtx))
}

// Every reading is taken from the field's inner edge, which is where the
// platform sets them. MEASURED, system-settings-grouped-box-{light,dark}.png:
// the sidebar recess carries no edge, so its inner edge is its own at x=18,
// and the symbol's first pixel is at x=27, 9 px in. MEASURED, mail-window.png:
// a toolbar search field's stroke is at x=867 and its fill begins at x=868,
// with the symbol's first pixel at x=878, 10 px in from that inner edge.
// MEASURED, systemsettings-add-input-source-search-{light,dark}.png: the field
// on content has its edge column at x=19, so its inner edge is at x=20, and
// the symbol's first pixel is at x=27, 7 px in.
//
// A field with an edge spends that edge's width before the inset, and spends
// it whatever the field's state, so focus, which replaces the edge with a
// wider ring, does not move the symbol. The toolbar recess spends the rim's
// column in the light appearance too, where the platform draws no rim: the box
// is the same control in both schemes, and no stored light toolbar outside
// Voice Memos holds a field to read the inset off.
//
// Voice Memos' own capsule sets its symbol 13 px in from its fill in both
// appearances, which is that application's number and not the platform's;
// Finder's dark toolbar field agrees with Mail's ten (fill from x=1158, symbol
// from x=1167).
func (a adorn) symbolX(gtx layout.Context, s RenderState) float32 {
	switch {
	case s.Variant == Chrome && s.Region == Sidebar:
		return float32(gtx.Dp(sidebarLeadDp))
	case s.Variant == Form:
		return float32(gtx.Dp(hairlineDp) + gtx.Dp(formLeadDp))
	case s.Variant == FindBar:
		return float32(gtx.Dp(hairlineDp) + gtx.Dp(findBarLeadDp))
	}
	return float32(gtx.Dp(hairlineDp) + gtx.Dp(toolbarLeadDp))
}

// MEASURED, system-settings-grouped-box-{light,dark}.png: the symbol's last
// pixel is at x=41 and the prompt's first at x=47, five clear columns between
// them. MEASURED, mail-window.png the same way: the symbol's last pixel is at
// x=890 and the prompt's first at x=899, eight clear columns. Voice Memos' own
// field leaves seven, which is that application's drawing as its 13 px inset
// is. MEASURED, systemsettings-add-input-source-search-{light,dark}.png: on
// the field on content the symbol's last pixel is at x=40 and the prompt's
// first at x=45, four clear columns.
func (a adorn) promptGapPx(gtx layout.Context, s RenderState) int {
	switch {
	case s.Variant == Chrome && s.Region == Sidebar:
		return gtx.Dp(sidebarGapDp)
	case s.Variant == Form:
		return gtx.Dp(formGapDp)
	case s.Variant == FindBar:
		return gtx.Dp(findBarGapDp)
	}
	return gtx.Dp(toolbarGapDp)
}

// The other variants keep their leading gap there. MEASURED,
// textedit-find-match-light.png: the count "8" ends at x=391 and the disc
// starts at x=396, 4 clear columns between them.
func (a adorn) countGapPx(gtx layout.Context, s RenderState) int {
	if s.Variant == FindBar {
		return gtx.Dp(findBarCountGapDp)
	}
	return a.promptGapPx(gtx, s)
}

func (a adorn) trailGapPx(gtx layout.Context, tok resolvedTokens) int {
	return gtx.Dp(unit.Dp(tok.spacing.S2))
}

// Both are measured from the field's own edges. The gap is spent from the last
// pixel column the looking glass covers, not from the fraction of a column its
// drawing ends on: the symbol is placed at a fraction of a pixel so its lens
// lands where the platform draws it, and a drawing ending mid-column still
// covers that column. Rounding the end down would spend one of the gap's
// columns on the drawing and leave the platform's measured clear space a
// column short.
func (a adorn) insets(gtx layout.Context, tok resolvedTokens, s RenderState, padH int) (lead, trail int) {
	lead = gtx.Dp(hairlineDp) + gtx.Dp(control.TextLeadDp)
	trail = padH
	if a.search {
		end := int(math.Ceil(float64(a.symbolX(gtx, s) + a.drawingPx(gtx))))
		lead = end + a.promptGapPx(gtx, s)
	}
	if a.clear {
		trail = a.clearLeadPx(gtx, s) + a.trailGapPx(gtx, tok)
	}
	if a.count != "" {
		trail += a.countDims.Size.X + a.countGapPx(gtx, s)
	}
	return lead, trail
}

// A mark drawn in the text colour reads as content the reader put there.
// MEASURED, system-settings-grouped-box-{light,dark}.png: the looking glass
// and the prompt in the sidebar's recess are one colour, and it is that
// coverage over the recess, #747474 on the light #e8e8e8, to the byte.
func (a adorn) paint(gtx layout.Context, tok resolvedTokens, s RenderState, field image.Point, padH int) {
	if !a.search && !a.clear {
		return
	}
	// Both marks stand inside the field, so both are flattened onto the
	// field's own fill: the platform's names carry a coverage.
	slot := a.markPx(gtx)
	fill := fieldFill(tok.platform, s)
	col := vgcolor.Flatten(tok.platform.SecondaryLabel, fill)
	if s.Disabled {
		col = vgcolor.Flatten(tok.platform.DisabledControlText, fill)
	}

	if a.search {
		if g := icons.Mark(icons.MagnifyingGlass); g != nil {
			// The square is placed off the drawing inside it rather than off
			// its own edges, and at a fraction of a pixel, because both
			// numbers the platform gives are the symbol's: its first pixel 9
			// in, and its lens — not its bounding box — on the field's centre
			// row. Rounding the square to whole pixels instead would split
			// the lens's band across two columns and draw it grey.
			x := a.symbolX(gtx, s) - icons.MagnifyingGlassDrawingOriginPx(gtx, slot)
			y := float32(field.Y)/2 - icons.MagnifyingGlassLensCentre*float32(slot)
			st := op.Affine(f32.Affine2D{}.Offset(f32.Pt(x, y))).Push(gtx.Ops)
			g(gtx, slot, col)
			st.Pop()
		}
	}
	if a.count != "" {
		x := field.X - padH - a.promptGapPx(gtx, s) - a.countDims.Size.X
		if a.clear {
			x = field.X - a.clearLeadPx(gtx, s) - a.countGapPx(gtx, s) - a.countDims.Size.X
		}
		st := op.Offset(image.Pt(x, promptOffset(gtx, tok, field.Y, a.countDims))).Push(gtx.Ops)
		a.countCall.Add(gtx.Ops)
		st.Pop()
	}
	if a.clear && a.showClear {
		// The clear mark is drawn in the platform's control text where the
		// looking glass and the prompt are drawn in its secondary label:
		// neither of those is operated, where this mark is a control the
		// reader presses. MEASURED,
		// voicememos-multi-folder-search-2026-09-18.png: the disc's plateau is
		// #232323 on the field's #e8e8e8 fill, which is black at 216 of 255
		// over it to the byte. Label carries that same coverage in both
		// appearances, so the pixel cannot tell the two names apart and the
		// name follows what the part is.
		mark := a.clearPx(gtx)
		disc := a.discPx(gtx, s)
		// The set draws the disc at a fixed fraction of the square. A disc
		// of another size scales the whole mark, so the cross keeps its
		// proportion to the disc.
		k := disc / icons.XmarkCircleDiscSizePx(mark)
		clearCol := vgcolor.Flatten(tok.platform.ControlText, fill)
		if s.Variant == FindBar {
			// MEASURED, textedit-find-match-{light,dark}.png: the find bar
			// field's disc plateau is #7f7f7f light and #9a9a9a dark, the
			// platform's placeholder text over the field's fill.
			clearCol = control.Placeholder(tok.platform, fill)
		}
		// The square is placed off the DISC inside it, and at a fraction of a
		// pixel, because the number the platform gives is the disc's: its last
		// pixel the measured clearance inside the field's own trailing edge,
		// and its centre on the field's centre row.
		x := float32(field.X-a.clearEndPx(gtx, s)) - disc
		y := float32(field.Y)/2 - disc/2
		if g := icons.Mark(icons.XmarkCircle); g != nil {
			o := icons.XmarkCircleDiscOriginPx(mark) * k
			st := op.Affine(f32.Affine2D{}.Scale(f32.Pt(0, 0), f32.Pt(k, k)).Offset(f32.Pt(x-o, y-o))).Push(gtx.Ops)
			g(gtx, mark, clearCol)
			st.Pop()
		}
		a.registerClear(gtx, image.Pt(int(x), int(y)), int(disc))
	}
}

// The slot the mark stands in was taken out of the text's width before the
// editor was laid out, so the target overlaps nothing the reader types into.
// It is registered after the editor's area, which is what makes it take the
// pointer where the two nevertheless meet.
func (a adorn) registerClear(gtx layout.Context, origin image.Point, mark int) {
	if a.clearBtn == nil {
		return
	}
	target := max(gtx.Dp(unit.Dp(ClearHitDp)), mark)
	off := op.Offset(image.Pt(origin.X-(target-mark)/2, origin.Y-(target-mark)/2)).Push(gtx.Ops)
	a.clearBtn.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.ClassOp(semantic.Button).Add(gtx.Ops)
		// What the mark empties is this field, and a reader reaching it
		// should be told which one rather than a word this package invented.
		semantic.LabelOp(a.clearDesc).Add(gtx.Ops)
		semantic.EnabledOp(true).Add(gtx.Ops)
		pointershape.OverSize(gtx.Ops, image.Pt(target, target), pointer.CursorPointer)
		return layout.Dimensions{Size: image.Pt(target, target)}
	})
	off.Pop()
}
