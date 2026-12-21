package picker

import (
	"image"
	"image/color"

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

	"github.com/reactivego/rx"
	"github.com/vibrantgio/components/attachment"
	"github.com/vibrantgio/components/internal/control"
	"github.com/vibrantgio/components/internal/focus"
	"github.com/vibrantgio/components/internal/surface"
	"github.com/vibrantgio/components/list"
	"github.com/vibrantgio/components/scrollbar"
	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/theme"
	"github.com/vibrantgio/theme/tokens"
	"github.com/vibrantgio/theme/typeset"
)

// The line round the open menu's plane is this wide; the trigger draws no edge.
const edgeDp = unit.Dp(1)

// A component cannot see the window from inside its own layout, so the
// outside-press absorber reaches further than any display, and whatever the
// field stands in clips it back.
const dismissReach = unit.Dp(8192)

// The open menu stands over the trigger, and the room the caller reports
// pushes it. Drop settles only a menu taller than the whole room: it says
// which end of the room the capped menu is anchored to: DropUp the room
// above the trigger and DropDown the room below.
type Drop uint8

const (
	DropDown Drop = iota

	DropUp
)

// The zero value is a closed, unfocused, enabled field. Production code gets
// its state from [Field]; this struct is for golden-image tests.
type FieldState struct {
	Open     bool
	Focused  bool
	Disabled bool
	Selected int
	Options  []string

	// A press wins over a hover, and a trigger whose menu stands (Open) takes
	// the pressed drawing too.
	Hovered bool
	Pressed bool

	// A switched-off trigger fades toward this fill. The zero value is the
	// window's own plane.
	Surface color.NRGBA

	Drop Drop

	// The available room may tighten it and can never loosen it. The zero value
	// states no preference.
	MaxHeight unit.Dp

	// The values are the pixels between the trigger's top edge and the
	// container's top, and between its bottom edge and the container's bottom.
	// It is asked on every frame the menu stands, before the menu is laid out.
	// Nil bounds the menu by the window alone.
	AvailableRoom func(gtx layout.Context) (above, below int)

	// The trigger shows it while Selected names no option.
	Placeholder string

	// The trigger shows it when there is nothing to pick at all.
	NoOptions string
}

type FieldProps struct {
	// The screen-reader label.
	Description string

	Options []string

	// Read on subscribe only: a later value does not move a running instance.
	// Rebuild the subscription to reseed it.
	Selected int

	Drop Drop

	// The available room may tighten it and can never loosen it. The zero value
	// states no preference. A caller that reports no room and holds a catalogue
	// wants a number here: uncapped and unbounded, the far end of the list is
	// drawn past the bottom of the window, where nothing operates it.
	MaxHeight unit.Dp

	// Asked on every frame the menu is open, for the rectangle the menu may be
	// placed in, in the field's coordinates with the trigger's top-left corner at
	// the origin; a caller passes
	// [github.com/vibrantgio/components/attachment.AvailableRoom] itself.
	// Gio gives a component no readback of the transform or the clip its
	// ancestors imposed, so only the window knows where the trigger is.
	// Where a layout above set [github.com/vibrantgio/components/attachment.Surfaces]
	// on the context, a field given an AvailableRoom records the open menu there
	// and does not call this function. Nil leaves the menu bounded by the window alone.
	AvailableRoom func(gtx layout.Context) image.Rectangle

	// The prompt's own foreground draws it, so an unanswered field cannot look
	// like an answered one. The empty string draws an empty trigger.
	Placeholder string

	// A field offered an empty option list draws it and opens no menu.
	NoOptions string

	Disabled rx.Observable[bool]

	// The gtx argument is the context of the frame the selection is processed
	// in, so a consumer may emit mvu.MessageOp{Message: …}.Add(gtx.Ops) from
	// inside it.
	OnSelect func(gtx layout.Context, index int)

	// If non-nil, it is emitted as mvu.MessageOp into the frame's ops on every
	// selection.
	Message any

	// The control text, the overlays and the disabled fade carry a coverage
	// rather than a colour, so what they land as depends on this fill. The zero
	// value is the window's own plane.
	Surface color.NRGBA

	// The open menu's bar passes through it once the available room caps the
	// menu. An application applies the platform's "Show scroll bars" setting
	// here.
	Scrollbar func(scrollbar.Style) scrollbar.Style

	// Nil uses the theme's shaper. A shaper is not safe to use from two
	// goroutines; Gio lays the tree out on the one goroutine that runs the event
	// loop, which makes sharing it correct.
	Shaper *text.Shaper
}

