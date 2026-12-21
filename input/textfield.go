package input

import (
	"image"
	"image/color"
	"math"

	"gioui.org/font"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"golang.org/x/image/math/fixed"

	"github.com/reactivego/rx"
	"github.com/vibrantgio/components/internal/control"
	"github.com/vibrantgio/components/internal/focus"
	"github.com/vibrantgio/components/internal/surface"
	"github.com/vibrantgio/components/pointershape"
	"github.com/vibrantgio/mvu"
	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/theme"
	"github.com/vibrantgio/theme/tokens"
	"github.com/vibrantgio/theme/typeset"
)

type RenderState struct {
	Focused  bool
	Disabled bool

	// It fills the field's interior, and the focus ring composites over it: the
	// platform draws a field as a hairline around the surface beneath it rather
	// than as a box of its own, which the Save panel's field measures in both
	// appearances. The zero value — no colour — is the window's own plane.
	Surface color.NRGBA

	// When non-empty, Text is drawn in place of the placeholder in the text
	// colour. It has no effect on the live TextField, whose text is held by the
	// inner widget.Editor.
	Text string

	// A half-open rune range [Selection[0], Selection[1]) into Text. It has no
	// effect on the live TextField, whose selection is the inner widget.Editor's.
	// The zero value selects nothing, and neither does a range over an empty Text:
	// a prompt stands in for a value that is not there yet and cannot be selected.
	Selection [2]int

	// It is read by the search field alone: a bordered text field that is not a
	// search field has the platform's edge wherever it stands, which is what the
	// Save panel's field measures. The zero value is [Form].
	Variant Variant

	// It is read only where Variant is [Chrome]: the platform draws a search
	// field on a sidebar and one in a toolbar as two controls of different heights
	// and different fills. The zero value is [Sidebar].
	Region Region

	// It is drawn inside a search field at its trailing end, and it is read by
	// the search field alone.
	Count string
}

// The platform draws three different controls under one name: a bordered
// field on a form, a flat recess on chrome, and the find bar's field. Which
// one is drawn is the region the field is in, not a choice about prominence.
type Variant uint8

const (
	// The platform's hairline around the surface the field stands on, measured
	// off the Save panel's unfocused field. Its looking glass and prompt are
	// placed as the search field on System Settings' "add an input source" sheet
	// measures.
	Form Variant = iota
	// The platform's flat recess, measured off the field at the top of System
	// Settings' sidebar and off the one at the trailing end of Voice Memos'
	// toolbar. Which of the two is drawn is [Region].
	Chrome
	// Its interior is the platform's text background whatever the bar under it
	// is filled with. Escape is not taken by it, and Enter and
	// Shift+Enter are reported to the caller (see [SearchFieldProps.OnNext]).
	//
	// MEASURED, textedit-find-unfocused-{light,dark}.png: the field is 22 px
	// tall (y 37-58) with a 1 px edge, #f3f3f3 light; its interior is the
	// bar's #ffffff light and #1e1e1e dark on a #23292e bar. The looking
	// glass starts 9 clear columns after the edge column, and the text starts
	// 5 clear columns after the symbol.
	FindBar
)

// findBarFieldDp is the find bar field's height. The provenance is on
// [FindBar].
const findBarFieldDp unit.Dp = 22

// The platform draws one recess on a sidebar and another in a toolbar — a
// different height, a different fill, a different pair of insets — so the
// region the caller names settles which of the two is drawn. It is read only
// where the variant is [Chrome]: a field on a form stands in no chrome region.
type Region uint8

const (
	// The recess measured off the field at the top of System Settings' sidebar:
	// 28 px tall, [tokens.PlatformColors.SidebarSearchFill], no edge in either
	// appearance.
	Sidebar Region = iota
	// The recess measured off the field at the trailing end of Voice Memos'
	// toolbar: the density's toolbar control height,
	// [tokens.PlatformColors.ToolbarSearchFill], and in the dark appearance the
	// toolbar control's own highlight rim.
	Toolbar
)

// It is the one test the drawing branches on, said once so the height, the
// fill, the edge and the insets cannot part company.
func (s RenderState) onToolbar() bool { return s.Variant == Chrome && s.Region == Toolbar }

