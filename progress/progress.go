package progress

import (
	"image"
	"image/color"
	"math"
	"time"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"

	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/tokens"
	"github.com/vibrantgio/theme/typeset"
)

// MEASURED in the stored reference's "What the indeterminate indicator
// measures", off System Settings checking for updates at 1x, where one pixel
// is one point.
const (
	Size    unit.Dp = 16
	Strokes         = 8
	// How long the darkest stroke stays at one place before it moves one
	// stroke clockwise. DERIVED: two steps in
	// 235 ms and two more in 224 ms.
	Step = 115 * time.Millisecond
)

// DERIVED in the stored reference's "What the indeterminate indicator
// measures": no captured platform window centres the two as one group, so
// the gap is half the indicator's measured extent, the wheel's radius.
const Gap unit.Dp = Size / 2

// In the 16 px box at 1x, each stroke runs from 3 px to 8 px off the centre
// and is 2 px wide. MEASURED with Size.
const (
	strokeInner = 3.0
	strokeOuter = 8.0
	strokeWidth = 2.0
)

// The darkest stroke is the label colour's own hue at this coverage, per
// scheme. MEASURED: the light darkest stroke reads #424242 over #f7f7f7,
// black at about 187/255; the dark lightest stroke reads #9e9e9e over
// #252525, white at about 140/255. The lightest stroke is QuaternaryLabel,
// within 5 levels in both schemes. The strokes between the two step evenly
// in colour; that spacing is DERIVED, not read.
const (
	headAlphaLight = 187
	headAlphaDark  = 140
)

type Props struct {
	// The strokes are the label hue and QuaternaryLabel, and the text is Label.
	Platform tokens.PlatformColors
	// The strokes and the text are flattened over it.
	Fill color.NRGBA
	// [Indicator] ignores it. An empty Text draws the indicator alone.
	Text string
	// [Region] and [Row] need it when Text is set.
	Shaper *text.Shaper
	// The zero value is tokens.DefaultTypography.
	Typography tokens.Typography
	// The stroke drawn darkest, counted clockwise from the top, when the frame
	// has no clock or Still is set, so
	// that a test and a stored image can fix the frame.
	Phase int
	// It exists for a screen that lays out a live frame and must not change
	// between two captures.
	Still bool
}

// MEASURED: the platform sets "Checking for updates…" at 13 pt in the system
// font's regular weight. The line box is the text's own, so the group's
// height centres the glyphs and not a role's leading.
func TextStyle(typ tokens.Typography) tokens.TextStyle {
	if typ.SystemFont.Size == 0 {
		typ = tokens.DefaultTypography
	}
	s := typ.SystemFont
	s.LineHeight = 0
	return s
}

// With a clock, the frame at the next step is requested. A frame with no
// clock, which is what a headless golden lays out, requests no frame, so a
// stored image is the same on every run.
func (p Props) phase(gtx layout.Context) int {
	if p.Still || gtx.Now.IsZero() {
		return ((p.Phase % Strokes) + Strokes) % Strokes
	}
	n := gtx.Now.UnixNano() / int64(Step)
	gtx.Execute(op.InvalidateCmd{At: time.Unix(0, (n+1)*int64(Step))})
	return int(n % Strokes)
}

// k counts steps behind the darkest: 0 is the darkest and Strokes-1 the
// lightest.
func StrokeColor(c tokens.PlatformColors, fill color.NRGBA, k int) color.NRGBA {
	head := c.Label
	head.A = headAlphaLight
	if c.Dark() {
		head.A = headAlphaDark
	}
	tail := c.QuaternaryLabel
	t := float64(k) / float64(Strokes-1)
	mix := func(a, b uint8) uint8 {
		return uint8(math.Round(float64(a) + t*(float64(b)-float64(a))))
	}
	col := color.NRGBA{R: mix(head.R, tail.R), G: mix(head.G, tail.G), B: mix(head.B, tail.B), A: mix(head.A, tail.A)}
	return vgcolor.Flatten(col, fill)
}