// While the menu stands, a press elsewhere, a scroll that carries the
// trigger, and Escape close it. A closed field asks for none of them, so a
// dialog that hosts the field keeps its own Escape until a menu stands.
func Field(th rx.Observable[theme.Theme], props FieldProps) rx.Observable[layout.Widget] {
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
					spacing:  n.Third,
					radius:   n.Fourth,
					density:  n.Fifth,
					shaper:   typ.Shaper(),
					bar:      menuBar(n.First, props.Scrollbar),
				}
			},
		)
	})

	inputs := rx.CombineLatest2(resolved, disabled)

	return rx.Defer(func() rx.Observable[layout.Widget] {
		var trigger widget.Clickable
		optClicks := make([]widget.Clickable, len(props.Options))
		var open bool
		selected := props.Selected
		rows := list.NewState()
		rows.Select(selected)
		rows.Reveal(selected)
		var outside int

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

				// Dismissal first, so a press that leaves the menu cannot
				// also be read as a press that opens it.
				if open && dismissed(gtx, &outside, &trigger, rows.Focus()) {
					open = false
				}
				for trigger.Clicked(gtx) {
					open = !open
					if open {
						// An open menu holds the keyboard, as the platform's does, and that makes
						// Escape operable: a key filter is bound to a focus, and a pointer press
						// moves focus nowhere on its own.
						gtx.Execute(key.FocusCmd{Tag: &trigger})
						// A menu that opens showing the top of a catalogue
						// hides the answer the field is already holding.
						rows.Reveal(selected)
					}
				}
				for i := range optClicks {
					for optClicks[i].Clicked(gtx) {
						selected = i
						open = false
						dispatch(gtx, props.OnSelect, props.Message, i)
					}
				}
				if rows.Selected() != selected {
					rows.Select(selected)
				}

				foc := !dis && gtx.Focused(&trigger)

				// A row the keys moved to is read after the menu is laid
				// out, because the menu's rows take the keys as they are
				// laid out. Where a layout above records the menu, that is
				// later in the frame than this field.
				settled := func(gtx layout.Context) {
					if moved := rows.Selected(); open && moved >= 0 && moved != selected {
						selected = moved
						dispatch(gtx, props.OnSelect, props.Message, moved)
					}
				}

				// The focus band straddles the trigger's own box, and a
				// Clickable clips what it wraps to that box, so the band is
				// collected inside and painted here, outside it.
				dims := focus.Around(gtx, func(gtx layout.Context) layout.Dimensions {
					return layoutFieldLive(gtx, shaper, &trigger, optClicks, rows, &outside, tok, props.Description, FieldState{
						Open:        open,
						Focused:     foc,
						Disabled:    dis,
						Selected:    selected,
						Options:     props.Options,
						Drop:        props.Drop,
						MaxHeight:   props.MaxHeight,
						Placeholder: props.Placeholder,
						NoOptions:   props.NoOptions,
						Surface:     props.Surface,
					}, props.AvailableRoom, settled)
				})
				return dims
			}
		})
	})
}

// The absorber is registered under the trigger and the rows, so they answer
// presses inside their own bounds first, and the press that dismisses a
// menu is not also a press on the dialog behind it. It declares no scroll
// range, so the scroller still takes the whole wheel and the menu leaves on
// the same frame. A capped menu's own rows are hit first and consume the
// wheel there, so scrolling inside the menu is not scrolling past it. Escape
// is drained in the field's own layout, which runs
// before a surrounding dialog asks for the same key; a key event is
// delivered once, to the first handler that asks for it.
func dismissed(gtx layout.Context, outside *int, keys ...event.Tag) bool {
	leave := false
	for {
		e, ok := gtx.Event(pointer.Filter{Target: outside, Kinds: pointer.Press | pointer.Scroll})
		if !ok {
			break
		}
		if pe, ok := e.(pointer.Event); ok && (pe.Kind == pointer.Press || pe.Kind == pointer.Scroll) {
			leave = true
		}
	}
	for _, tag := range keys {
		for {
			e, ok := gtx.Event(key.Filter{Focus: tag, Name: key.NameEscape})
			if !ok {
				break
			}
			if ke, ok := e.(key.Event); ok && ke.State == key.Press {
				leave = true
			}
		}
	}
	return leave
}

