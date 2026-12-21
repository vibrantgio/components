package inventory

import (
	"fmt"
	"image"
	"image/color"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	mdicons "golang.org/x/exp/shiny/materialdesign/icons"

	complayout "github.com/vibrantgio/components/layout"
	ivgraster "github.com/vibrantgio/ivg/raster/gio"
	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/tokens"
	"github.com/vibrantgio/theme/typeset"
)

// The column is looked at whole, because that is the only way a theme can be
// judged: a fill that flatters a button in isolation can still leave the tag
// row muddy against the card it sits on. The rows are a function of the set
// alone, so re-theming is calling this again with another set.
func (inv *Inventory) Items(c tokens.PlatformColors) []layout.Widget {
	groups := inv.Groups(c)
	items := make([]layout.Widget, 0, 8*len(groups))
	total := 0
	for _, grp := range groups {
		total += len(grp.Sections)
		items = append(items, inv.GroupItems(c, grp)...)
	}
	return append(items, inv.PageEnd(c, total))
}

// It returns -1 when no section has that name. It names the heading rather than
// the body, because a body arriving with its label off the top of the viewport
// reads as a fragment of whatever was above it.
func (inv *Inventory) ItemIndex(c tokens.PlatformColors, name string) int {
	row := 0
	for _, grp := range inv.Groups(c) {
		row++ // the group's banner
		for _, s := range grp.Sections {
			if s.Name == name {
				return row
			}
			row += 2 // the section's heading and its body
		}
	}
	return -1
}

func (inv *Inventory) GroupItems(c tokens.PlatformColors, grp Group) []layout.Widget {
	items := make([]layout.Widget, 0, 1+2*len(grp.Sections))
	items = append(items, groupBanner(inv.shaper, c, grp.Name))
	for _, s := range grp.Sections {
		s := s
		items = append(items, sectionHeaderRow(inv.shaper, c, s.Title), sectionBody(c, s))
	}
	return items
}

// The banner is dropped because the title that was clicked to reach such a
// surface has said the group's name already. A name no group carries returns
// nil: that is a wiring fault, meant to be caught by a caller's test rather
// than hidden as a blank column.
func (inv *Inventory) TabItems(c tokens.PlatformColors, group string) []layout.Widget {
	for _, grp := range inv.Groups(c) {
		if grp.Name != group {
			continue
		}
		rows := inv.GroupItems(c, grp)
		return append(rows[1:], inv.PageEnd(c, len(grp.Sections)))
	}
	return nil
}

// A column this tall that simply stops reads as a render that gave out; a
// closing line says it ended on purpose.
func (inv *Inventory) PageEnd(c tokens.PlatformColors, sections int) layout.Widget {
	return pageEnd(inv.shaper, c, sections)
}

func pageEnd(shaper *text.Shaper, c tokens.PlatformColors, sections int) layout.Widget {
	fill := ChromeSurface(c)
	return func(gtx layout.Context) layout.Dimensions {
		h := gtx.Dp(64)
		sz := image.Pt(gtx.Constraints.Max.X, h)
		paint.FillShape(gtx.Ops, fill, clip.Rect{Max: sz}.Op())
		paint.FillShape(gtx.Ops, vgcolor.Flatten(c.Separator, fill),
			clip.Rect(image.Rect(0, 0, sz.X, 1)).Op())
		gtx = typeset.WithFill(gtx, fill)
		gtx.Constraints = layout.Exact(sz)
		return complayout.InsetXY(24, 24).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return LabelAt(gtx, shaper,
				fmt.Sprintf("End of the inventory — %d sections in the current set.", sections),
				vgcolor.Flatten(c.SecondaryLabel, fill), 12, font.Font{})
		})
	}
}