type TextFieldProps struct {
	Placeholder string

	// It fills the field's interior, and the platform's coverages composite over
	// it. It is a function of the colour set rather than a colour because a live
	// field outlives a change of scheme, and the fill it stands on is a different
	// colour on the other side of one.
	//
	// Leave it nil where the field stands on the window's own plane; state it
	// where the field stands on something else — a chrome rail's material, a card.
	Surface func(tokens.PlatformColors) color.NRGBA

	// An empty Description falls back to Placeholder.
	Description string

	// When non-empty, Seed pre-fills the editor when the field instance is
	// created. The field stays uncontrolled: a later Seed has no effect on a live
	// instance. Rebuild the field, keyed on an epoch, to reseed it.
	Seed string

	// When non-nil, it is called once when the field instance is created, with
	// the editor's focus tag. A rebuilt field (new epoch) calls it again with the
	// new instance's tag.
	FocusTag func(tag event.Tag)

	// When non-zero, every rune is drawn as Mask. The unmasked value is still
	// delivered through OnChange, Message and the editor's Text(); only the
	// on-screen display is obscured. The placeholder is never masked.
	Mask rune

	// When nil, the field is never disabled.
	Disabled rx.Observable[bool]

	// The gtx argument is the layout.Context active on the frame when the change
	// is processed, so the callback can emit mvu.MessageOp{Message: ...}.Add(gtx.Ops).
	OnChange func(gtx layout.Context, text string)

	// When nil, the field emits no mvu.MessageOp on a text change.
	Message any

	// A submit that clears the field leaves it with no typing. The field gives
	// the keys that it holds no typing for to the window's Undo, see
	// [WithWindowUndo].
	OnTyping func(gtx layout.Context, typing Typing)

	// When true, a carriage return submits rather than inserting a newline.
	// Chat-style inputs require it.
	Submit bool

	// When non-nil, it is invoked on each submit, and its return value is
	// wrapped in mvu.MessageOp and emitted on the current frame.
	SubmitMessage func(text string) any

	// After SubmitMessage and OnSubmit run, the editor is cleared. The gtx
	// argument is the layout.Context active on the frame when the submit is
	// processed, so the callback can emit mvu.MessageOp{Message: ...}.Add(gtx.Ops).
	OnSubmit func(gtx layout.Context, text string)

	// Leave it nil in normal use: the field then shapes its text with the theme's
	// shaper (Typography.Shaper()). The shaper's cache lives behind the Typography
	// value, so it survives the copy this component's map function makes of it.
	// Set it only when this field must shape with a different shaper than the
	// theme provides.
	//
	// A shaper is not safe to use from two goroutines; Gio lays the layout tree
	// out on the one goroutine that runs the event loop, which is what makes
	// sharing it correct.
	Shaper *text.Shaper
}

type resolvedTokens struct {
	platform tokens.PlatformColors
	body     tokens.TextStyle
	capBand  float32 // the prompt's cap height, in dp
	spacing  tokens.SpacingScale
	radius   tokens.RadiusScale
	density  tokens.Density
	shaper   *text.Shaper // nil in the Render* paths
}

// Zero fields of the role fall back to the shaper's
// defaults. Lay the returned label out with typeset.Layout rather than
// widget.Label.Layout: the role's line height is the height of the line box,
// which Gio does not give a single line on its own.
//
// The three values are what this field needs and a drawn line is not: a
// widget.Editor takes the font and the size directly, and [staticSelection]
// measures through text.Parameters built off the label's own MaxLines,
// Truncator, Alignment, WrapPolicy and line height. Nor is it a measured line:
// what [staticSelection] answers is one run's columns inside the line, not the
// line's own width, which is what [typeset.LineWidth] answers.
func bodyLabel(tok resolvedTokens) (font.Font, widget.Label, unit.Sp) {
	style := tok.body
	return typeset.Font(style, font.Normal), typeset.Label(style, 1), unit.Sp(style.Size)
}

// The field draws its prompt, its value and its selected run each on its own
// fill, so each picks its own font. Every font fontOn returns shapes to the
// advances and heights of f, so a measurement in f holds for the text drawn in
// it.
func fontOn(gtx layout.Context, f font.Font, size unit.Sp, fg, fill color.NRGBA) font.Font {
	return typeset.StemFontOn(typeset.WithFill(gtx, fill), f, float32(size), fg)
}

// Interaction state (editor content, focus) lives in the rx.Defer scope and
// persists across emissions.
func TextField(th rx.Observable[theme.Theme], props TextFieldProps) rx.Observable[layout.Widget] {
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
		// Allocated once per subscription — survives all theme and disabled
		// emissions for the lifetime of this TextField instance.
		editor := &widget.Editor{SingleLine: true, Submit: props.Submit, Mask: props.Mask}
		// The editor's area covers the text line, and a press anywhere else in
		// the drawn field focuses the editor through this tag's area.
		hitTag := new(int)
		in := newInsertion()
		if props.Seed != "" {
			editor.SetText(props.Seed)
		}
		typed := newTyping(editor.Text())
		if props.FocusTag != nil {
			props.FocusTag(editor)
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

				typed.keys(gtx, editor)
				for {
					ev, ok := editor.Update(gtx)
					if !ok {
						break
					}
					switch ev := ev.(type) {
					case widget.ChangeEvent:
						val := editor.Text()
						typed.changed(editor)
						if props.OnChange != nil {
							props.OnChange(gtx, val)
						}
						if props.Message != nil {
							mvu.MessageOp{Message: props.Message}.Add(gtx.Ops)
						}
					case widget.SubmitEvent:
						if props.SubmitMessage != nil {
							mvu.MessageOp{Message: props.SubmitMessage(ev.Text)}.Add(gtx.Ops)
						}
						if props.OnSubmit != nil {
							props.OnSubmit(gtx, ev.Text)
						}
						editor.SetText("")
						typed.reset("")
					}
				}
				typed.report(gtx, props.OnTyping)

				// Presses on the text line are also seen by the
				// editor's own area, which handles caret placement.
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
					}, adorn{})
				})
			}
		})
	})
}