// The shaper is required: pass tokens.Typography.Shaper(), or in a golden
// test its DeterministicShaper. body is the SystemFont role's whole text
// style and d the density; tokens.DefaultTypography.SystemFont and
// tokens.Comfortable give the default desktop look.
func RenderField(
	shaper *text.Shaper,
	p tokens.PlatformColors,
	sp tokens.SpacingScale,
	rad tokens.RadiusScale,
	body tokens.TextStyle,
	d tokens.Density,
	s FieldState,
) layout.Widget {
	tok := resolvedTokens{platform: p, spacing: sp, radius: rad, body: body, density: d, bar: menuBar(p, nil)}
	return func(gtx layout.Context) layout.Dimensions {
		return focus.Around(gtx, func(gtx layout.Context) layout.Dimensions {
			return drawField(gtx, shaper, tok, s)
		})
	}
}

// Where a layout above set [attachment.Surfaces] on the context, the field
// records the open menu there: that layout places the field only after it
// measures it, so the field cannot read the available room now.
func layoutFieldLive(gtx layout.Context, shaper *text.Shaper, trigger *widget.Clickable, optClicks []widget.Clickable, rows *list.State, outside *int, tok resolvedTokens, desc string, s FieldState, room func(gtx layout.Context) image.Rectangle, settled func(gtx layout.Context)) layout.Dimensions {
	marked := s
	marked.Hovered = trigger.Hovered()
	marked.Pressed = trigger.Pressed()

	layoutTrigger := func(gtx layout.Context) layout.Dimensions {
		return trigger.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			semantic.Button.Add(gtx.Ops)
			if desc != "" {
				semantic.DescriptionOp(desc).Add(gtx.Ops)
			}
			return drawTrigger(gtx, shaper, tok, marked)
		})
	}

	if !s.Open || len(s.Options) == 0 {
		return layoutTrigger(gtx)
	}

	// Registered before the trigger and the rows, so both win for presses
	// inside their own bounds.
	m := gtx.Dp(dismissReach)
	area := clip.Rect{
		Min: image.Pt(-m, -m),
		Max: image.Pt(gtx.Constraints.Max.X+m, gtx.Constraints.Max.Y+m),
	}.Push(gtx.Ops)
	event.Op(gtx.Ops, outside)
	area.Pop()

	triggerDims := layoutTrigger(gtx)

	// The side and the cap are settled before the menu is laid out, because
	// the menu is laid out against the side it lands on and the cap is the
	// height that side leaves.
	place := func(gtx layout.Context, s FieldState) {
		offsetY, capPx := fitMenu(gtx, shaper, tok, s)
		menuMacro := op.Record(gtx.Ops)
		menuDims := layoutMenuLive(gtx, shaper, optClicks, rows, tok, MenuState{
			Options:  s.Options,
			Selected: s.Selected,
			Hovered:  hoveredRow(optClicks),
		}, capPx)
		floatMenu(gtx, offsetY, tok, menuMacro.Stop(), menuDims)
		settled(gtx)
	}

	field := gtx
	if room != nil && attachment.Record(gtx, func(gtx layout.Context, r image.Rectangle) {
		// The values are the placing layout's, so no Surfaces is set while the
		// menu is laid out, and the available room on them is r, in the field's
		// own coordinates.
		mgtx := field
		mgtx.Ops, mgtx.Values = gtx.Ops, gtx.Values
		s.AvailableRoom = aboveAndBelow(r, tok)
		if s.AvailableRoom != nil {
			mgtx = attachment.WithAvailableRoom(mgtx, r)
		}
		place(mgtx, s)
	}) {
		return triggerDims
	}
	if room != nil {
		s.AvailableRoom = aboveAndBelow(room(gtx), tok)
	}
	place(gtx, s)
	return triggerDims
}

