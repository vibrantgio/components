package paragraph

import (
	"image"
	"image/color"
	"unicode/utf8"

	"gioui.org/font"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"

	"github.com/vibrantgio/components/internal/focus"

	// gioui.org itself already requires fixed, so it introduces no new
	// third-party dependency.
	"golang.org/x/image/math/fixed"

	"github.com/vibrantgio/components/pointershape"
	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/typeset"
)

type resolvedSpan struct {
	// The position in the slice the caller laid out, kept so a fill can be
	// reported back against the span the caller wrote it on. Spans with no
	// content are dropped and the positions do not close up.
	index   int
	font    font.Font
	size    int // shaped px (gtx.Sp applied)
	color   color.NRGBA
	content string
	link    int // index in link order; -1 for non-link spans
	url     string
	strike  bool
	chip    resolvedChip
	fills   []spanFill
}

// Counted in runes because that is what the shaper reports per glyph, and
// measured from the start of what is left of the span, so a span split across
// lines carries its fills onto the next line by subtracting what the first
// line consumed.
type spanFill struct {
	// The fill's position in the span's own Fills.
	index int
	from  int // first rune covered
	to    int // one past the last rune covered
	color color.NRGBA
}

// The x run is measured from the fragment's first glyph.
type fillExtent struct {
	index int
	color color.NRGBA
	x0    int
	x1    int
}

// A zero-alpha colour draws none, and then there is no padding to reserve
// either. A zero-alpha border draws no hairline; the fill is drawn either way.
type resolvedChip struct {
	color  color.NRGBA
	border color.NRGBA
	pad    int
	radius int
}

// At most one line's worth of text, or, for a single word wider than the
// wrap width, one indivisible multi-line block.
type segment struct {
	span   int // the caller's span index
	fills  []fillExtent
	call   op.CallOp
	x      int // offset within the line
	width  int // the glyphs plus whatever chip padding the fragment spends
	height int
	ascent int
	color  color.NRGBA
	link   int
	strike bool
	chip   resolvedChip
	// The leading chip padding this fragment spends: the chip's padding, or
	// zero where the fragment holds that edge flush (see spendPadding) and zero
	// without a chip. The fill covers the whole width, so the glyphs begin at
	// padL; what the fragment spends on its right is already in width.
	padL int
}

// The hover treatment for the hovered link is baked into the resolved colour
// because glyph colour is recorded at shaping time.
func resolve(gtx layout.Context, style Style, spans []SpanStyle, rs RenderState) ([]resolvedSpan, int) {
	out := make([]resolvedSpan, 0, len(spans))
	nLinks := 0
	prevURL := ""
	current := -1
	for i, s := range spans {
		if s.Content == "" {
			continue
		}
		link := -1
		if s.URL != "" {
			if s.URL == prevURL && current >= 0 {
				link = current
			} else {
				link = nLinks
				nLinks++
			}
		}
		current = link
		prevURL = s.URL

		col := s.Color
		if col == (color.NRGBA{}) {
			if link >= 0 {
				col = style.LinkColor
			} else {
				col = style.Color
			}
		}
		if link >= 0 && link == rs.HoveredLink {
			col = hoverBlend(col, style.HoverColor)
		}
		size := s.Size
		if size == 0 {
			size = style.Size
		}
		textGtx := gtx
		chip := resolvedChip{}
		if s.Chip.Color.A > 0 {
			textGtx = typeset.WithFill(gtx, s.Chip.Color)
			chip = resolvedChip{
				color:  s.Chip.Color,
				border: s.Chip.Border,
				pad:    gtx.Dp(s.Chip.Padding),
				radius: gtx.Dp(s.Chip.Radius),
			}
		}
		out = append(out, resolvedSpan{
			index:   i,
			fills:   resolveFills(s),
			font:    typeset.StemFontOn(textGtx, s.Font(), float32(size), col),
			size:    gtx.Sp(size),
			color:   col,
			content: s.Content,
			link:    link,
			url:     s.URL,
			strike:  s.Strikethrough,
			chip:    chip,
		})
	}
	return out, nLinks
}

func resolveFills(s SpanStyle) []spanFill {
	var out []spanFill
	for i, f := range s.Fills {
		start := max(f.Start, 0)
		end := min(f.End, len(s.Content))
		if start >= end {
			continue
		}
		out = append(out, spanFill{
			index: i,
			from:  utf8.RuneCountInString(s.Content[:start]),
			to:    utf8.RuneCountInString(s.Content[:end]),
			color: f.Color,
		})
	}
	return out
}

