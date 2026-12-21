package breadcrumb

import (
	"gioui.org/layout"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"image/color"

	"github.com/reactivego/rx"
	"github.com/vibrantgio/theme/theme"
	"github.com/vibrantgio/theme/tokens"
)

// Key names the place the segment stands for, stably, for as long as that
// place keeps appearing in the trail. Key is never drawn.
//
// A Segment with an empty Key takes its Title as its identity, which is
// wrong as soon as two places share a title; a trail whose segments can
// collide should say so with a Key.
type Segment struct {
	Key     string
	Title   string
	OnClick func(gtx layout.Context)
}

func (s Segment) identity() string {
	if s.Key != "" {
		return s.Key
	}
	return s.Title
}

// An empty segments lays out to zero Dimensions.
//
// The value holds the trail's interaction state and must be kept across
// frames: built once where the window is composed, called every frame. A
// TrailLayout built inside the frame it draws can never report a click,
// because a click is only ever delivered on the frame after the one that
// drew what was clicked.
type TrailLayout func(gtx layout.Context, segments []Segment) layout.Dimensions

type TrailProps struct {
	// Nil shapes the titles with the theme's shaper.
	Shaper *text.Shaper

	// Zero takes DefaultChevron.
	Chevron unit.Dp

	// The zero value is the window background.
	Surface color.NRGBA
}

// Every emission shares the one interaction state held for the
// subscription, so a token change mid-gesture costs no clicks.
func Trail(th rx.Observable[theme.Theme], props TrailProps) rx.Observable[TrailLayout] {
	resolved := resolveTokens(th)

	return rx.Defer(func() rx.Observable[TrailLayout] {
		st := new(trailState)

		return rx.Map(resolved, func(tok resolvedTokens) TrailLayout {
			shaper := props.Shaper
			if shaper == nil {
				shaper = tok.shaper
			}
			return func(gtx layout.Context, segments []Segment) layout.Dimensions {
				return st.layout(gtx, shaper, segments, tok.platform, props.Surface, tok.spacing, tok.title, props.Chevron)
			}
		})
	})
}

// The value NewTrail returns owns the trail's clickables and must outlive
// the frame, unlike Render's, which may be built inside the frame that
// calls it.
//
// props.Shaper is unread here: the shaper is the first argument. Pass
// tokens.DefaultTypography.SystemFont as title for the default desktop
// look. sp is unread here for the reason Render gives.
func NewTrail(
	shaper *text.Shaper,
	props TrailProps,
	p tokens.PlatformColors,
	sp tokens.SpacingScale,
	title tokens.TextStyle,
) TrailLayout {
	st := new(trailState)
	return func(gtx layout.Context, segments []Segment) layout.Dimensions {
		return st.layout(gtx, shaper, segments, p, props.Surface, sp, title, props.Chevron)
	}
}

// A click is delivered to the frame after the one that drew the segment
// clicked, and by then the trail may be a different trail. Gio addresses a
// queued pointer event to the tag the previous frame registered, so keying
// this state by identity sends the click to the place the user clicked.
// Keying by position, which is correct for Breadcrumb, would hand the
// click to whichever segment now stands where the clicked one stood.
//
// Two segments resolving to one identity are one affordance: they share a
// clickable, the first of them decides whether it is clickable and what it
// does, and a click fires once.
//
// No mutex and no atomics: every read and every write happens during
// layout, on the single goroutine Gio runs a frame on.
type trailState struct {
	segs map[string]*trailSegment
	// In trail order, so clicks are drained left to right rather than in map
	// order.
	order []string
	// It marks which identities the current pass has drawn, so the rest can
	// be retired without a second map.
	frame uint64
}

type trailSegment struct {
	click widget.Clickable
	// It is the callback that fires, because it is the one the user clicked:
	// the frame that drew the affordance is the frame whose purpose the click
	// carries.
	onClick func(gtx layout.Context)
	frame   uint64
}

// The drain runs first: until it has, the state still describes the trail
// the user was looking at when they pressed.
func (s *trailState) layout(
	gtx layout.Context,
	shaper *text.Shaper,
	segments []Segment,
	p tokens.PlatformColors,
	standsOn color.NRGBA,
	sp tokens.SpacingScale,
	style tokens.TextStyle,
	chevron unit.Dp,
) layout.Dimensions {
	s.fire(gtx)
	items, clicks := s.adopt(segments)
	return drawBreadcrumb(gtx, shaper, items, clicks, p, standsOn, sp, style, chevron)
}

// An identity that has since left the trail still reports: it was on
// screen when it was clicked, and dropping the click would lose an input
// the user actually made.
func (s *trailState) fire(gtx layout.Context) {
	for _, key := range s.order {
		seg := s.segs[key]
		if seg == nil || seg.onClick == nil {
			continue
		}
		for seg.click.Clicked(gtx) {
			seg.onClick(gtx)
		}
	}
}

// A retired identity registered no input area this frame, so nothing can
// queue against it after fire has drained it.
func (s *trailState) adopt(segments []Segment) ([]Item, []*widget.Clickable) {
	s.frame++
	s.order = s.order[:0]

	items := make([]Item, len(segments))
	clicks := make([]*widget.Clickable, len(segments))
	for i, seg := range segments {
		items[i] = Item{Title: seg.Title, OnClick: seg.OnClick}

		key := seg.identity()
		st := s.segs[key]
		if st == nil {
			if s.segs == nil {
				s.segs = make(map[string]*trailSegment, len(segments))
			}
			st = new(trailSegment)
			s.segs[key] = st
		}
		if st.frame != s.frame {
			// A later duplicate in this frame joins the affordance rather than
			// replacing it.
			st.frame = s.frame
			st.onClick = seg.OnClick
			s.order = append(s.order, key)
		}
		if st.onClick != nil {
			clicks[i] = &st.click
		}
	}

	for key, st := range s.segs {
		if st.frame != s.frame {
			delete(s.segs, key)
		}
	}
	return items, clicks
}