// This platform's pop-up button opens the catalogue around its title, so
// the title the reader was looking at does not move and the pointer is
// already on it. The result is measured from the trigger's top edge;
// heights are the rows' own heights in order, triggerH the trigger's.
func alignOverTrigger(heights []int, selected, triggerH int) int {
	if selected < 0 || selected >= len(heights) {
		return 0
	}
	before := 0
	for _, h := range heights[:selected] {
		before += h
	}
	return (triggerH-heights[selected])/2 - before
}

// A capped menu is a viewport and its rows move under it, so it has no row
// to pin to the trigger and its room places it. With no room reported, the
// cap is anchored to the trigger: DropDown begins at the trigger's top edge
// and DropUp ends at its foot.
func fitMenu(gtx layout.Context, shaper *text.Shaper, tok resolvedTokens, s FieldState) (offsetY, capPx int) {
	if !s.Open || len(s.Options) == 0 {
		return 0, capPixels(gtx, s.MaxHeight)
	}

	// What the menu would draw uncapped, row by row, so a cap can end on a
	// row's edge and the held row can be found.
	heights := rowHeights(gtx, shaper, tok, MenuState{Options: s.Options, Selected: s.Selected})
	uncapped := 0
	for _, h := range heights {
		uncapped += h
	}
	triggerH := gtx.Dp(unit.Dp(tok.density.ControlHeight))

	// The room in the trigger's own coordinates, its top edge at zero.
	top, bottom := 0, triggerH
	if s.AvailableRoom != nil {
		above, below := s.AvailableRoom(gtx)
		top, bottom = -above, triggerH+below
	}

	height := uncapped
	if prefer := capPixels(gtx, s.MaxHeight); prefer > 0 && prefer < height {
		height = wholeRows(heights, prefer)
	}
	if s.AvailableRoom != nil && height > bottom-top {
		height = wholeRows(heights, bottom-top)
	}

	if height >= uncapped {
		want := alignOverTrigger(heights, s.Selected, triggerH)
		if s.AvailableRoom != nil {
			want = attachment.Inward(want, uncapped, top, bottom)
		}
		return want, 0
	}

	if s.Drop == DropUp {
		if s.AvailableRoom != nil {
			return top, height
		}
		return triggerH - height, height
	}
	if s.AvailableRoom != nil {
		return bottom - height, height
	}
	return 0, height
}

// Where no window set the available room, r is the unbounded rectangle and
// bounds nothing, so nothing is derived and the menu is bounded by the
// window alone. The unbounded rectangle is known by its size, not its position: a layout
// that places surfaces at an offset moves it by that offset, and the moved
// rectangle still bounds nothing.
func aboveAndBelow(r image.Rectangle, tok resolvedTokens) func(gtx layout.Context) (above, below int) {
	if r.Size() == unreported.Size() {
		return nil
	}
	return func(gtx layout.Context) (above, below int) {
		return -r.Min.Y, r.Max.Y - gtx.Dp(unit.Dp(tok.density.ControlHeight))
	}
}

var unreported = attachment.AvailableRoom(layout.Context{})

// A cap taken raw stops through the letters of a row, which reads as a
// drawing fault rather than as more rows below. A limit too small for one
// row keeps the limit, since the limit is the bound; a limit that leaves
// nothing still caps the plane to a sliver.
func wholeRows(heights []int, limit int) int {
	whole := 0
	for _, h := range heights {
		if whole+h > limit {
			break
		}
		whole += h
	}
	if whole > 0 {
		return whole
	}
	if limit < 1 {
		return 1
	}
	return limit
}

// The menu and its plane go through op.Defer, so the plane paints and
// hit-tests above every sibling laid out after the field's slot. The field
// draws the plane, and [Menu] does not: a pattern circles a Menu handed to
// it with its own surface, and two planes would give two corners and two
// shadows.
func floatMenu(gtx layout.Context, offsetY int, tok resolvedTokens, menu op.CallOp, menuDims layout.Dimensions) {
	floating := op.Record(gtx.Ops)
	menuOff := op.Offset(image.Pt(0, offsetY)).Push(gtx.Ops)
	planeShape(gtx, menuDims.Size, tok.platform, menu)
	menuOff.Pop()
	op.Defer(gtx.Ops, floating.Stop())
}

