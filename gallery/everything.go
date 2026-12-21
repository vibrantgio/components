package main

import (
	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"

	"github.com/vibrantgio/components/gallery/inventory"
	complayout "github.com/vibrantgio/components/layout"
	"github.com/vibrantgio/components/list"
	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/tokens"
	"github.com/vibrantgio/theme/typeset"
)

// The per-family pages stay on the light scheme: theirs is close-up work on
// one component, and the whole-surface judgment this control serves is what
// the everything page is for.
func (g *gallery) colors() tokens.PlatformColors {
	if g.dark {
		return tokens.PlatformDark
	}
	return tokens.PlatformLight
}

// A per-family page draws light-scheme components whatever the control says,
// so its chrome stays on the light scheme with them.
func (g *gallery) chrome() tokens.PlatformColors {
	switch g.page {
	case pageEverything, pagePatterns, pageMarkdown, pageDragDrop, pageTextSize, pageSlider:
		return g.colors()
	}
	return tokens.PlatformLight
}

func (g *gallery) pageEverything(gtx layout.Context) layout.Dimensions {
	c := g.colors()
	items := []layout.Widget{g.pageBanner(c,
		"Everything",
		"Every published family in one column, in the current theme.")}
	items = append(items, g.inv.Items(c)...)
	return g.scrollItems(gtx, g.scrollSt[pageEverything], c, items)
}

func (g *gallery) pagePatterns(gtx layout.Context) layout.Dimensions {
	c := g.colors()
	items := []layout.Widget{g.pageBanner(c,
		"Patterns",
		"The compositions, drawn from static state in bounded slots.")}
	items = append(items, g.inv.GroupItems(c, inventory.Group{Name: "Patterns", Sections: g.inv.Patterns(c)})...)
	return g.scrollItems(gtx, g.scrollSt[pagePatterns], c, items)
}

func (g *gallery) pageMarkdown(gtx layout.Context) layout.Dimensions {
	c := g.colors()
	items := []layout.Widget{g.pageBanner(c,
		"Markdown",
		"A reading sample with a syntax specimen in its fence, laid out by the renderer itself.")}
	items = append(items, g.inv.GroupItems(c, inventory.Group{Name: "Markdown", Sections: g.inv.Reading(c)})...)
	return g.scrollItems(gtx, g.scrollSt[pageMarkdown], c, items)
}

// Only the rows that show are laid out, which is what keeps a page of three
// dozen sections cheap.
func (g *gallery) scrollItems(gtx layout.Context, st *list.State, c tokens.PlatformColors, items []layout.Widget) layout.Dimensions {
	paint.FillShape(gtx.Ops, c.WindowBackground, clip.Rect{Max: gtx.Constraints.Max}.Op())
	gtx = typeset.WithFill(gtx, c.WindowBackground)
	return list.Layout(gtx, st, items, func(gtx layout.Context, w layout.Widget) layout.Dimensions {
		return w(gtx)
	})
}

func (g *gallery) pageBanner(c tokens.PlatformColors, title, subtitle string) layout.Widget {
	plane := c.WindowBackground
	return func(gtx layout.Context) layout.Dimensions {
		// Each segment names the side it moves to. Pressing the segment
		// already filled asks for the scheme that is on screen, which is the
		// assignment below and not a flip.
		for seg := range g.schemeBtn {
			if g.schemeBtn[seg].Clicked(gtx) {
				g.dark = seg == schemeDarkSegment
			}
		}
		return complayout.InsetXY(24, 20).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return inventory.LabelAt(gtx, g.shaper, title, vgcolor.Flatten(c.Label, plane), 22, font.Font{Weight: font.Bold})
						}),
						layout.Rigid(complayout.VSpacer(6)),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return inventory.LabelAt(gtx, g.shaper, subtitle, vgcolor.Flatten(c.SecondaryLabel, plane), 13, font.Font{})
						}),
					)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					// Each half is pressed where it is drawn: this
					// control's pointer target is the track.
					return layout.Flex{}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return g.schemeBtn[schemeLightSegment].Layout(gtx,
								inventory.SchemeSegment(c, false, !g.dark))
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return g.schemeBtn[schemeDarkSegment].Layout(gtx,
								inventory.SchemeSegment(c, true, g.dark))
						}),
					)
				}),
			)
		})
	}
}