func Indicator(gtx layout.Context, p Props) layout.Dimensions {
	px := gtx.Dp(Size)
	s := float32(px) / float32(Size)
	head := p.phase(gtx)
	ctr := f32.Pt(float32(px)/2, float32(px)/2)
	for i := range Strokes {
		th := float64(i) * 2 * math.Pi / Strokes
		d := f32.Pt(float32(math.Sin(th)), float32(-math.Cos(th)))
		n := f32.Pt(-d.Y, d.X)
		in, out, hw := strokeInner*s, strokeOuter*s, strokeWidth*s/2
		var path clip.Path
		path.Begin(gtx.Ops)
		path.MoveTo(ctr.Add(d.Mul(in)).Add(n.Mul(hw)))
		path.LineTo(ctr.Add(d.Mul(out)).Add(n.Mul(hw)))
		path.LineTo(ctr.Add(d.Mul(out)).Sub(n.Mul(hw)))
		path.LineTo(ctr.Add(d.Mul(in)).Sub(n.Mul(hw)))
		path.Close()
		behind := ((head-i)%Strokes + Strokes) % Strokes
		paint.FillShape(gtx.Ops, StrokeColor(p.Platform, p.Fill, behind), clip.Outline{Path: path.End()}.Op())
	}
	return layout.Dimensions{Size: image.Pt(px, px)}
}

func drawText(gtx layout.Context, p Props, align text.Alignment) layout.Dimensions {
	return typeset.TextAligned(typeset.WithFill(gtx, p.Fill), p.Shaper, p.Text, TextStyle(p.Typography),
		vgcolor.Flatten(p.Platform.Label, p.Fill), 0, font.Normal, align)
}

func Region(gtx layout.Context, p Props) layout.Dimensions {
	frame := gtx.Constraints.Max
	if frame.X <= 0 || frame.Y <= 0 {
		return layout.Dimensions{Size: frame}
	}
	size := gtx.Dp(Size)
	height := size
	var call op.CallOp
	if p.Text != "" && p.Shaper != nil {
		tgtx := gtx
		tgtx.Constraints = layout.Constraints{Min: image.Pt(frame.X, 0), Max: frame}
		rec := op.Record(gtx.Ops)
		dims := drawText(tgtx, p, text.Middle)
		call = rec.Stop()
		height += gtx.Dp(Gap) + dims.Size.Y
	}
	top := max(frame.Y-height, 0) / 2
	off := op.Offset(image.Pt((frame.X-size)/2, top)).Push(gtx.Ops)
	Indicator(gtx, p)
	off.Pop()
	if p.Text != "" && p.Shaper != nil {
		off = op.Offset(image.Pt(0, top+size+gtx.Dp(Gap))).Push(gtx.Ops)
		call.Add(gtx.Ops)
		off.Pop()
	}
	return layout.Dimensions{Size: frame}
}

// Row draws no fill and no padding: the row it stands in owns both.
func Row(gtx layout.Context, p Props) layout.Dimensions {
	width := gtx.Constraints.Max.X
	size := gtx.Dp(Size)
	height := max(gtx.Constraints.Min.Y, size)
	var call op.CallOp
	var tdims layout.Dimensions
	if p.Text != "" && p.Shaper != nil {
		tgtx := gtx
		tgtx.Constraints = layout.Constraints{Max: image.Pt(max(width-size-gtx.Dp(Gap), 0), gtx.Constraints.Max.Y)}
		rec := op.Record(gtx.Ops)
		tdims = drawText(tgtx, p, text.Start)
		call = rec.Stop()
		height = max(height, tdims.Size.Y)
		off := op.Offset(image.Pt(0, (height-tdims.Size.Y)/2)).Push(gtx.Ops)
		call.Add(gtx.Ops)
		off.Pop()
	}
	off := op.Offset(image.Pt(width-size, (height-size)/2)).Push(gtx.Ops)
	Indicator(gtx, p)
	off.Pop()
	return layout.Dimensions{Size: image.Pt(width, height)}
}
