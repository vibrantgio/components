package dragdrop

import (
	"image"
	"image/color"
	"io"
	"strings"
	"time"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/io/transfer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"

	"github.com/vibrantgio/theme/tokens"
)

// Gio gives no way to read the transform of a frame back, and the items of a
// window are in different scrolled and clipped frames. So each item
// registers its places in its own frame, and Gio's hit test finds the place
// under the pointer: the drag area is the source of a Gio transfer, and each
// place is a target of it, so each place gets the pointer's Enter and Leave
// while the button is down. No data moves through the transfer: the drag
// area offers an empty body, because the application keeps the item.
const mime = "application/x-vibrantgio-dragdrop"

// The distance the pointer moves from the press before a drag starts; a
// shorter press stays a click. DERIVED: the 3 dp slop that Gio's gesture
// package waits for before its own drag starts. The stored reference holds no
// platform drag threshold.
const Threshold = unit.Dp(3)

// The thickness of the line that marks the place. DERIVED until a capture of
// a platform drag is stored.
const LineWidth = unit.Dp(2)

// The opacity of the image that follows the pointer. DERIVED: the platform
// draws the dragged image translucent, and the stored reference does not
// measure its opacity.
const Opacity = 0.75

// The depth of the band along each edge of a scroll area where the pointer
// scrolls it. DERIVED: the regular control height.
const EdgeDp = unit.Dp(24)

// The distance a scroll area scrolls each second while the pointer is in one
// of its edge bands. DERIVED until a platform drag is measured.
const ScrollSpeed = unit.Dp(480)

// For an item, Index is the item's index in its sequence. For a place where
// an item lands, Index is the gap before the item at that index: 0 is before
// the first item, and the length of the sequence is after the last item.
type Place struct {
	Sequence int
	Index    int
}

// To is the gap the item lands in, counted in the destination sequence
// before the item leaves From.
type Move struct {
	From, To Place
}

// The application removes the item at From and inserts it at this index.
func (m Move) Index() int {
	if m.From.Sequence == m.To.Sequence && m.To.Index > m.From.Index {
		return m.To.Index - 1
	}
	return m.To.Index
}

type Style struct {
	// The colour of the line that marks the place.
	Line color.NRGBA
}

// The line is in the accent fill, the fill of a checked checkbox. DERIVED
// until a capture of a platform drag is stored.
func FromTokens(p tokens.PlatformColors) Style {
	return Style{Line: p.AccentFill}
}

// The context's constraints are the item's size at the press. Event handlers
// that it registers do not block the places under the pointer.
type Image func(gtx layout.Context, from Place) layout.Dimensions

// The application holds one per drag area and uses it only on the frame
// goroutine. The application keeps its own sequences, lays out each item
// through [State.Item] and the space after the last item of a sequence
// through [State.End], and applies each [Move] that [State.Update] returns.
type State struct {
	// area is non-zero-size so that its address is a unique event tag.
	area struct{ _ byte }

	items map[Place]*itemTags
	edges map[int]*edgeTags
	sides map[int]*edgeTags

	pressed bool
	// grab is the press in the item's frame.
	from        Place
	grab        f32.Point
	size        image.Point
	pressedItem bool

	start, at f32.Point // the press and the pointer, in the drag area's frame
	pid       pointer.ID
	dragging  bool
	cancelled bool

	// target and place follow the pointer's Enter and Leave also when no drag is
	// in progress, so a drag that starts inside a place knows it.
	target event.Tag
	place  Place

	style Style

	// vert and side are apart because a corner of a sequence can be in a band of
	// each.
	vert, side band

	moves []Move
}

type tag struct{ _ byte }

type itemTags struct {
	press         tag
	before, after tag
	size          image.Point
}

type edgeTags struct {
	start, end tag
}

// key is the application's number for the scroll area. dir is -1 for the
// band at its start, +1 for the band at its end, and 0 for none.
type band struct {
	tag  event.Tag
	key  int
	dir  int
	last time.Time
}

func (s *State) Dragging() bool { return s.dragging && !s.cancelled }

// It is valid while [State.Dragging] is true.
func (s *State) From() Place { return s.from }