func shiftFills(fills []spanFill, n int) []spanFill {
	var out []spanFill
	for _, f := range fills {
		if f.to <= n {
			continue
		}
		f.from = max(f.from-n, 0)
		f.to -= n
		out = append(out, f)
	}
	return out
}

// An overlay of alpha zero leaves the link where it was. The composite is
// taken here rather than painted as a second pass because what moves is the
// colour of a run of glyphs: two paints of the same glyphs would double their
// antialiased edges.
func hoverBlend(base, overlay color.NRGBA) color.NRGBA {
	if overlay.A == 0 {
		return base
	}
	out := vgcolor.Flatten(overlay, base)
	out.A = base.A
	return out
}

// When state is non-nil, the live path, each link segment also registers its
// pointer and click area, the pointer cursor, its focus tag, and link
// semantics.
func draw(gtx layout.Context, shaper *text.Shaper, style Style, spans []SpanStyle, rs RenderState, state *State) layout.Dimensions {
	resolved, nLinks := resolve(gtx, style, spans, rs)
	if state != nil {
		state.sync(resolved, nLinks)
	}
	if len(resolved) == 0 {
		return layout.Dimensions{}
	}

	maxWidth := gtx.Constraints.Max.X
	lineBox := 0
	if style.LineHeight > 0 {
		lineBox = gtx.Sp(style.LineHeight)
	}

	var (
		segs      []segment
		lineWidth int
		overall   image.Point
		baseline  int // document y of the last committed line's baseline
	)

	commitLine := func() {
		if len(segs) == 0 {
			return
		}
		maxAscent, maxDescent := 0, 0
		for _, s := range segs {
			if s.ascent > maxAscent {
				maxAscent = s.ascent
			}
			if d := s.height - s.ascent; d > maxDescent {
				maxDescent = d
			}
		}
		above, below := 0, 0
		if lead := lineBox - (maxAscent + maxDescent); lead > 0 {
			above = lead / 2
			below = lead - above
		}
		lineTop := overall.Y + above
		lineBox := image.Rect(0, overall.Y, 0, lineTop+maxAscent+maxDescent+below)
		// The fills go down first, across the whole line box and under
		// everything the line draws, so a run marked inside a chipped span
		// keeps the chip and the glyphs stay on top of both.
		for _, s := range segs {
			for _, f := range s.fills {
				r := lineBox
				r.Min.X, r.Max.X = s.x+s.padL+f.x0, s.x+s.padL+f.x1
				if f.color.A > 0 {
					paint.FillShape(gtx.Ops, f.color, clip.Rect(r).Op())
				}
				if style.OnFill != nil {
					style.OnFill(s.span, f.index, r)
				}
			}
		}
		for _, s := range segs {
			// Every segment on a line shares one baseline, so mixed-size spans read as
			// one line of text.
			off := image.Pt(s.x, lineTop+maxAscent-s.ascent)

			st := op.Offset(off).Push(gtx.Ops)
			if s.chip.color.A > 0 {
				drawChip(gtx, s)
			}
			gt := op.Offset(image.Pt(s.padL, 0)).Push(gtx.Ops)
			s.call.Add(gtx.Ops)
			gt.Pop()
			if s.link >= 0 {
				drawUnderline(gtx, s)
			}
			if s.strike {
				drawStrikethrough(gtx, s)
			}
			st.Pop()

			if s.link >= 0 && s.link == rs.FocusedLink {
				drawFocusRing(gtx, style, off, s)
			}
			if state != nil && s.link >= 0 && s.link < len(state.links) {
				registerLinkArea(gtx, state.links[s.link], off, s)
			}
		}
		if lineWidth > overall.X {
			overall.X = lineWidth
		}
		baseline = lineTop + maxAscent
		overall.Y = lineTop + maxAscent + maxDescent + below
		segs = segs[:0]
		lineWidth = 0
	}

	work := make([]resolvedSpan, len(resolved))
	copy(work, resolved)

	for i := 0; i < len(work); {
		span := work[i]
		remaining := maxWidth - lineWidth
		padL, padR := spendPadding(work, i, lineWidth == 0)
		res := layoutSpan(gtx, shaper, max(remaining-padL-padR, 0), span)
		width := res.width + padL + padR

		// On an empty line the over-wide content is kept anyway: it will not fit
		// on the next line either.
		if lineWidth > 0 && width > remaining {
			commitLine()
			continue
		}

		segs = append(segs, segment{
			span:   span.index,
			fills:  res.fills,
			call:   res.call,
			x:      lineWidth,
			width:  width,
			height: res.height,
			ascent: res.ascent,
			color:  span.color,
			link:   span.link,
			strike: span.strike,
			chip:   span.chip,
			padL:   padL,
		})
		lineWidth += width

		if res.multiLine {
			work[i].content = span.content[byteLen(span.content, res.runes):]
			work[i].fills = shiftFills(span.fills, res.runes)
			commitLine()
			continue
		}
		if res.endedWithNewline {
			commitLine()
		}
		i++
	}
	commitLine()

	overall = gtx.Constraints.Constrain(overall)
	return layout.Dimensions{Size: overall, Baseline: overall.Y - baseline}
}

