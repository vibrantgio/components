package paragraph_test

import (
	"image"
	"testing"

	"github.com/vibrantgio/components/bench"
	"github.com/vibrantgio/components/paragraph"
	"github.com/vibrantgio/theme/tokens"
)

// The mixed test paragraph wraps over two lines at this size: a
// representative document paragraph rather than the 300×60 default.
var benchSize = image.Pt(400, 120)

// Per-span shaping is served from the shaper's layout cache after the first
// frame.
func BenchmarkRichtextRender(b *testing.B) {
	shaper := tokens.DefaultTypography.DeterministicShaper()
	style := paragraph.FromTokens(tokens.PlatformLight, tokens.DefaultTypography.Body, tokens.PlatformLight.WindowBackground)
	w := paragraph.Render(shaper, style, mixedSpans(), paragraph.Idle())
	bench.BenchFrame(b, w, bench.WithSize(benchSize))
}

func BenchmarkRichtextRenderFocused(b *testing.B) {
	shaper := tokens.DefaultTypography.DeterministicShaper()
	style := paragraph.FromTokens(tokens.PlatformLight, tokens.DefaultTypography.Body, tokens.PlatformLight.WindowBackground)
	w := paragraph.Render(shaper, style, mixedSpans(),
		paragraph.RenderState{HoveredLink: paragraph.NoLink, FocusedLink: 0})
	bench.BenchFrame(b, w, bench.WithSize(benchSize))
}
