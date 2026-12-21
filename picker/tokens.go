package picker

import (
	"gioui.org/text"

	"github.com/vibrantgio/components/scrollbar"
	"github.com/vibrantgio/theme/tokens"
)

// Two text styles, because the two triggers are drawn for two variants.
type resolvedTokens struct {
	platform tokens.PlatformColors
	body     tokens.TextStyle // SystemFont: the field and the menu rows
	title    tokens.TextStyle // SystemFont: the toolbar trigger
	spacing  tokens.SpacingScale
	radius   tokens.RadiusScale
	density  tokens.Density
	shaper   *text.Shaper // the theme's shaper; nil in the Render* paths
	// Already resolved for this frame, after the caller applied the platform's
	// "Show scroll bars" setting.
	bar scrollbar.Style
}