// lineStart reports that the fragment begins a line. The padding is reserved
// space, and at two edges that reservation is itself the defect. At a line
// start there is no word to clear, and the padding would stair-step a list
// whose items open with a chip. Before closing punctuation the padding reads
// as a space nobody typed. Both are decided at wrap time because the
// reservation and the paint must stay the same number: what a fragment does
// not spend, the line does not count.
func spendPadding(work []resolvedSpan, i int, lineStart bool) (padL, padR int) {
	pad := work[i].chip.pad
	padL, padR = pad, pad
	if lineStart {
		padL = 0
	}
	if pad > 0 && i+1 < len(work) {
		next := work[i+1]
		// A following span on a chip of its own is left alone: two fills set
		// flush against each other read as one long chip, which is a worse
		// defect than the one being fixed here.
		if next.chip.color.A == 0 {
			if r, _ := utf8.DecodeRuneInString(next.content); closesTight(r) {
				padR = 0
			}
		}
	}
	return padL, padR
}

// The set is deliberately small. Openers are absent by design: '(' before a
// chip belongs to the chip's word, and the chip's leading padding is what
// keeps it off the fill. The dash is absent too: it reads as a separator
// between words and wants the space.
func closesTight(r rune) bool {
	switch r {
	case '.', ',', ';', ':', '!', '?', ')', ']', '}', '\'', '"',
		'’', '”', '»', '›', '…':
		return true
	}
	return false
}

// One dp, the width every other line in this library is drawn at.
const chipEdge = unit.Dp(1)

// Called with the segment's origin as the current transform, before the
// glyphs. The rim is two concentric fills rather than a stroke: a stroke is
// centred on the path and would spill half its width outside the box the
// line's wrapping reserved, which is a pixel of rim under the word beside it.
func drawChip(gtx layout.Context, s segment) {
	box := image.Rectangle{Max: image.Pt(s.width, s.height)}
	chip := clip.UniformRRect(box, s.chip.radius)
	if s.chip.border.A > 0 {
		edge := max(gtx.Dp(chipEdge), 1)
		paint.FillShape(gtx.Ops, s.chip.border, chip.Op(gtx.Ops))
		chip = clip.UniformRRect(box.Inset(edge), max(s.chip.radius-edge, 0))
	}
	paint.FillShape(gtx.Ops, s.chip.color, chip.Op(gtx.Ops))
}

// Called with the segment's origin as the current transform.
func drawUnderline(gtx layout.Context, s segment) {
	th := max(gtx.Dp(1), 1)
	y := s.ascent + max(gtx.Dp(1), 1)
	paint.FillShape(gtx.Ops, s.color, clip.Rect{
		Min: image.Pt(0, y),
		Max: image.Pt(s.width, y+th),
	}.Op())
}

// A quarter of the ascent above the baseline is about the middle of the
// x-height. Called with the segment's origin as the current transform.
func drawStrikethrough(gtx layout.Context, s segment) {
	th := max(gtx.Dp(1), 1)
	y := s.ascent * 3 / 4
	paint.FillShape(gtx.Ops, s.color, clip.Rect{
		Min: image.Pt(0, y),
		Max: image.Pt(s.width, y+th),
	}.Op())
}

// The ring and the link are both the platform's blue, so a band laid
// straight onto the glyphs would read as a box around a word in one colour.
// The box is padded clear of the glyphs: the clear page between them is what
// separates the ring from the thing it circles.
func drawFocusRing(gtx layout.Context, style Style, off image.Point, s segment) {
	pad := gtx.Dp(focus.Outside)
	r := image.Rectangle{
		Min: off.Sub(image.Pt(pad, pad)),
		Max: off.Add(image.Pt(s.width+pad, s.height+pad)),
	}
	// A paragraph has no control corner for the ring to take, and a
	// square-cornered box around a word reads as a selection or a debug outline.
	// Rounding by the band's width is the one radius the ring can name out of
	// itself.
	focus.Ring(gtx, r, gtx.Dp(focus.Width), style.FocusColor, style.FocusColor)
}