// The banner is the one row on the column carrying a fill of its own, the
// platform's box fill, so a reader can find where one module's families end
// without a colour the platform does not paint.
func groupBanner(shaper *text.Shaper, c tokens.PlatformColors, name string) layout.Widget {
	fill := c.CardFill
	return func(gtx layout.Context) layout.Dimensions {
		h := gtx.Dp(44)
		sz := image.Pt(gtx.Constraints.Max.X, h)
		paint.FillShape(gtx.Ops, fill, clip.Rect{Max: sz}.Op())
		paint.FillShape(gtx.Ops, vgcolor.Flatten(c.Separator, fill),
			clip.Rect(image.Rect(0, h-1, sz.X, h)).Op())
		gtx = typeset.WithFill(gtx, fill)
		gtx.Constraints = layout.Exact(sz)
		return complayout.InsetXY(24, 13).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return LabelAt(gtx, shaper, name, vgcolor.Flatten(c.Label, fill), 15, font.Font{Weight: font.Bold})
		})
	}
}

func sectionHeaderRow(shaper *text.Shaper, c tokens.PlatformColors, title string) layout.Widget {
	fill := ChromeSurface(c)
	return func(gtx layout.Context) layout.Dimensions {
		h := gtx.Dp(32)
		sz := image.Pt(gtx.Constraints.Max.X, h)
		// In the light appearance the chrome material is the content's own
		// fill, so the seam is what the row is read by; a seam above it as well
		// as below closes it off from the family over it.
		paint.FillShape(gtx.Ops, fill, clip.Rect{Max: sz}.Op())
		seam := vgcolor.Flatten(c.Separator, fill)
		paint.FillShape(gtx.Ops, seam, clip.Rect(image.Rect(0, 0, sz.X, 1)).Op())
		paint.FillShape(gtx.Ops, seam, clip.Rect(image.Rect(0, h-1, sz.X, h)).Op())
		gtx = typeset.WithFill(gtx, fill)
		gtx.Constraints = layout.Exact(sz)
		return complayout.InsetXY(24, 8).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return LabelAt(gtx, shaper, title, vgcolor.Flatten(c.Label, fill), 13, font.Font{Weight: font.Bold})
		})
	}
}

// Exported because a caller that puts something of its own beside a body has to
// land on the same margin, and a number copied would drift the first time this
// one moved.
const (
	SectionPadX unit.Dp = 24
	SectionPadY unit.Dp = 20
)

func sectionBody(c tokens.PlatformColors, s Section) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		h := gtx.Dp(s.Height) + gtx.Dp(2*SectionPadY)
		full := image.Pt(gtx.Constraints.Max.X, h)
		paint.FillShape(gtx.Ops, SectionSurface(c), clip.Rect{Max: full}.Op())
		gtx = typeset.WithFill(gtx, SectionSurface(c))
		gtx.Constraints = layout.Exact(full)
		return complayout.InsetXY(float32(SectionPadX), float32(SectionPadY)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Max.Y = gtx.Dp(s.Height)
			gtx.Constraints.Min.Y = 0
			gtx.Constraints.Min.X = 0
			s.Body(gtx)
			return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, gtx.Dp(s.Height))}
		})
	}
}

func Column(items []layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		cs := make([]layout.FlexChild, len(items))
		for i, w := range items {
			cs[i] = layout.Rigid(w)
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, cs...)
	}
}

const (
	// This control's pointer target is the control, so a segment is pressed
	// where it is drawn. The height is a chrome scale rather than a page one:
	// the track is cut to the smallest height that still draws the symbol, the
	// fill inside it clearing schemeIconSize by a point at each edge. The
	// platform's own title bar is a 32 px band whose controls are 14 px across,
	// and a track at the height of a control on a page is taller than the whole
	// of that band.
	SchemeSegmentW unit.Dp = 44
	SchemeSwitchH  unit.Dp = 28
	SchemeSwitchW          = 2 * SchemeSegmentW

	// The symbol does not follow the track down: at chrome scale the same mark
	// is drawn with less room around it.
	schemeIconSize unit.Dp = 20
	// The track showing all round the fill is what makes the pair read as one
	// control with a marker on it rather than as two buttons that touch. With
	// the symbol fixed, the inset is also the floor under the track's height.
	schemeThumbInset unit.Dp = 3
)

// The scheme on screen is filled: dark set fills the moon.
// It paints and measures only: a caller that wants a press puts one on each
// half rather than on the pair. Pointing at the moon asks for dark, whatever is
// on screen, and pointing at the filled segment asks for nothing.
func SchemeSwitch(c tokens.PlatformColors, dark bool) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{}.Layout(gtx,
			layout.Rigid(SchemeSegment(c, false, !dark)),
			layout.Rigid(SchemeSegment(c, true, dark)),
		)
	}
}