// The result is false when the pointer is over no place.
func (s *State) Target() (Place, bool) {
	if !s.Dragging() || s.target == nil {
		return Place{}, false
	}
	return s.place, true
}

func (s *State) Update() []Move {
	m := s.moves
	s.moves = nil
	return m
}

func (s *State) itemTags(at Place) *itemTags {
	if s.items == nil {
		s.items = make(map[Place]*itemTags)
	}
	t := s.items[at]
	if t == nil {
		t = new(itemTags)
		s.items[at] = t
	}
	return t
}

// The content lays out the items through Item and End. The drag area takes
// the context's maximum constraints; a press outside it starts no drag.
func (s *State) Layout(gtx layout.Context, st Style, img Image, content layout.Widget) layout.Dimensions {
	s.style = st
	// Pass mode covers only the drag area's own event handler: a handler
	// that the content registers keeps blocking the handlers under it.
	pass := pointer.PassOp{}.Push(gtx.Ops)
	cl := clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops)
	event.Op(gtx.Ops, &s.area)
	pass.Pop()
	dims := content(gtx)
	cl.Pop()

	s.update(gtx)

	if s.Dragging() && img != nil {
		s.drawImage(gtx, img)
	}
	return dims
}

// It runs after the content, so the item press and the place changes of this
// frame are known before the drag area's press and release of the same frame.
func (s *State) update(gtx layout.Context) {
	for {
		e, ok := gtx.Event(
			pointer.Filter{Target: &s.area, Kinds: pointer.Press | pointer.Drag | pointer.Release | pointer.Cancel},
			transfer.SourceFilter{Target: &s.area, Type: mime},
		)
		if !ok {
			break
		}
		switch e := e.(type) {
		case pointer.Event:
			s.pointer(gtx, e)
		case transfer.RequestEvent:
			gtx.Execute(transfer.OfferCmd{Tag: &s.area, Type: e.Type, Data: io.NopCloser(strings.NewReader(""))})
		}
	}
	if s.dragging {
		for {
			e, ok := gtx.Event(key.Filter{Name: key.NameEscape})
			if !ok {
				break
			}
			if e, ok := e.(key.Event); ok && e.State == key.Press {
				s.cancelled = true
			}
		}
	}
	s.pressedItem = false
}

func (s *State) pointer(gtx layout.Context, e pointer.Event) {
	switch e.Kind {
	case pointer.Press:
		s.reset()
		if !s.pressedItem || e.Buttons != pointer.ButtonPrimary {
			return
		}
		s.pressed = true
		s.start, s.at, s.pid = e.Position, e.Position, e.PointerID
	case pointer.Drag:
		if !s.pressed || e.PointerID != s.pid {
			return
		}
		s.at = e.Position
		if !s.dragging {
			d := s.at.Sub(s.start)
			slop := float32(gtx.Dp(Threshold))
			if d.X*d.X+d.Y*d.Y <= slop*slop {
				return
			}
			s.dragging = true
			// The grab cancels the press for the item's own controls,
			// so a drag that ends over the item is no click.
			gtx.Execute(pointer.GrabCmd{Tag: &s.area, ID: e.PointerID})
		}
		gtx.Execute(op.InvalidateCmd{})
	case pointer.Release:
		if s.Dragging() && s.target != nil && e.PointerID == s.pid {
			m := Move{From: s.from, To: s.place}
			if !noop(m) {
				s.moves = append(s.moves, m)
			}
		}
		s.reset()
	case pointer.Cancel:
		s.reset()
	}
}

func noop(m Move) bool {
	return m.From.Sequence == m.To.Sequence &&
		(m.To.Index == m.From.Index || m.To.Index == m.From.Index+1)
}

func (s *State) reset() {
	s.pressed, s.dragging, s.cancelled = false, false, false
}

func (s *State) drawImage(gtx layout.Context, img Image) {
	m := op.Record(gtx.Ops)
	off := s.at.Sub(s.grab)
	op.Offset(image.Pt(int(off.X+0.5), int(off.Y+0.5))).Add(gtx.Ops)
	pass := pointer.PassOp{}.Push(gtx.Ops)
	o := paint.PushOpacity(gtx.Ops, Opacity)
	g := gtx
	g.Constraints = layout.Exact(s.size)
	img(g, s.from)
	o.Pop()
	pass.Pop()
	op.Defer(gtx.Ops, m.Stop())
}