func Render(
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
	return func(gtx layout.Context) layout.Dimensions {
		return focus.Around(gtx, func(gtx layout.Context) layout.Dimensions {
			return drawTextFieldStatic(gtx, shaper, placeholder, tok, s, adorn{})
		})
	}
}

// On chrome the interior is the platform's recess, a fill of the field's own;
// everywhere else it is the surface the field stands on, which is what the
// platform shows through a form field's hairline.
func fieldFill(p tokens.PlatformColors, s RenderState) color.NRGBA {
	switch {
	case s.onToolbar():
		return control.ToolbarRecess(p)
	case s.Variant == Chrome:
		return control.Recess(p)
	case s.Variant == FindBar:
		return p.TextBackground
	}
	return control.FieldFill(p, s.Surface)
}

// The floor is the field's own measured height and not the control height:
// the platform draws a field taller than the button standing beside it. The
// height is measured per control and per variant, and a field in a toolbar
// takes the toolbar control's height.
//
// MEASURED, voicememos-window.png and voicememos-sidebar-light.png: the
// toolbar search field spans y 8–43 dark and y 46–81 light, 36 px in both,
// the number every bordered control in the five stored toolbar bands reads
// at. The other heights are the readings density.go cites.
func fieldMinH(gtx layout.Context, tok resolvedTokens, s RenderState, ad adorn) int {
	switch {
	case s.onToolbar():
		return gtx.Dp(unit.Dp(tok.density.ToolbarControlHeight))
	case s.Variant == Chrome:
		return gtx.Dp(unit.Dp(tok.density.SidebarSearchFieldHeight))
	case s.Variant == FindBar:
		return gtx.Dp(findBarFieldDp)
	case ad.search:
		return gtx.Dp(unit.Dp(tok.density.SearchFieldHeight))
	}
	return gtx.Dp(unit.Dp(tok.density.TextFieldHeight))
}

// The edge a form field has at rest, and so the distance from that field's
// outer edge to its inner one. A field standing on chrome has no edge, so
// there the two are the same edge.
const hairlineDp unit.Dp = 1