// The segment is the moon half when dark is set and the sun half otherwise,
// filled when selected says the scheme it names is the one on screen. Each half
// rounds off only its outer corners, so two of them side by side close into one
// track with no seam. A caller puts its own click area over each half as
// drawn: the track is the target.
func SchemeSegment(c tokens.PlatformColors, dark, selected bool) layout.Widget {
	foreground, fill := schemeSegmentColors(c, selected)
	symbol := schemeSymbol(dark, foreground)
	return func(gtx layout.Context) layout.Dimensions {
		w, h := gtx.Dp(SchemeSegmentW), gtx.Dp(SchemeSwitchH)
		r := h / 2
		track := clip.RRect{Rect: image.Rect(0, 0, w, h), NW: r, SW: r}
		if dark {
			track = clip.RRect{Rect: image.Rect(0, 0, w, h), NE: r, SE: r}
		}
		paint.FillShape(gtx.Ops, schemeTrack(c), track.Op(gtx.Ops))
		if selected {
			in := gtx.Dp(schemeThumbInset)
			thumb := clip.RRect{
				Rect: image.Rect(in, in, w-in, h-in),
				NW:   (h - 2*in) / 2, SW: (h - 2*in) / 2,
				NE: (h - 2*in) / 2, SE: (h - 2*in) / 2,
			}
			paint.FillShape(gtx.Ops, fill, thumb.Op(gtx.Ops))
		}
		size := gtx.Dp(schemeIconSize)
		off := op.Offset(image.Pt((w-size)/2, (h-size)/2)).Push(gtx.Ops)
		gtx.Constraints = layout.Exact(image.Pt(size, size))
		symbol(gtx)
		off.Pop()
		return layout.Dimensions{Size: image.Pt(w, h)}
	}
}

// The platform's push button is what a segmented control is made of.
func schemeTrack(c tokens.PlatformColors) color.NRGBA { return c.PushButtonFill }

// Both colours come out of here rather than being written where they are
// painted, so what a contrast measurement reads is what the control draws.
func schemeSegmentColors(c tokens.PlatformColors, selected bool) (foreground, fill color.NRGBA) {
	if selected {
		return c.AlternateSelectedControlText, c.SelectedContentBackground
	}
	track := schemeTrack(c)
	return vgcolor.Flatten(c.ControlText, track), track
}

// The vector carries its own colours, which on the wrong fill would be a dark
// disc on a dark segment, so the colour is substituted on the way in. It is not
// cached: a cache would be shared mutable state in a package where a surface is
// a function of the tokens it was handed.
func schemeSymbol(dark bool, foreground color.NRGBA) layout.Widget {
	data := mdicons.ImageWBSunny
	if dark {
		data = mdicons.ImageBrightness2
	}
	w, err := ivgraster.Widget(data, schemeIconSize, schemeIconSize, ivgraster.WithColors(foreground))
	if err != nil {
		// A symbol that will not decode leaves a blank of the right size: the
		// control keeps its shape and its targets, which is more than a panic
		// on a paint path would leave.
		return func(gtx layout.Context) layout.Dimensions {
			return layout.Dimensions{Size: gtx.Constraints.Max}
		}
	}
	return w
}

// A flat swatch needs a hairline to be visible against a surface of nearly its
// own colour.
func swatchBorder(gtx layout.Context, col color.NRGBA, size image.Point, width unit.Dp) {
	w := gtx.Dp(width)
	paint.FillShape(gtx.Ops, col, clip.Rect(image.Rect(0, 0, size.X, w)).Op())
	paint.FillShape(gtx.Ops, col, clip.Rect(image.Rect(0, size.Y-w, size.X, size.Y)).Op())
	paint.FillShape(gtx.Ops, col, clip.Rect(image.Rect(0, 0, w, size.Y)).Op())
	paint.FillShape(gtx.Ops, col, clip.Rect(image.Rect(size.X-w, 0, size.X, size.Y)).Op())
}
