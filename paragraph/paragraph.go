package paragraph

import (
	"image"
	"image/color"

	"gioui.org/font"
	"gioui.org/gesture"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/text"
	"gioui.org/unit"

	"github.com/vibrantgio/components/internal/focus"
	"github.com/vibrantgio/components/internal/surface"
	"github.com/vibrantgio/theme/tokens"
)

type SpanStyle struct {
	// Empty uses the shaper's default face.
	Typeface font.Typeface
	// The zero value is font.Normal.
	Weight font.Weight
	// The zero value is font.Regular.
	Style font.Style
	// Zero falls back to the paragraph default ([Style].Size, Body when derived
	// via FromTokens).
	Size unit.Sp
	// The zero value falls back to the paragraph default: [Style].Color, or
	// [Style].LinkColor when URL is set.
	Color   color.NRGBA
	Content string
	// A non-empty URL marks the span as a hyperlink. Consecutive spans with the
	// same URL are grouped into a single link for interaction.
	URL string
	// The line is drawn in the span's text colour.
	Strikethrough bool
	// The zero value draws none.
	Chip Chip
	// Fills are byte ranges into Content, which is what keeps them off the
	// shaping: the span is shaped whole whether it carries fills or not, so
	// filling part of it moves no glyph and rewraps no line.
	Fills []Fill
}

// The field takes the run's own width and the height of its line box. It is
// drawn before a [Chip] and before the glyphs, so a span already sitting on a
// fill keeps it, and the text stays on top. A run that wraps is filled on
// every line it reaches.
type Fill struct {
	// Byte offsets into [SpanStyle].Content. An empty or reversed range fills
	// nothing, and the range is clamped to the content.
	Start, End int
	// A zero alpha paints nothing and is reported to [Style].OnFill all the same,
	// which is how a caller asks where a run of its own text landed without
	// marking it. Where a run lies is a result of the wrapping and is not knowable
	// before the paragraph is laid out.
	Color color.NRGBA
}

// A chip cannot change the height of the line it sits in: the fill takes the
// span's own shaped line box, so a caller can set a word on a chip without
// anything hung beside the line, a list marker or a gutter rule, moving. The
// line's wrapping counts the horizontal padding, except where the chip holds
// an edge flush: at the start of a line and before closing punctuation.
type Chip struct {
	// A zero alpha draws nothing.
	Color color.NRGBA
	// One dp wide at every density, the line width every other edge in this
	// library draws; a zero alpha draws none. A fill does not always stand off
	// its page: the platform's control fill is the page's own white in the light
	// appearance, and what says where such a chip is has to be its edge. The
	// caller decides whether the fill needs the help.
	Border color.NRGBA
	// Horizontal only, on each side, between the fill's edge and the glyphs.
	Padding unit.Dp
	Radius  unit.Dp
}

func (s SpanStyle) Font() font.Font {
	return font.Font{Typeface: s.Typeface, Style: s.Style, Weight: s.Weight}
}

// Derive the token-themed default with [FromTokens], then set OnLinkClick.
type Style struct {
	Color     color.NRGBA
	LinkColor color.NRGBA
	// The focus ring around the focused link is drawn in this colour.
	FocusColor color.NRGBA
	// Laid over a link's own colour while the pointer is on it, in the space the
	// platform composites in. It carries its own coverage, so one value moves a
	// link of any colour in the direction the appearance calls for; it is never
	// painted, only blended, so nothing downstream is handed a coverage.
	HoverColor color.NRGBA
	Size       unit.Sp
	// The whole line box in the CSS sense, not the gap between lines and not a
	// multiplier. The space left over after the tallest ascent and descent on a
	// line is split evenly above and below them. A smaller span leaves the box
	// alone: the box is the paragraph's. Zero leaves each line its shaped metrics.
	// A value below the natural line does not squeeze: lines drawn into a box
	// shorter than their glyphs would overlap.
	LineHeight unit.Sp
	// Called for every [Fill] the layout places, the colourless ones included,
	// with the span's index in the slice laid out, the fill's index in that
	// span's Fills, and the rectangle it covers in the paragraph's own
	// coordinates. A fill that wraps is reported once per line. The position is a
	// result of wrapping and is not knowable before the paragraph is laid out.
	OnFill func(span, fill int, r image.Rectangle)
	// The gtx argument is the live layout.Context of the frame the activation is
	// processed on, so a consumer can emit mvu.MessageOp{Message: ...}.Add(gtx.Ops)
	// inside the callback.
	OnLinkClick func(gtx layout.Context, url string)
	// Called only when the link changes: with its URL on the frame it is reached,
	// with the empty string on the frame it is left, and with the new URL on a
	// frame one link is left for another. A frame that reaches the same link
	// again calls nothing, so a consumer may do real work in it. The pointer
	// wins over the keyboard focus while both are on links: a reader moving the
	// pointer over the prose is asking about what is under it. So focus moving
	// between two links under a resting pointer says nothing, and the pointer
	// leaving the prose gives the address back to the focused link. The gtx
	// argument is the live layout.Context of that frame, as for OnLinkClick.
	OnLink func(gtx layout.Context, url string)
}