// capsule rounds the ends fully, which every search field takes and
// a plain text field does not.
//
// MEASURED, systemsettings-add-input-source-search-{light,dark}.png: the
// search field on content is the form's hairline around the sheet's own
// fill, and its corner is half its height, a circular fit to the edge at its
// leading end giving a centreline radius of 12.34 against a 26 px height.
// A plain text field keeps the radius scale's corner.
//
// MEASURED, system-settings-grouped-box-{light,dark}.png: the sidebar
// recess's corner is half its height, a circular fit to its left end giving
// 14.7 against a 28 px height, the excess being the platform's continuous
// curve. MEASURED, voicememos-window.png: the toolbar recess is the same
// capsule at the toolbar control's height, and in the DARK appearance it
// has a 1 px rim the whole way round — x 643 and x 967 carry it as well as
// y 8 and y 43 — lighter than both its fill and the band, which is the
// highlight every bordered control in a dark toolbar band has. The pixel is
// #4d4d4d, which no alpha name lands: the separator over that fill gives
// #4a4a4a, three of 255 short, so the recess carries its own measured value
// (control.ToolbarSearchRim). Light, the band steps straight to the fill and
// there is no rim to draw.
//
// Focus replaces nothing: the field keeps the edge it draws at rest — its
// hairline, the toolbar recess's rim, or in the light appearance the recess's
// nothing at all — and has the library's one ring on that outline.
//
// The box is two nested fills rather than a stroke, which keeps the corner's
// antialiasing out of the golden images.
func drawFieldBox(gtx layout.Context, tok resolvedTokens, s RenderState, capsule bool, size image.Point, fill, edge color.NRGBA, shadow tokens.DropShadow) {
	rad := gtx.Dp(unit.Dp(tok.radius.Md))
	if capsule {
		rad = size.Y / 2
	}
	borderPx := 0
	switch {
	case s.onToolbar():
		// The rim is drawn only where the platform draws one: it answers no
		// colour in the light appearance, and a transparent border would
		// leave a ring of whatever stands behind the field.
		if edge.A > 0 {
			borderPx = gtx.Dp(hairlineDp)
		}
	case s.Variant != Chrome:
		borderPx = gtx.Dp(hairlineDp)
	}
	// A recess standing in a TOOLBAR band casts the bordered toolbar
	// control's drop shadow, and one on a sidebar casts none. MEASURED,
	// voicememos-sidebar-light.png: the band over the toolbar recess reads
	// 250 and the band under it 244, the same two bytes Finder's toolbar
	// pop-up leaves on its own white band — one shadow, drawn by whatever
	// bordered control stands in that band. MEASURED,
	// system-settings-grouped-box-light.png: the sidebar around its recess
	// reads the sidebar's own 249-250 in every row above and below it, so
	// the platform casts nothing there.
	//
	// It goes through the band's own pass, as every other bordered control
	// in a band does: recorded here and handed to op.Defer, so it is painted
	// after every column of the window has laid out and the reach past the
	// band is cut by the window rather than by whichever column the field
	// stands over. The field's own box is cut out of it, which is what makes
	// a shadow painted after the field land what one painted under it landed
	// — and while the field is FOCUSED the cut is the focus ring's footprint
	// instead, the box grown by the half of the band that lies past it. The
	// ring is drawn below and the shadow after it, so without the larger cut
	// the ramp runs over the band: this recess measured up to 11 of 255 of
	// shadow lying on its own ring.
	if s.onToolbar() {
		box := image.Rectangle{Max: size}
		cut, cutRad := box, rad
		if s.Focused && !s.Disabled {
			cut = focus.Footprint(gtx, box)
			cutRad = rad + focus.OutsidePx(gtx)
		}
		macro := op.Record(gtx.Ops)
		control.DrawToolbarShadowAround(gtx, box, rad, cut, cutRad, shadow)
		op.Defer(gtx.Ops, macro.Stop())
	}

	if borderPx > 0 {
		paint.FillShape(gtx.Ops, edge, clip.RRect{
			Rect: image.Rectangle{Max: size},
			SE:   rad, SW: rad, NE: rad, NW: rad,
		}.Op(gtx.Ops))
	}
	innerRad := rad - borderPx
	if innerRad < 0 {
		innerRad = 0
	}
	paint.FillShape(gtx.Ops, fill, clip.RRect{
		Rect: image.Rectangle{
			Min: image.Pt(borderPx, borderPx),
			Max: image.Pt(size.X-borderPx, size.Y-borderPx),
		},
		SE: innerRad, SW: innerRad, NE: innerRad, NW: innerRad,
	}.Op(gtx.Ops))

	if s.Focused && !s.Disabled {
		standsOn := surface.Or(s.Surface, tok.platform.WindowBackground)
		focus.Ring(gtx, image.Rectangle{Max: size}, rad,
			focus.RingColor(tok.platform, standsOn), focus.RingColor(tok.platform, fill))
	}
}

// A nil f is no answer: the field then stands on the level it belongs to,
// which control.FieldFill names.
func standsOn(f func(tokens.PlatformColors) color.NRGBA, p tokens.PlatformColors) color.NRGBA {
	if f == nil {
		return color.NRGBA{}
	}
	return f(p)
}

// MEASURED, mail-window.png: the toolbar search field's prompt occupies
// y 21–31 in a field of y 8–43, so the cap band's centre is the field's own
// centre row and a half pixel below it where the rounding falls that way.
// MEASURED, system-settings-grouped-box-{light,dark}.png: the sidebar field's
// prompt occupies y 70–80 in a field of y 61–88, the same relation.
//
// Centring the line box in place of the cap band leaves the baseline half a descender high,
// because the box the glyphs are centred in runs from the ascender to the
// descender while the band the reader sees runs from the cap height to the
// baseline.
//
// dims is the line box typeset.Layout reported, whose Baseline is measured up
// from its bottom edge. The offset is never negative: a line box taller than
// the field it is drawn in stays anchored to the field's top.
func promptOffset(gtx layout.Context, tok resolvedTokens, fieldH int, dims layout.Dimensions) int {
	if off := capBandOffset(gtx, tok, fieldH, dims); off > 0 {
		return off
	}
	return 0
}

// It is promptOffset without the clamp. A control whose row is shorter than
// the body role's line box — the checkbox's measured 22 px row is — takes this
// raw, so that the cap band lands where the platform puts it and the line box
// hangs above the row.
func capBandOffset(gtx layout.Context, tok resolvedTokens, rowH int, dims layout.Dimensions) int {
	scale := gtx.Metric.PxPerDp
	if scale == 0 {
		// A zero Metric is a 1-to-1 scale, which is how gtx.Dp reads it;
		// reading it the same way here keeps the two in step.
		scale = 1
	}
	baseline := int(math.Round(float64(float32(rowH)+tok.capBand*scale) / 2))
	return baseline - (dims.Size.Y - dims.Baseline)
}

