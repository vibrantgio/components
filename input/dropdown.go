package input

import (
	"gioui.org/layout"
	"gioui.org/text"

	"github.com/reactivego/rx"
	"github.com/vibrantgio/components/picker"
	"github.com/vibrantgio/theme/theme"
	"github.com/vibrantgio/theme/tokens"
)

// Deprecated: use picker.FieldState. This is an alias of it, so a state
// written against either name is the same value.
type DropdownRenderState = picker.FieldState

// Deprecated: use picker.FieldProps. This is an alias of it, so props written
// against either name are the same value.
type DropdownProps = picker.FieldProps

// Deprecated: the pick-one-from-many affordance is components/picker's, where
// one menu serves both the form variant's trigger and the chrome variant's.
// Use picker.Field, which this forwards to; it draws the same control from the
// same code, and picker.Menu is the surface it drops.
func Dropdown(th rx.Observable[theme.Theme], props DropdownProps) rx.Observable[layout.Widget] {
	return picker.Field(th, props)
}

// Deprecated: use picker.RenderField, which this forwards to.
func RenderDropdown(
	shaper *text.Shaper,
	p tokens.PlatformColors,
	sp tokens.SpacingScale,
	rad tokens.RadiusScale,
	body tokens.TextStyle,
	d tokens.Density,
	s DropdownRenderState,
) layout.Widget {
	return picker.RenderField(shaper, p, sp, rad, body, d, s)
}
