// The colours, insets and mark of a control's box are here rather than in
// components/input because components/picker's field trigger is the same box
// under a different package: one control family, one set of names and numbers,
// and no second answer to keep in step.
package control

import (
	"image/color"

	"github.com/vibrantgio/components/internal/surface"
	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/tokens"
)

// The edge of the unchecked box, the unselected radio, the text field and the
// picker's field trigger at rest, measured off the Save panel's unfocused field
// in both appearances.
func Border(p tokens.PlatformColors) color.NRGBA { return p.FieldEdge }

// The interior of the unchecked box and of the unselected radio's gap ring.
func Fill(p tokens.PlatformColors) color.NRGBA { return p.TextBackground }

// MEASURED, save-dialog-light.png and save-dialog-dark.png, the unfocused
// "Tags:" field: its interior reads its sheet's own fill in both
// appearances — #ffffff light and #232a2f dark — where the platform's text
// background is #1e1e1e dark. The dark reading is what settles it: a field
// filling itself with the text background could not land on #232a2f. So a
// field on a sidebar material is that material inside its hairline, not a
// white box standing on it.
//
// When standsOn has alpha zero, the platform's text background stands in: on
// this platform it is the window's own plane and the content's fill alike.
func FieldFill(p tokens.PlatformColors, standsOn color.NRGBA) color.NRGBA {
	return surface.Or(standsOn, p.TextBackground)
}

// The fill of a search field on chrome, a sidebar or a toolbar: a fill of its
// own rather than the chrome material showing through the way [FieldFill] has a
// form field show it.
//
// MEASURED, system-settings-grouped-box-light.png and -dark.png, the field at
// the top of System Settings' sidebar: #e8e8e8 over a #fafaf9 sidebar light
// and #2f3234 over a #1c2124 one dark. The light value stands unchanged on
// Voice Memos' #ffffff toolbar band, so it is a colour and not a coverage
// over what the field stands on.
func Recess(p tokens.PlatformColors) color.NRGBA { return p.SidebarSearchFill }

// The fill of a search field in a toolbar: a different fill from the sidebar's
// [Recess] and from the bordered control beside it in the same band.
//
// MEASURED, voicememos-sidebar-light.png and voicememos-window.png, the
// search field at the trailing end of a frontmost Voice Memos toolbar: its
// interior is flat #e8e8e8 light — the value the sidebar recess carries — and
// #363636 dark over a #1e1e1e band, where the sidebar recess reads #2f3234
// and a bordered toolbar control reads #262626. Light the two recesses are
// one value; dark they are not, which is why the toolbar's carries a name of
// its own.
func ToolbarRecess(p tokens.PlatformColors) color.NRGBA { return p.ToolbarSearchFill }

// The edge of the toolbar's search recess is the platform's measured value and
// not an alpha name flattened, because no name lands the pixel. It is no colour
// in the light appearance, where the platform draws no rim at all, and a caller
// draws nothing there.
//
// It is apart from [ToolbarControlRim]: that one is #404040 over the control's
// own #262626, where this is #4d4d4d over the recess's #363636. The two are
// different pixels over different fills.
//
// MEASURED, voicememos-window.png, the search field at x 643-967, y 8-43 of a
// frontmost dark toolbar: #4d4d4d flat along y=8 and y=43 over x 669-941, and
// #4b4b4b and #4a4a4a down the columns at either end, so the rim runs the
// whole way round. MEASURED, voicememos-sidebar-light.png: the light band
// steps straight to the fill with no stroke row on any side.
func ToolbarSearchRim(p tokens.PlatformColors) color.NRGBA { return p.ToolbarSearchRim }

// The edge of a bordered toolbar control is the platform's measured value and
// not an alpha name flattened, because no name lands the pixel. It is no colour
// in the light appearance, where the platform draws no rim at all, and a caller
// draws nothing there.
//
// MEASURED, finder-window-untinted-dark.png, a frontmost window: a bordered
// toolbar control has a 1 px rim reading #404040 over its #262626 fill,
// lighter than both the fill and the #1e1e1e band — a highlight that lifts
// the control's edge. The separator over that fill gives #3b3b3b, five of
// 255 short of the pixel, and over the band #323232, which is why the value
// is carried rather than flattened. MEASURED, finder-window-light.png and
// finder-window-untinted-light.png: the band steps straight to the fill with
// no darker row on any side, and the separator's own black would be an edge
// the platform does not draw.
func ToolbarControlRim(p tokens.PlatformColors) color.NRGBA { return p.ToolbarControlRim }

// The colour of the prompt that a text field or a picker's field trigger shows
// while it has no value. beneath is the control's own fill.
func Placeholder(p tokens.PlatformColors, beneath color.NRGBA) color.NRGBA {
	return vgcolor.Flatten(p.PlaceholderText, beneath)
}

// beneath is what the part is drawn on: the surface for the control's own fill,
// and the faded fill itself for anything drawn over it.
//
// Text does not go through here. A switched-off control's text is
// [tokens.PlatformColors.DisabledControlText], the platform's own reduced
// coverage, which the Save panel's two switched-off checkboxes read at without
// any further fading.
func Faded(part, beneath color.NRGBA) color.NRGBA {
	return vgcolor.Flatten(vgcolor.Fade(part, tokens.DisabledCoverage), beneath)
}