func drawTextFieldLive(gtx layout.Context, shaper *text.Shaper, editor *widget.Editor, hitTag *int, in *insertion, placeholder, desc string, tok resolvedTokens, s RenderState, ad adorn) layout.Dimensions {
	padH := trailPad(gtx, s)
	minH := fieldMinH(gtx, tok, s, ad)
	f, wl, textSize := bodyLabel(tok)

	fillColor, textColor, edgeColor, phColor, shadowColor := textFieldColors(tok.platform, s)

	// The count is shaped before the insets are worked out: it stands inside
	// the field, so the room it takes comes out of the text's width.
	ad = ad.shapeCount(gtx, shaper, tok, s)

	fieldW := gtx.Constraints.Max.X
	lead, trail := ad.insets(gtx, tok, s, padH)
	innerW := fieldW - lead - trail
	if innerW < 1 {
		innerW = 1
	}
	textX := lead

	innerGtx := gtx
	innerGtx.Constraints = layout.Constraints{
		Min: image.Pt(0, 0),
		Max: image.Pt(innerW, gtx.Constraints.Max.Y),
	}

	semantic.ClassOp(semantic.Editor).Add(gtx.Ops)
	semantic.DescriptionOp(desc).Add(gtx.Ops)
	semantic.EnabledOp(!s.Disabled).Add(gtx.Ops)

	// The label is recorded so that the field can be sized before its
	// fill is drawn.
	mPhColor := op.Record(gtx.Ops)
	paint.ColorOp{Color: phColor}.Add(gtx.Ops)
	phMat := mPhColor.Stop()

	mPh := op.Record(gtx.Ops)
	contentDims := typeset.Layout(innerGtx, shaper, wl, fontOn(gtx, f, textSize, phColor, fillColor), textSize, placeholder, phMat)
	phCall := mPh.Stop()

	fieldH := contentDims.Size.Y
	if fieldH < minH {
		fieldH = minH
	}
	fieldSize := image.Pt(fieldW, fieldH)

	drawFieldBox(gtx, tok, s, ad.capsule(s), fieldSize, fillColor, edgeColor, shadowColor)

	offY := promptOffset(gtx, tok, fieldH, contentDims)

	if placeholderShows(editor.Len()) {
		st := op.Offset(image.Pt(textX, offY)).Push(gtx.Ops)
		phCall.Add(gtx.Ops)
		st.Pop()
	}

	mText := op.Record(gtx.Ops)
	paint.ColorOp{Color: textColor}.Add(gtx.Ops)
	textMat := mText.Stop()

	selFill, selRun := selectionPair(tok.platform, s.Focused)
	mSel := op.Record(gtx.Ops)
	paint.ColorOp{Color: selFill}.Add(gtx.Ops)
	selMat := mSel.Stop()

	// The editor is always laid out so it receives pointer and keyboard events.
	// Min.X = innerW keeps the event clip the full field width when the editor
	// is empty; otherwise the clip shrinks to the caret width.
	editorGtx := innerGtx
	editorGtx.Constraints = layout.Constraints{
		Min: image.Pt(innerW, 0),
		Max: image.Pt(innerW, contentDims.Size.Y),
	}
	// The editor shapes with the same SystemFont role as the placeholder label
	// so measured content height and caret metrics line up.
	if tok.body.LineHeight != 0 {
		editor.LineHeight = unit.Sp(tok.body.LineHeight)
		editor.LineHeightScale = 1
	}
	// The placeholder above went through typeset.Layout, which centres its
	// glyphs within the role's line box: half the line-height deficit sits above
	// the glyphs. The editor is a raw widget.Editor, and Gio baselines an
	// editor's first line at its own ascent — its share of the line height
	// all lands below the glyphs. Drawn at the same offY, the typed text would
	// stand half the deficit above the placeholder it replaces; offsetting the
	// editor down by that same half-deficit keeps the text, the caret and the
	// selection where the placeholder's text was, and inside the line box the
	// field was sized from.
	textShift := editorTextShift(innerGtx, shaper, wl, f, textSize, placeholder, phMat, contentDims.Size.Y)
	st := op.Offset(image.Pt(textX, offY+textShift)).Push(gtx.Ops)
	layoutEditor(editorGtx, editor, func(gtx layout.Context) layout.Dimensions {
		return editor.Layout(gtx, shaper, fontOn(gtx, f, textSize, textColor, fillColor), textSize, textMat, selMat)
	})
	// gioui.org/widget's editor paints the selection's fill only while it
	// holds focus, so the field paints that fill itself once focus has left;
	// while focused the editor has already laid it down and the field adds
	// the run alone.
	under := color.NRGBA{}
	if !s.Focused {
		under = selFill
	}
	paintSelectedRun(editorGtx, editor, shaper, fontOn(gtx, f, textSize, selRun, selFill), textSize, under, selRun)
	// The insertion point spans the field's line box, which starts textShift
	// above the editor's own top.
	ascent, lineH := lineBox(innerGtx, shaper, wl, f, textSize, placeholder, phMat)
	in.paint(editorGtx, editor, s.Focused, tok.platform, ascent+textShift, lineH, innerW)
	st.Pop()

	if !s.Disabled {
		pointershape.OverSize(gtx.Ops, fieldSize, pointer.CursorText)
	}

	// The looking glass and the xmark-circle mark are drawn over the field's own
	// fill and outside the editor's box, so neither can be typed over.
	ad.paint(gtx, tok, s, fieldSize, padH)

	// The pass op keeps the editor's own area receiving the presses that land
	// on the text line.
	cl := clip.Rect(image.Rect(0, 0, fieldW, fieldH)).Push(gtx.Ops)
	pass := pointer.PassOp{}.Push(gtx.Ops)
	event.Op(gtx.Ops, hitTag)
	pass.Pop()
	cl.Pop()
	in.target(gtx, fieldSize)

	return layout.Dimensions{Size: fieldSize}
}