// NOT MEASURED: no stored capture holds an open menu. It is the corner of
// the one pill the reference measures, patterns/sidebar's selected row,
// and the capture that would settle a menu's own is on the reference's list.
// The rows' own pill takes the same corner, so the plane and what stands
// inside it are cut alike.
const planeRadius = unit.Dp(8)

// The rows fill the window background, so only the shadow tells the menu
// from the window behind it. The edge is drawn inside the reported box, so
// it costs the plane no height; without it, a menu on a pane of the same
// fill cannot be told from that pane. A stroke of twice the edge's width,
// centred on the outline and clipped to it, keeps every pixel inside the box
// and follows the corner, which four rectangles could not. The edge's
// geometry is patterns/popover's, because they are the same surface.
func planeShape(gtx layout.Context, size image.Point, p tokens.PlatformColors, rows op.CallOp) {
	if size.X <= 0 || size.Y <= 0 {
		return
	}
	r := gtx.Dp(planeRadius)
	if half := min(size.X, size.Y) / 2; r > half {
		r = half
	}
	plane := clip.RRect{Rect: image.Rectangle{Max: size}, NE: r, NW: r, SE: r, SW: r}

	control.DrawFloatingShadow(gtx, image.Rectangle{Max: size}, r, p)

	area := plane.Push(gtx.Ops)
	rows.Add(gtx.Ops)
	area.Pop()

	w := gtx.Dp(edgeDp)
	if w < 1 {
		w = 1
	}
	border := vgcolor.Flatten(p.Separator, p.WindowBackground)
	path := plane.Path(gtx.Ops)
	edgeArea := plane.Push(gtx.Ops)
	paint.FillShape(gtx.Ops, border, clip.Stroke{Path: path, Width: float32(2 * w)}.Op())
	edgeArea.Pop()
}

func drawField(gtx layout.Context, shaper *text.Shaper, tok resolvedTokens, s FieldState) layout.Dimensions {
	offsetY, capPx := fitMenu(gtx, shaper, tok, s)
	marked := s

	triggerMacro := op.Record(gtx.Ops)
	triggerDims := drawTrigger(gtx, shaper, tok, marked)
	triggerCall := triggerMacro.Stop()

	if !s.Open || len(s.Options) == 0 {
		triggerCall.Add(gtx.Ops)
		return triggerDims
	}

	menuMacro := op.Record(gtx.Ops)
	menuDims := drawMenu(gtx, shaper, tok, MenuState{
		Options:  s.Options,
		Selected: s.Selected,
	}, capPx)
	menuCall := menuMacro.Stop()

	triggerCall.Add(gtx.Ops)
	floatMenu(gtx, offsetY, tok, menuCall, menuDims)
	return triggerDims
}

