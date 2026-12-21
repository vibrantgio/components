package icon

import (
	"gioui.org/unit"

	"github.com/vibrantgio/theme/tokens"
)

// The size is [tokens.Density.SymbolSize]: exactly the symbol size
// components/button gives an icon-only button, centred in a ControlHeight
// square.
func Size(d tokens.Density) unit.Dp {
	return unit.Dp(d.SymbolSize)
}

var DefaultSize = Size(tokens.Comfortable)