// Focused, both are the platform's emphasized selected text names — MEASURED,
// save-dialog-{light,dark}.png: the focused field's selected "Untitled"
// plateaus at #000000 light and #ffffff dark, opaque, over #b4d8fd/#406489,
// where the label at 216/255 over those two fills would land 28 and 29 of 255
// off on the first channel.
//
// Unfocused, both are the platform's unemphasized selected text names:
// unemphasizedSelectedTextBackgroundColor, #dcdcdc light and #464646 dark,
// under unemphasizedSelectedTextColor, which AppKit answers as the opaque
// #000000 and #ffffff its emphasized twin carries (nscolors.tsv). The run is
// the platform's own name and not the field's label flattened, which at 216
// of 255 would land #222222 and #e3e3e3 on those two fills.
func selectionPair(p tokens.PlatformColors, focused bool) (fill, run color.NRGBA) {
	if focused {
		return p.SelectedTextBackground, p.SelectedText
	}
	return p.UnemphasizedSelectedTextBackground, p.UnemphasizedSelectedText
}

// Where fill carries a colour it is laid down inside that same box first, under
// the run: the editor paints the selection's own fill only while it holds
// focus, and a field that has lost the keyboard keeps its selection visible.
//
// gioui.org/widget's editor paints the run and the text over the selection
// from one material, so the second colour is drawn over the first:
// the editor lays itself out a second time in the selected colour, into a
// macro replayed under each selection box's clip.
//
// The second pass runs on a DISABLED context, which is what keeps it to the
// glyphs: that editor paints its caret only where the context is enabled and
// the selection's fill only where it holds focus, so neither is drawn twice.
// The field draws its own insertion point, see [insertion]. The pass records the
// pointer and key ops a second time under the editor's own tag, which the
// router keeps once per tag, and it reads no events at all: a disabled source
// delivers none.
//
// The boxes come from the editor's own Regions over its selection, so they are
// the columns and the line box the first pass painted the selection's fill
// across, in the editor's own coordinates.
func paintSelectedRun(gtx layout.Context, editor *widget.Editor, shaper *text.Shaper, f font.Font, size unit.Sp, fill, selected color.NRGBA) {
	if editor.SelectionLen() == 0 {
		return
	}
	start, end := editor.Selection()
	regions := editor.Regions(start, end, nil)
	if len(regions) == 0 {
		return
	}
	mMat := op.Record(gtx.Ops)
	paint.ColorOp{Color: selected}.Add(gtx.Ops)
	mat := mMat.Stop()

	mRun := op.Record(gtx.Ops)
	editor.Layout(gtx.Disabled(), shaper, f, size, mat, mat)
	run := mRun.Stop()

	for _, r := range regions {
		area := clip.Rect(r.Bounds).Push(gtx.Ops)
		if fill.A != 0 {
			paint.ColorOp{Color: fill}.Add(gtx.Ops)
			paint.PaintOp{}.Add(gtx.Ops)
		}
		run.Add(gtx.Ops)
		area.Pop()
	}
}

// The result is how far down the live editor must draw so its first
// line's glyphs land where typeset.Layout put the placeholder's: half the
// line-height deficit the placeholder's line box carries above its glyphs.
//
// corrected is the box typeset.Layout reported for txt; the natural glyph
// height is re-measured here from the same single-line layout — a hit in the
// shaper's cache, and measured against the text rather than the face, for the
// reason the typeset package documents: a line holding a fallback run is
// taller than its primary face and needs less added. The measurement drops
// the caller's vertical constraints exactly as typeset does, so the two
// halves of the deficit agree; the recorded ops are discarded.
//
// The shift is zero whenever typeset's correction is: no positive absolute
// line height, a LineHeightScale other than 1, or text already as tall as its
// box. It is never negative, so the editor never draws above the field's
// content offset.
func editorTextShift(gtx layout.Context, sh *text.Shaper, lbl widget.Label, f font.Font, size unit.Sp, txt string, material op.CallOp, corrected int) int {
	if gtx.Sp(lbl.LineHeight) <= 0 || lbl.LineHeightScale != 1 {
		return 0
	}
	m := gtx
	m.Constraints.Min.Y = 0
	m.Constraints.Max.Y = 1 << 20
	rec := op.Record(m.Ops)
	dims := lbl.Layout(m, sh, f, size, txt, material)
	rec.Stop()
	if d := corrected - dims.Size.Y; d > 0 {
		return d / 2
	}
	return 0
}

