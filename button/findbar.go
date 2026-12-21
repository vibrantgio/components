package button

import (
	"image/color"

	"gioui.org/io/pointer"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/widget"

	"github.com/reactivego/rx"
	"github.com/vibrantgio/components/icons"
	"github.com/vibrantgio/components/pointershape"
	"github.com/vibrantgio/mvu"
	"github.com/vibrantgio/theme/theme"
	"github.com/vibrantgio/theme/tokens"
)

type FindBarStepsProps struct {
	// The screen reader reads them.
	PreviousDescription string
	NextDescription     string

	// It is asked on every frame. While it answers false both segments are
	// disabled. A nil HasQuery keeps both segments enabled.
	HasQuery func() bool

	OnPrevious func(gtx layout.Context)
	OnNext     func(gtx layout.Context)

	// A nil message emits nothing.
	PreviousMessage any
	NextMessage     any

	// It is the find bar's own fill: a switched-off segment fades toward it,
	// and the focus ring composites over it.
	Surface color.NRGBA
}

// Nothing it draws records which segment was pressed last.
func FindBarSteps(th rx.Observable[theme.Theme], props FindBarStepsProps) rx.Observable[layout.Widget] {
	resolved := rx.SwitchMap(th, func(t theme.Theme) rx.Observable[resolvedTokens] {
		return rx.Map(
			rx.CombineLatest3(t.Platform, t.Radius, t.Density),
			func(n rx.Tuple3[tokens.PlatformColors, tokens.RadiusScale, tokens.Density]) resolvedTokens {
				return resolvedTokens{platform: n.First, radius: n.Second, density: n.Third}
			},
		)
	})
	return rx.Defer(func() rx.Observable[layout.Widget] {
		prev, next := &widget.Clickable{}, &widget.Clickable{}
		return rx.Map(resolved, func(tok resolvedTokens) layout.Widget {
			return func(gtx layout.Context) layout.Dimensions {
				enabled := props.HasQuery == nil || props.HasQuery()
				step := func(c *widget.Clickable, fn func(layout.Context), msg any) {
					for c.Clicked(gtx) {
						if !enabled {
							continue
						}
						if fn != nil {
							fn(gtx)
						}
						if msg != nil {
							mvu.MessageOp{Message: msg}.Add(gtx.Ops)
						}
					}
				}
				step(prev, props.OnPrevious, props.PreviousMessage)
				step(next, props.OnNext, props.NextMessage)

				segment := func(c *widget.Clickable, mark icons.Name, desc string) BorderedSegment {
					return BorderedSegment{
						Icon: icons.Mark(mark),
						State: RenderState{
							Variant:  FindBar,
							Surface:  props.Surface,
							Hovered:  enabled && c.Hovered(),
							Pressed:  enabled && c.Pressed(),
							Focused:  enabled && gtx.Focused(c),
							Disabled: !enabled,
						},
						Target: func(gtx layout.Context) layout.Dimensions {
							if !enabled {
								gtx = gtx.Disabled()
							}
							return c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								semantic.ClassOp(semantic.Button).Add(gtx.Ops)
								semantic.DescriptionOp(desc).Add(gtx.Ops)
								semantic.EnabledOp(enabled).Add(gtx.Ops)
								if enabled {
									pointershape.OverSize(gtx.Ops, gtx.Constraints.Min, pointer.CursorPointer)
								}
								return layout.Dimensions{Size: gtx.Constraints.Min}
							})
						},
					}
				}
				return BorderedSegments(gtx, nil, tok.platform, tok.radius, tokens.TextStyle{}, tok.density, []BorderedSegment{
					segment(prev, icons.ChevronLeft, props.PreviousDescription),
					segment(next, icons.ChevronRight, props.NextDescription),
				})
			}
		})
	})
}