// Pass tokens.DefaultTypography.Body for the default desktop look. standsOn
// is the opaque fill the paragraph is drawn on: the focus ring carries a
// coverage, so what it lands as depends on what is under it. The zero value is
// the window's own plane. Only Size and LineHeight of body reach [Style],
// because typeface, weight and slant are per-span properties. It takes no
// [tokens.Density], which sizes controls and so has nothing to say about a
// paragraph.
func FromTokens(p tokens.PlatformColors, body tokens.TextStyle, standsOn color.NRGBA) Style {
	return Style{
		Color:      p.Text,
		LinkColor:  p.Link,
		FocusColor: focus.RingColor(p, surface.Or(standsOn, p.WindowBackground)),
		HoverColor: p.HoverOverlay,
		Size:       unit.Sp(body.Size),
		LineHeight: unit.Sp(body.LineHeight),
	}
}

const NoLink = -1

// Link indices count links, not spans, in document order; consecutive spans
// sharing a URL are one link. Use [Idle] for no interaction: the zero value
// refers to link 0.
type RenderState struct {
	// NoLink means none.
	HoveredLink int
	// NoLink means none.
	FocusedLink int
}

func Idle() RenderState {
	return RenderState{HoveredLink: NoLink, FocusedLink: NoLink}
}

// Allocate once per paragraph instance and reuse on every frame.
type State struct {
	links []*linkState
	// Offset by one: zero is no link, i+1 is link i. The offset lets the zero
	// value mean nothing has been reported, so a paragraph neither the pointer
	// nor the keyboard has ever been on reports no departure from it.
	reported int
	// Kept so a link whose URL changes under a resting pointer is reported
	// again.
	reportedURL string
}

func NewState() *State { return &State{} }

// Its pointer identity doubles as the link's focus and event tag, so links
// keep focus and in-flight gestures across frames and re-layouts.
type linkState struct {
	click      gesture.Click
	url        string
	pressedKey key.Name
	// In the paragraph's own coordinates: the union of the link's runs, reset at
	// the top of every draw.
	box image.Rectangle
	// One run per line the link reaches, and nruns is how many of them the last
	// draw filled in. They are kept by index across frames and never dropped,
	// because each run's hover tracks its own area by the address of that entry.
	runs  []*linkRun
	nruns int
}

// The pointer stands on a run, not on a link, which is what lets a wrapped
// link report the run under the pointer rather than the block around all of
// them.
type linkRun struct {
	hov gesture.Hover
	box image.Rectangle
	on  bool
}

// The entries are pointers so that growing the slice moves no
// [gesture.Hover]: its address is the tag its area is registered under.
func (l *linkState) run(i int) *linkRun {
	for len(l.runs) <= i {
		l.runs = append(l.runs, &linkRun{})
	}
	return l.runs[i]
}

// Surviving indices keep their identity, and with it their focus and
// gesture state.
func (s *State) sync(resolved []resolvedSpan, n int) {
	if len(s.links) > n {
		s.links = s.links[:n]
	}
	for len(s.links) < n {
		s.links = append(s.links, &linkState{})
	}
	for _, l := range s.links {
		l.box, l.nruns = image.Rectangle{}, 0
	}
	for _, r := range resolved {
		if r.link >= 0 {
			s.links[r.link].url = r.url
		}
	}
}

// It returns NoLink for none, and is valid after the previous frame's
// Layout.
func (s *State) HoveredLink() int {
	for i, l := range s.links {
		if l.click.Hovered() {
			return i
		}
	}
	return NoLink
}

// The box is in the paragraph's own coordinates; false means no link is
// under the pointer or the paragraph has not been laid out yet. The box is the
// run under the pointer and not the union of the link's runs: a wrapped link
// is annotated beside the line the reader is pointing at. Read it after
// [Layout] for this frame's geometry; read from inside OnLink it holds the
// previous frame's, which is the layout the pointer was tested against.
func (s *State) HoveredLinkBox() (image.Rectangle, bool) {
	for _, l := range s.links {
		if !l.click.Hovered() {
			continue
		}
		for i := 0; i < l.nruns; i++ {
			if r := l.runs[i]; r.on && !r.box.Empty() {
				return r.box, true
			}
		}
		// The pointer is on the link and on none of the runs the last draw
		// placed: the wrapping moved under it on this very frame. The block
		// around all of them is where the link is either way.
		if l.box.Empty() {
			return image.Rectangle{}, false
		}
		return l.box, true
	}
	return image.Rectangle{}, false
}