// An inline link is text-sized: its pointer target is the run of text it
// marks, which is what the platform gives a link in prose. A link wrapped
// across lines registers one area per segment, all sharing the same tag. The
// area and the link's box are the same rectangle: what the pointer is tested
// against is what a caller is told the link stands at.
func registerLinkArea(gtx layout.Context, l *linkState, off image.Point, s segment) {
	area := image.Rectangle{Min: off, Max: off.Add(image.Pt(s.width, s.height))}
	l.box = l.box.Union(area)
	run := l.run(l.nruns)
	run.box = area
	l.nruns++
	st := op.Offset(off).Push(gtx.Ops)
	cl := clip.Rect{Max: image.Pt(s.width, s.height)}.Push(gtx.Ops)
	semantic.Button.Add(gtx.Ops)
	semantic.DescriptionOp(l.url).Add(gtx.Ops)
	l.click.Add(gtx.Ops)
	run.hov.Add(gtx.Ops)
	event.Op(gtx.Ops, l)
	pointershape.OverSize(gtx.Ops, image.Pt(s.width, s.height), pointer.CursorPointer)
	cl.Pop()
	st.Pop()
}

type spanResult struct {
	fills  []fillExtent
	call   op.CallOp
	width  int
	height int
	ascent int
	// The count of the span's leading runes consumed by this segment.
	runes int
	// The span did not fit and continues after runes.
	multiLine        bool
	endedWithNewline bool
}

// A word wider than the line is reshaped without the single-line limit, so
// it wraps mid-word into one indivisible multi-line segment.
func layoutSpan(gtx layout.Context, shaper *text.Shaper, maxWidth int, span resolvedSpan) spanResult {
	call, it := shapeSpan(gtx, shaper, maxWidth, span, true)
	runes := it.runes
	total := utf8.RuneCountInString(span.content)
	multiLine := runes < total
	endedWithNewline := it.hasNewline
	if multiLine {
		next, _ := utf8.DecodeRuneInString(span.content[byteLen(span.content, runes):])
		if next == '\n' {
			// The break was a hard newline: swallow it into this segment so
			// the remainder starts after it.
			endedWithNewline = true
			runes++
			multiLine = runes < total
		} else if runes == 0 {
			call, it = shapeSpan(gtx, shaper, maxWidth, span, false)
			runes = it.runes
			multiLine = runes < total
			endedWithNewline = it.hasNewline
		}
	}
	return spanResult{
		fills:            it.extents(),
		call:             call,
		width:            it.bounds.Dx(),
		height:           it.bounds.Dy(),
		ascent:           it.baseline,
		runes:            runes,
		multiLine:        multiLine,
		endedWithNewline: endedWithNewline,
	}
}

// The macro's origin is the segment's top-left. With truncate set the shaper
// is limited to a single line ended by a zero-width-space truncator, so the
// iterator's rune count reveals the line break position.
func shapeSpan(gtx layout.Context, shaper *text.Shaper, maxWidth int, span resolvedSpan, truncate bool) (op.CallOp, glyphIter) {
	maxLines := 0
	if truncate {
		maxLines = 1
	}
	macro := op.Record(gtx.Ops)
	paint.ColorOp{Color: span.color}.Add(gtx.Ops)
	shaper.LayoutString(text.Parameters{
		Font:       span.font,
		PxPerEm:    fixed.I(span.size),
		MaxLines:   maxLines,
		MaxWidth:   maxWidth,
		Truncator:  "\u200b", // zero-width space: an invisible truncator
		Locale:     gtx.Locale,
		WrapPolicy: text.WrapWords,
	}, span.content)
	it := glyphIter{maxLines: 1, fills: span.fills}
	var buf [32]text.Glyph
	line := buf[:0]
	for g, ok := shaper.NextGlyph(); ok; g, ok = shaper.NextGlyph() {
		var cont bool
		line, cont = it.paint(gtx, shaper, g, line)
		if !cont {
			break
		}
	}
	return macro.Stop(), it
}

func byteLen(s string, n int) int {
	i := 0
	for r := 0; r < n && i < len(s); r++ {
		_, sz := utf8.DecodeRuneInString(s[i:])
		i += sz
	}
	return i
}