// ascent is how far a line's baseline stands below the top of the glyphs,
// and height is the box's height — the role's line height where the role
// sets one, and the glyphs' own height where it does not. Both are read off
// one line of txt, a hit in the shaper's cache.
func lineBox(gtx layout.Context, sh *text.Shaper, lbl widget.Label, f font.Font, size unit.Sp, txt string, material op.CallOp) (ascent, height int) {
	m := gtx
	m.Constraints.Min.Y = 0
	m.Constraints.Max.Y = 1 << 20
	one := lbl
	one.MaxLines = 1
	rec := op.Record(m.Ops)
	dims := one.Layout(m, sh, f, size, txt, material)
	rec.Stop()
	ascent, height = dims.Size.Y-dims.Baseline, dims.Size.Y
	if lh := gtx.Sp(lbl.LineHeight); lh > 0 && lbl.LineHeightScale == 1 {
		height = lh
	}
	return ascent, height
}

func drawTextFieldStatic(gtx layout.Context, shaper *text.Shaper, placeholder string, tok resolvedTokens, s RenderState, ad adorn) layout.Dimensions {
	padH := trailPad(gtx, s)
	minH := fieldMinH(gtx, tok, s, ad)
	f, wl, textSize := bodyLabel(tok)

	fillColor, textColor, edgeColor, phColor, shadowColor := textFieldColors(tok.platform, s)

	// The count is shaped before the insets are worked out: it stands inside
	// the field, so the room it takes comes out of the text's width.
	ad = ad.shapeCount(gtx, shaper, tok, s)

	fieldW := gtx.Constraints.Max.X
	lead, trail := ad.insets(gtx, tok, s, padH)
	innerW := fieldW - lead - trail
	if innerW < 1 {
		innerW = 1
	}
	textX := lead

	innerGtx := gtx
	innerGtx.Constraints = layout.Constraints{
		Min: image.Pt(0, 0),
		Max: image.Pt(innerW, gtx.Constraints.Max.Y),
	}

	labelText := placeholder
	labelColor := phColor
	if !placeholderShows(len(s.Text)) {
		labelText = s.Text
		labelColor = textColor
	}

	mLabelColor := op.Record(gtx.Ops)
	paint.ColorOp{Color: labelColor}.Add(gtx.Ops)
	labelMat := mLabelColor.Stop()

	mLabel := op.Record(gtx.Ops)
	labelDims := typeset.Layout(innerGtx, shaper, wl, fontOn(gtx, f, textSize, labelColor, fillColor), textSize, labelText, labelMat)
	labelCall := mLabel.Stop()

	fieldH := labelDims.Size.Y
	if fieldH < minH {
		fieldH = minH
	}
	fieldSize := image.Pt(fieldW, fieldH)

	drawFieldBox(gtx, tok, s, ad.capsule(s), fieldSize, fillColor, edgeColor, shadowColor)

	offY := promptOffset(gtx, tok, fieldH, labelDims)
	sel, selected := staticSelection(gtx, shaper, tok, s, labelText, innerW, labelDims.Size.Y)
	selFill, selRun := selectionPair(tok.platform, s.Focused)
	st := op.Offset(image.Pt(textX, offY)).Push(gtx.Ops)
	if selected {
		paint.FillShape(gtx.Ops, selFill, clip.Rect(sel).Op())
	}
	labelCall.Add(gtx.Ops)
	if selected {
		mSelColor := op.Record(gtx.Ops)
		paint.ColorOp{Color: selRun}.Add(gtx.Ops)
		selMat := mSelColor.Stop()

		mSelRun := op.Record(gtx.Ops)
		typeset.Layout(innerGtx, shaper, wl, fontOn(gtx, f, textSize, selRun, selFill), textSize, labelText, selMat)
		selRun := mSelRun.Stop()

		area := clip.Rect(sel).Push(gtx.Ops)
		selRun.Add(gtx.Ops)
		area.Pop()
	}
	if s.Focused && !s.Disabled && !selected {
		_, lineH := lineBox(innerGtx, shaper, wl, f, textSize, labelText, labelMat)
		x, dy := staticInsertionAt(gtx, shaper, fontOn(gtx, f, textSize, textColor, fillColor), wl, textSize, s.Text, innerW)
		drawInsertion(gtx, tok.platform, x, dy, lineH, innerW)
	}
	st.Pop()

	ad.paint(gtx, tok, s, fieldSize, padH)

	return layout.Dimensions{Size: fieldSize}
}