// The box is in the paragraph's own coordinates; false means no link holds
// the keyboard focus or the paragraph has not been laid out yet. The box is
// the union of the link's runs, because the keyboard reached the link and not
// one line of it.
func (s *State) FocusedLinkBox(gtx layout.Context) (image.Rectangle, bool) {
	for _, l := range s.links {
		if !gtx.Focused(l) {
			continue
		}
		if l.box.Empty() {
			return image.Rectangle{}, false
		}
		return l.box, true
	}
	return image.Rectangle{}, false
}

// It returns NoLink for none, and is valid after the previous frame's
// Layout.
func (s *State) FocusedLink(gtx layout.Context) int {
	for i, l := range s.links {
		if gtx.Focused(l) {
			return i
		}
	}
	return NoLink
}

// Spans wrap within gtx.Constraints.Max.X. The returned baseline is that of
// the paragraph's last line.
func Layout(gtx layout.Context, state *State, shaper *text.Shaper, style Style, spans []SpanStyle) layout.Dimensions {
	rs := processInput(gtx, state, style)
	// A focused link's band straddles its glyphs, so it is collected while
	// the run is drawn and painted once the whole paragraph is down.
	dims := focus.Around(gtx, func(gtx layout.Context) layout.Dimensions {
		return draw(gtx, shaper, style, spans, rs, state)
	})
	// Links created by this frame's draw must register their event filters
	// within the same frame their areas appear, or the router would drop events
	// arriving before the next frame. Draining again is idempotent for links that
	// already registered above.
	processInput(gtx, state, style)
	return dims
}

// For golden-image tests and static demonstrations; production code should
// use [Layout].
func Render(shaper *text.Shaper, style Style, spans []SpanStyle, s RenderState) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return focus.Around(gtx, func(gtx layout.Context) layout.Dimensions {
			return draw(gtx, shaper, style, spans, s, nil)
		})
	}
}

func processInput(gtx layout.Context, state *State, style Style) RenderState {
	rs := Idle()
	if state == nil {
		return rs
	}
	for i, l := range state.links {
		for {
			e, ok := l.click.Update(gtx.Source)
			if !ok {
				break
			}
			if e.Kind == gesture.KindClick && style.OnLinkClick != nil {
				style.OnLinkClick(gtx, l.url)
			}
		}
		// Registering the FocusFilter makes the link focusable, so the window's
		// default Tab handling traverses it. Space/Enter activates on release after a
		// press while focused, as widget.Clickable does.
		for {
			e, ok := gtx.Event(
				key.FocusFilter{Target: l},
				key.Filter{Focus: l, Name: key.NameReturn},
				key.Filter{Focus: l, Name: key.NameSpace},
			)
			if !ok {
				break
			}
			switch e := e.(type) {
			case key.FocusEvent:
				if e.Focus {
					l.pressedKey = ""
				}
			case key.Event:
				if !gtx.Focused(l) {
					break
				}
				if e.Name != key.NameReturn && e.Name != key.NameSpace {
					break
				}
				switch e.State {
				case key.Press:
					l.pressedKey = e.Name
				case key.Release:
					if l.pressedKey != e.Name {
						break
					}
					l.pressedKey = ""
					if style.OnLinkClick != nil {
						style.OnLinkClick(gtx, l.url)
					}
				}
			}
		}
		for j := 0; j < l.nruns; j++ {
			l.runs[j].on = l.runs[j].hov.Update(gtx.Source)
		}
		if l.click.Hovered() {
			rs.HoveredLink = i
		}
		if gtx.Focused(l) {
			rs.FocusedLink = i
		}
	}
	reportLink(gtx, state, style, rs)
	return rs
}

// The comparison is against what the state last reported rather than against
// the previous frame, which is what keeps the two drains [Layout] makes per
// frame to one call between them.
func reportLink(gtx layout.Context, state *State, style Style, rs RenderState) {
	if style.OnLink == nil {
		return
	}
	link, url := 0, ""
	switch {
	case rs.HoveredLink != NoLink:
		link, url = rs.HoveredLink+1, state.links[rs.HoveredLink].url
	case rs.FocusedLink != NoLink:
		link, url = rs.FocusedLink+1, state.links[rs.FocusedLink].url
	}
	if link == state.reported && url == state.reportedURL {
		return
	}
	state.reported, state.reportedURL = link, url
	style.OnLink(gtx, url)
}
