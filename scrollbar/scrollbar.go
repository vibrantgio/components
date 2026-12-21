package scrollbar

import (
	"image/color"
	"time"

	"gioui.org/unit"
	"gioui.org/widget"

	"github.com/vibrantgio/components/internal/surface"
	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/tokens"
)

// Allocate a State once per scrollbar and reuse it on every frame.
type State struct {
	widget.Scrollbar

	seen bool
	// The field, rather than a zero lastActive, carries whether the bar
	// has ever been active, so the answer does not depend on what clock
	// the frames are run on.
	woke bool
	// A change of the viewport fractions between frames is what "the
	// content is scrolling" means here: the bar has no other way to know.
	start, end float32
	// The time is animation time. Activity is a scroll, a hover over the
	// gutter or thumb, or a drag.
	lastActive time.Time
}

func NewState() *State {
	return &State{}
}

type Style struct {
	// FromTokens flattens the platform's thumb onto what the bar rides, so
	// this colour is opaque; its alpha is what the fade scales, and
	// nothing but the fade makes the bar translucent.
	ThumbColor color.NRGBA
	// The track is a pill across the thumb's minor extent and the bar's
	// full major extent, inside TrackPadding. A colour with alpha 0 is not
	// painted.
	TrackColor color.NRGBA

	ThumbMinorWidth unit.Dp
	// The padding is on each side of the thumb.
	TrackPadding      unit.Dp
	ThumbCornerRadius unit.Dp
	ThumbMinLen       unit.Dp

	// Each entry is one match, as a fraction of the content's length in
	// [0,1], in any order. An empty slice paints nothing. The caller sets
	// this per frame and drops it when it drops the query, which is what
	// makes what is painted live exactly as long as the query does.
	Matches []float32
	// An index outside Matches — the -1 FromTokens starts at — paints
	// every match alike.
	Current int

	// FromTokens sets the theme's highlight fill, which is opaque, so the
	// bar marks a match in the fill the content itself marks it with.
	MatchFill color.NRGBA
	// FromTokens sets the same highlight fill as MatchFill. A caller sets
	// another colour here to show the current match apart from the rest.
	CurrentMatchFill color.NRGBA
	// The length is along the major axis, and what one match is painted as
	// spans the track's minor extent, the thumb's own width. The length has
	// to survive a 1:1 device pixel ratio, so it is a few dp and not one.
	MatchLen unit.Dp

	// The delay counts from the last scroll, hover over the gutter or thumb,
	// or drag. The zero value disables fading: the bar stays visible for as
	// long as the content overflows.
	FadeDelay time.Duration
	// FadeDuration is ignored when FadeDelay is zero. A zero value here
	// with a non-zero delay makes the bar vanish rather than fade.
	FadeDuration time.Duration

	// FromTokens flattens the standing track's fill onto the fill the bar
	// is drawn over, and Always moves it into TrackColor.
	standingTrack color.NRGBA
}

// Always is what the platform's "Show scroll bars" setting asks for when it is
// set to Always. The setting itself is read through the platform bridge — this
// package is below it and cannot ask — so an application reads it once and
// hands the answer here.
func (s Style) Always() Style {
	s.FadeDelay = 0
	s.ThumbMinorWidth = standingWidth
	s.TrackPadding = standingPadding
	s.ThumbCornerRadius = standingWidth / 2
	s.TrackColor = s.standingTrack
	return s
}

// The standing bar's measured geometry: an 11 px track and thumb, 3 px inside
// a 17 px lane, read off the platform's list at 1x.
const (
	standingWidth   unit.Dp = 11
	standingPadding unit.Dp = 3
)

// The standing track covers the label's black or white at 12 of 255 in both
// schemes, read off the platform's list at 1x.
const standingTrackCoverage = 12

func (s Style) Width() unit.Dp {
	return s.ThumbMinorWidth + 2*s.TrackPadding
}

// rides is the opaque fill the bar rides — the content's own, unless the
// caller put the bar on something else. The platform's thumb is its label's
// black or white at a measured coverage, and the platform composites that in
// encoded sRGB where Gio's rasterizer would composite it in linear light, so
// the coverage is flattened onto rides here and the bar paints an opaque
// thumb.
//
// The track is transparent by default: the platform's overlay bar shows no
// gutter until it is being operated.
func FromTokens(p tokens.PlatformColors, rides color.NRGBA) Style {
	rides = surface.Or(rides, p.ControlBackground)
	// The thumb's own colour is the label's black or white.
	track := p.ScrollbarThumb
	track.A = standingTrackCoverage
	return Style{
		ThumbColor:        vgcolor.Flatten(p.ScrollbarThumb, rides),
		TrackColor:        color.NRGBA{},
		ThumbMinorWidth:   6,
		TrackPadding:      2,
		ThumbCornerRadius: 3,
		ThumbMinLen:       16,
		Current:           -1,
		MatchFill:         p.HighlightFill,
		CurrentMatchFill:  p.HighlightFill,
		MatchLen:          3,
		FadeDelay:         time.Second,
		FadeDuration:      tokens.Motion.DurSlow,
		standingTrack:     vgcolor.Flatten(track, rides),
	}
}