// MEASURED, save-dialog-{light,dark}.png at 1x: the "File Format:" pop-up is
// 24 px tall, the control height and not the field's 28, and its fill runs
// x 264–451 with no edge column of any kind.
func drawTrigger(gtx layout.Context, shaper *text.Shaper, tok resolvedTokens, s FieldState) layout.Dimensions {
	// No edge column stands between the fill and the surface, so both insets
	// are spent from the fill's own edge, in every state.
	lead := gtx.Dp(control.PopupLeadDp)
	trail := gtx.Dp(control.PopupMarkTrailDp)
	rad := gtx.Dp(unit.Dp(tok.radius.Md))
	fieldW := gtx.Constraints.Max.X
	markW := gtx.Dp(control.MarkWDp)

	// An unanswered field drawn in the body foreground reads as answered, so a
	// prompt takes the prompt's foreground.
	title := ""
	prompt := true
	switch {
	case len(s.Options) == 0:
		title = s.NoOptions
	case s.Selected >= 0 && s.Selected < len(s.Options):
		title, prompt = s.Options[s.Selected], false
	default:
		title = s.Placeholder
	}

	// The trigger is the platform's ordinary button, so its fill is the push
	// button's own measured fill. A press wins over a hover: the two overlays
	// are one answer. MEASURED,
	// control-hover-{light,dark}.png: the Finder toolbar's view pop-up under
	// the pointer reads #f2f2f2 on the #ffffff band light and #384146 on the
	// #242d32 band dark. No capture holds a pressed pop-up, so the press is the
	// push button's, MEASURED off control-pressed-{light,dark}.png. No capture
	// holds a pop-up with its menu open either, so an open trigger takes the
	// one held state the reference measures; both captures are on the
	// reference's list.
	bg := tok.platform.PushButtonFill
	switch {
	case s.Disabled:
		bg = control.Faded(bg, surface.Or(s.Surface, tok.platform.WindowBackground))
	case s.Pressed, s.Open:
		bg = vgcolor.Flatten(tok.platform.PressOverlay, bg)
	case s.Hovered:
		bg = vgcolor.Flatten(tok.platform.HoverOverlay, bg)
	}

	textCol := vgcolor.Flatten(tok.platform.ControlText, bg)
	if prompt {
		textCol = control.Placeholder(tok.platform, bg)
	}
	if s.Disabled {
		textCol = vgcolor.Flatten(tok.platform.DisabledControlText, bg)
	}

	// The gap between the mark and the title stops a long title running into
	// the mark.
	gap := gtx.Dp(unit.Dp(tok.spacing.S3))
	innerW := fieldW - lead - gap - markW - trail
	if innerW < 1 {
		innerW = 1
	}
	// MEASURED, controls.md's small control rows give a Compact control 20 px.
	// A role whose line box is taller keeps its size and loses the leading
	// around its cap band, and the trigger clips to its own shape so a Compact
	// control cannot paint text outside itself.
	minH := gtx.Dp(unit.Dp(tok.density.ControlHeight))
	innerGtx := typeset.WithFill(gtx, bg)
	innerGtx.Constraints = layout.Constraints{
		Min: image.Pt(0, 0),
		Max: image.Pt(innerW, minH),
	}

	mTitle := op.Record(gtx.Ops)
	titleDims := typeset.Text(innerGtx, shaper, title, tok.body, textCol, 1)
	titleCall := mTitle.Stop()

	// MEASURED, 24 px in both appearances of the save panel, the push button's
	// number too. A pop-up is not sized by its line box: the text field above it
	// in that capture is, and it measures 27.
	triggerH := minH
	triggerSize := image.Pt(fieldW, triggerH)

	// MEASURED, the same capture: a run down x=350 through the pop-up gives the
	// fill's own #ececec light and #333a3f dark from the control's first row to
	// its last, with no darker column at either end.
	rrectOuter := clip.RRect{Rect: image.Rectangle{Max: triggerSize}, SE: rad, SW: rad, NE: rad, NW: rad}
	paint.FillShape(gtx.Ops, bg, rrectOuter.Op(gtx.Ops))
	if s.Focused {
		standsOn := surface.Or(s.Surface, tok.platform.WindowBackground)
		focus.Ring(gtx, image.Rectangle{Max: triggerSize}, rad,
			focus.RingColor(tok.platform, standsOn), focus.RingColor(tok.platform, bg))
	}

	// Clipped to the control's own shape, so a line box taller than the control
	// is cut by the control rather than drawn past it.
	offY := (triggerH - titleDims.Size.Y) / 2
	area := rrectOuter.Push(gtx.Ops)
	st := op.Offset(image.Pt(lead, offY)).Push(gtx.Ops)
	titleCall.Add(gtx.Ops)
	st.Pop()
	area.Pop()

	// MEASURED: the pair's fully covered pixels read 36 light and (224,225,226)
	// dark against fills of #ececec and #333a3f, which is ControlText flattened
	// onto each. The secondary label's coverage would land at 118 and 163.
	markCol := vgcolor.Flatten(tok.platform.ControlText, bg)
	if s.Disabled {
		markCol = vgcolor.Flatten(tok.platform.DisabledControlText, bg)
	}
	control.DrawMark(gtx, image.Rect(fieldW-trail-markW, 0, fieldW-trail, triggerH), markCol)

	return layout.Dimensions{Size: triggerSize}
}