// With the shaper limited to one line, the runes counted are exactly those
// that fit.
type glyphIter struct {
	// maxLines is always 1 here; linesSeen counts glyphs flagged FlagLineBreak.
	maxLines  int
	linesSeen int
	// Truncator glyphs are not counted.
	runes int
	// In runes; ext collects where each fill landed, in the order they were
	// first reached.
	fills      []spanFill
	ext        []fillExtent
	hasNewline bool
	// baseline is the first line's baseline, equal to the ascent, because
	// shaping starts at y = ascent.
	bounds   image.Rectangle
	baseline int
	// firstX is subtracted from glyph x so the macro starts at 0.
	started bool
	painted bool
	firstX  fixed.Int26_6
	lineOff image.Point
}

// It returns false at the truncator run, or once the line limit is reached
// at a paragraph break, to stop the iteration.
func (it *glyphIter) process(g text.Glyph) bool {
	lb := image.Rectangle{
		Min: image.Pt(g.X.Floor(), int(g.Y)-g.Ascent.Ceil()),
		Max: image.Pt((g.X + g.Advance).Ceil(), int(g.Y)+g.Descent.Ceil()),
	}
	if g.Flags&text.FlagTruncator != 0 {
		// A leading truncator means nothing fit on the line at all.
		if it.runes == 0 {
			it.hasNewline = true
		}
		// Keep the vertical extent so a truncator-only line still has
		// height.
		it.bounds.Min.Y = min(it.bounds.Min.Y, lb.Min.Y)
		it.bounds.Max.Y = max(it.bounds.Max.Y, lb.Max.Y)
		return false
	}
	it.runes += int(g.Runes)
	if g.Flags&text.FlagLineBreak != 0 && g.Flags&text.FlagParagraphBreak != 0 {
		it.hasNewline = true
	}
	if it.maxLines > 0 {
		if g.Flags&text.FlagLineBreak != 0 {
			it.linesSeen++
		}
		if it.linesSeen == it.maxLines && g.Flags&text.FlagParagraphBreak != 0 {
			return false
		}
	}
	if !it.started {
		it.started = true
		it.baseline = int(g.Y)
		it.bounds = lb
	} else {
		it.bounds = it.bounds.Union(lb)
	}
	return true
}

// The glyph covers runes [from, to). The x range is measured from the
// fragment's first glyph, which is where the fragment's own box begins.
func (it *glyphIter) extend(from, to int, g text.Glyph) {
	x0 := (g.X - it.firstX).Floor()
	x1 := (g.X + g.Advance - it.firstX).Ceil()
	for _, f := range it.fills {
		if to <= f.from || from >= f.to {
			continue
		}
		found := false
		for i := range it.ext {
			if it.ext[i].index != f.index {
				continue
			}
			it.ext[i].x0 = min(it.ext[i].x0, x0)
			it.ext[i].x1 = max(it.ext[i].x1, x1)
			found = true
			break
		}
		if !found {
			it.ext = append(it.ext, fillExtent{index: f.index, color: f.color, x0: x0, x1: x1})
		}
	}
}

func (it *glyphIter) extents() []fillExtent {
	var out []fillExtent
	for _, e := range it.ext {
		if e.x1 > e.x0 {
			out = append(out, e)
		}
	}
	return out
}

// Bitmap glyphs (CBDT/PNG color emoji) are painted after the outline fill,
// the way widget.Label does, so the PNG is not clipped to an empty path or
// tinted by the span colour. The line slice's backing array is reused across
// calls to keep glyph buffering off the heap.
func (it *glyphIter) paint(gtx layout.Context, shaper *text.Shaper, g text.Glyph, line []text.Glyph) ([]text.Glyph, bool) {
	before := it.runes
	keep := it.process(g)
	if keep {
		if !it.painted {
			it.painted = true
			it.firstX = g.X
		}
		if len(it.fills) > 0 {
			it.extend(before, it.runes, g)
		}
		if len(line) == 0 {
			it.lineOff = image.Pt((g.X - it.firstX).Floor(), int(g.Y))
		}
		line = append(line, g)
	}
	if g.Flags&text.FlagLineBreak != 0 || cap(line)-len(line) == 0 || !keep {
		if len(line) > 0 {
			t := op.Offset(it.lineOff).Push(gtx.Ops)
			outline := clip.Outline{Path: shaper.Shape(line)}.Op().Push(gtx.Ops)
			paint.PaintOp{}.Add(gtx.Ops)
			outline.Pop()
			if call := shaper.Bitmaps(line); call != (op.CallOp{}) {
				call.Add(gtx.Ops)
			}
			t.Pop()
			line = line[:0]
		}
	}
	return line, keep
}
