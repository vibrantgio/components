package surface

import "image/color"

// plane is the fill of the level the component stands at unless the caller
// moved it.
//
// A surface is an opaque fill, so alpha zero is no answer rather than a
// transparent one, and alpha zero is the zero value a Surface property is
// left at. On macOS 26 the window's plane, the content's fill and the
// chrome material carry one value in the light appearance, so an unstated surface
// is wrong only where something was deliberately put between.
//
// A component cannot work out for itself which surface it stands on: a caller
// that put it on a card, a selected row or a coloured fill says so through the
// component's Surface property.
func Or(stated, plane color.NRGBA) color.NRGBA {
	if stated.A == 0 {
		return plane
	}
	return stated
}