// The box is in the value's own coordinates. It answers false where nothing
// is selected — no range, or a prompt standing in for a value, which cannot
// be selected.
//
// It shapes the value with the parameters the paint pass shapes it with, so
// the shaper answers from its cache rather than shaping a second time, and it
// runs the shaper's glyphs to the end before the paint pass shapes anything: a
// shaper lays one document out at a time. The two ends are rounded as
// gioui.org/widget rounds the ends of an editor's own selection, so the live
// field and this one cover the same columns for the same run.
func staticSelection(gtx layout.Context, shaper *text.Shaper, tok resolvedTokens, s RenderState, txt string, maxW, box int) (image.Rectangle, bool) {
	from, to := s.Selection[0], s.Selection[1]
	if from > to {
		from, to = to, from
	}
	if shaper == nil || box <= 0 || s.Text == "" || txt != s.Text || to <= from {
		return image.Rectangle{}, false
	}
	f, wl, size := bodyLabel(tok)
	shaper.LayoutString(text.Parameters{
		Font:            f,
		PxPerEm:         fixed.I(gtx.Sp(size)),
		MaxLines:        wl.MaxLines,
		Truncator:       wl.Truncator,
		Alignment:       wl.Alignment,
		WrapPolicy:      wl.WrapPolicy,
		MaxWidth:        maxW,
		Locale:          gtx.Locale,
		LineHeight:      fixed.I(gtx.Sp(wl.LineHeight)),
		LineHeightScale: wl.LineHeightScale,
	}, txt)
	var lead, trail fixed.Int26_6
	at, found := 0, false
	for {
		g, ok := shaper.NextGlyph()
		if !ok {
			break
		}
		next := at + int(g.Runes)
		if next > from && at < to {
			l, r := g.X, g.X+g.Advance
			if !found || l < lead {
				lead = l
			}
			if !found || r > trail {
				trail = r
			}
			found = true
		}
		at = next
	}
	if !found || trail <= lead {
		return image.Rectangle{}, false
	}
	return image.Rect(lead.Round(), 0, trail.Round(), box), true
}

// The prompt is drawn in control.Placeholder, the same name
// components/picker's field trigger draws its prompt in, named once so the two
// cannot drift.
//
// The value is Label flattened onto the fill, not the opaque Text. MEASURED,
// voicememos-multi-folder-search-2026-09-18.png at 1x: the typed query
// standing unselected in the toolbar recess plateaus at #232323 over that
// recess's #e8e8e8 fill, which is Label's black at 216/255 flattened onto it
// to the byte, where Text's opaque black would read #000000.
//
// The interior is the surface the field stands on and not a fill of the
// field's own — control.FieldFill carries the measurement — so a field on a
// sidebar material is that material inside its hairline rather than a white
// box on it. Disabled does not move the interior: it is that same surface
// already, so there is nothing there to fade.
//
// Focus reaches none of the colours: the ring is laid on the outline the
// field already draws, so a focused field keeps the edge it has at rest.
func textFieldColors(p tokens.PlatformColors, s RenderState) (fill, foreground, edge, placeholder color.NRGBA, shadow tokens.DropShadow) {
	fill = fieldFill(p, s)
	foreground = vgcolor.Flatten(p.Label, fill)
	edge = control.Border(p)
	placeholder = control.Placeholder(p, fill)
	if s.onToolbar() {
		edge = control.ToolbarSearchRim(p)
		shadow = control.ToolbarShadowOf(p)
	}
	switch {
	case s.Disabled:
		foreground = vgcolor.Flatten(p.DisabledControlText, fill)
		placeholder = foreground
		edge = control.Faded(edge, surface.Or(s.Surface, p.WindowBackground))
		shadow = control.FadedShadow(shadow)
	}
	return
}

// It does not follow density, and neither does the leading inset
// adorn.insets carries.
//
// A field that draws no edge spends none. The sidebar recess is that field —
// MEASURED, system-settings-grouped-box-{light,dark}.png: it steps from the
// sidebar to its fill in one row with no stroke row on any side — so its
// trailing inset is the measured six and nothing else, and the xmark-circle mark
// standing in it lands where the measurement puts it rather than one column
// further in. The toolbar recess spends the column in both appearances even
// though the platform draws its rim in the dark one alone: it is the same
// control in both schemes and only whether the rim is visible moves, which is
// the rule adorn.symbolX spends at the leading end.
func trailPad(gtx layout.Context, s RenderState) int {
	if s.Variant == Chrome && s.Region == Sidebar {
		return gtx.Dp(control.TextTrailDp)
	}
	return gtx.Dp(hairlineDp) + gtx.Dp(control.TextTrailDp)
}