// The item has two places: the gap before the item over its leading half
// and the gap after it over its trailing half. The sequence is vertical. gap
// is the space in pixels the application leaves between items: each place
// reaches half of it beyond the item, and the line is drawn in its middle.
// The item's own controls still get the press, and a press that does not
// move is their click.
func (s *State) Item(gtx layout.Context, at Place, gap int, w layout.Widget) layout.Dimensions {
	t := s.itemTags(at)
	for {
		e, ok := gtx.Event(pointer.Filter{Target: &t.press, Kinds: pointer.Press})
		if !ok {
			break
		}
		if e, ok := e.(pointer.Event); ok && e.Kind == pointer.Press && e.Buttons == pointer.ButtonPrimary {
			s.pressedItem = true
			s.from, s.grab, s.size = at, e.Position, t.size
		}
	}
	s.readPlace(gtx, &t.before, Place{at.Sequence, at.Index})
	s.readPlace(gtx, &t.after, Place{at.Sequence, at.Index + 1})

	dims := w(gtx)
	t.size = dims.Size
	if s.pressedItem && s.from == at {
		s.size = dims.Size
	}

	half := dims.Size.Y / 2
	reach := gap / 2
	pass := pointer.PassOp{}.Push(gtx.Ops)
	a := clip.Rect{Max: dims.Size}.Push(gtx.Ops)
	event.Op(gtx.Ops, &t.press)
	a.Pop()
	s.addHandler(gtx, &t.before, image.Rect(0, -reach, dims.Size.X, half))
	s.addHandler(gtx, &t.after, image.Rect(0, half, dims.Size.X, dims.Size.Y+gap-reach))
	pass.Pop()

	if s.target == &t.before {
		s.drawLine(gtx, -reach, dims.Size.X)
	} else if s.target == &t.after {
		s.drawLine(gtx, dims.Size.Y+gap-reach, dims.Size.X)
	}
	return dims
}

// n is the number of items in seq. The application lays End out after the
// last item, or over the whole of an empty sequence. gap is the gap Item
// takes: the line is drawn half of it below the top, where the last item's
// line is.
func (s *State) End(gtx layout.Context, seq, n, gap int) layout.Dimensions {
	t := s.itemTags(Place{seq, -1})
	at := Place{seq, n}
	s.readPlace(gtx, &t.after, at)
	size := gtx.Constraints.Max
	pass := pointer.PassOp{}.Push(gtx.Ops)
	s.addHandler(gtx, &t.after, image.Rectangle{Max: size})
	pass.Pop()
	if s.target == &t.after {
		s.drawLine(gtx, gap-gap/2, size.X)
	}
	return layout.Dimensions{Size: size}
}

func (s *State) readPlace(gtx layout.Context, tg event.Tag, at Place) {
	for {
		e, ok := gtx.Event(
			pointer.Filter{Target: tg, Kinds: pointer.Enter | pointer.Leave},
			transfer.TargetFilter{Target: tg, Type: mime},
		)
		if !ok {
			break
		}
		switch e := e.(type) {
		case pointer.Event:
			switch e.Kind {
			case pointer.Enter:
				s.target, s.place = tg, at
			case pointer.Leave:
				if s.target == tg {
					s.target = nil
				}
			}
		case transfer.DataEvent:
			e.Open().Close()
		}
	}
	if s.target == tg {
		// A place can change its gap between frames when the application moves
		// items; the place that holds the pointer keeps its tag's gap.
		s.place = at
	}
}

func (s *State) addHandler(gtx layout.Context, tg event.Tag, r image.Rectangle) {
	a := clip.Rect(r).Push(gtx.Ops)
	event.Op(gtx.Ops, tg)
	a.Pop()
}

// The line is deferred so that it is drawn over the items after it.
func (s *State) drawLine(gtx layout.Context, y, width int) {
	if !s.Dragging() {
		return
	}
	lw := max(gtx.Dp(LineWidth), 1)
	m := op.Record(gtx.Ops)
	top := y - lw/2
	paint.FillShape(gtx.Ops, s.style.Line, clip.Rect{Min: image.Pt(0, top), Max: image.Pt(width, top+lw)}.Op())
	op.Defer(gtx.Ops, m.Stop())
}

// size and the bands are in the viewport's frame. The application lays it
// out after the sequence's items, so that the bands are over them.
func (s *State) Edges(gtx layout.Context, seq int, size image.Point) {
	t := edgeTagsFor(&s.edges, seq)
	s.edgeEvents(gtx, &s.vert, &t.start, seq, -1)
	s.edgeEvents(gtx, &s.vert, &t.end, seq, 1)
	d := min(gtx.Dp(EdgeDp), size.Y/2)
	pass := pointer.PassOp{}.Push(gtx.Ops)
	s.addHandler(gtx, &t.start, image.Rect(0, 0, size.X, d))
	s.addHandler(gtx, &t.end, image.Rect(0, size.Y-d, size.X, size.Y))
	pass.Pop()
}

// size and the bands are in the viewport's frame. area is the application's
// number for the scroll area, apart from the numbers of the sequences. The
// application lays it out after the area's content, so that the bands are
// over it. The places in the area stay vertical sequences.
func (s *State) SideEdges(gtx layout.Context, area int, size image.Point) {
	t := edgeTagsFor(&s.sides, area)
	s.edgeEvents(gtx, &s.side, &t.start, area, -1)
	s.edgeEvents(gtx, &s.side, &t.end, area, 1)
	d := min(gtx.Dp(EdgeDp), size.X/2)
	pass := pointer.PassOp{}.Push(gtx.Ops)
	s.addHandler(gtx, &t.start, image.Rect(0, 0, d, size.Y))
	s.addHandler(gtx, &t.end, image.Rect(size.X-d, 0, size.X, size.Y))
	pass.Pop()
}

func edgeTagsFor(m *map[int]*edgeTags, key int) *edgeTags {
	if *m == nil {
		*m = make(map[int]*edgeTags)
	}
	t := (*m)[key]
	if t == nil {
		t = new(edgeTags)
		(*m)[key] = t
	}
	return t
}

func (s *State) edgeEvents(gtx layout.Context, b *band, tg event.Tag, key, dir int) {
	for {
		e, ok := gtx.Event(
			pointer.Filter{Target: tg, Kinds: pointer.Enter | pointer.Leave},
			transfer.TargetFilter{Target: tg, Type: mime},
		)
		if !ok {
			break
		}
		switch e := e.(type) {
		case pointer.Event:
			switch e.Kind {
			case pointer.Enter:
				b.tag, b.key, b.dir = tg, key, dir
			case pointer.Leave:
				if b.tag == tg {
					b.tag, b.dir = nil, 0
				}
			}
		case transfer.DataEvent:
			e.Open().Close()
		}
	}
}

// The result is in pixels, for this frame: negative towards the top,
// positive towards the bottom, and 0 while the pointer is in neither edge
// band. The application adds it to the sequence's scroll position before it
// lays the sequence out.
func (s *State) Scroll(gtx layout.Context, seq int) int {
	return s.scroll(gtx, &s.vert, seq)
}

// The result is in pixels, for this frame: negative towards the leading
// edge, positive towards the trailing edge, and 0 while the pointer is in
// neither edge band. area is the number that [State.SideEdges] takes. The
// application adds the result to the area's scroll offset before it lays the
// area out.
func (s *State) SideScroll(gtx layout.Context, area int) int {
	return s.scroll(gtx, &s.side, area)
}

func (s *State) scroll(gtx layout.Context, b *band, key int) int {
	if !s.Dragging() || b.dir == 0 {
		b.last = time.Time{}
		return 0
	}
	if b.key != key {
		return 0
	}
	dt := time.Second / 60
	if !b.last.IsZero() && gtx.Now.After(b.last) {
		dt = min(gtx.Now.Sub(b.last), time.Second/10)
	}
	b.last = gtx.Now
	gtx.Execute(op.InvalidateCmd{})
	px := int(float32(gtx.Dp(ScrollSpeed))*float32(dt)/float32(time.Second) + 0.5)
	return b.dir * max(px, 1)
}
