package list_test

import (
	"fmt"
	"image"
	"testing"

	"gioui.org/layout"

	"github.com/vibrantgio/components/bench"
	"github.com/vibrantgio/components/list"
	"github.com/vibrantgio/components/scrollbar"
	"github.com/vibrantgio/theme/tokens"
)

func BenchmarkListLayout(b *testing.B) {
	for _, n := range []int{10, 100, 1000, 10000} {
		items := makeItems(n)
		b.Run(fmt.Sprintf("N=%d", n), func(b *testing.B) {
			state := list.NewState()
			w := func(gtx layout.Context) layout.Dimensions {
				return list.Layout(gtx, state, items, colorRowFn)
			}
			bench.BenchFrame(b, w, bench.WithSize(image.Pt(viewW, viewH)))
		})
	}
}

func BenchmarkLayoutScrollbar(b *testing.B) {
	items := makeItems(10000)
	for _, tc := range []struct {
		name   string
		anchor list.Anchor
	}{
		{"Occupy", list.Occupy},
		{"Overlay", list.Overlay},
	} {
		b.Run(tc.name, func(b *testing.B) {
			state := list.NewState()
			bar := scrollbar.FromTokens(tokens.PlatformLight, tokens.PlatformLight.ControlBackground)
			w := func(gtx layout.Context) layout.Dimensions {
				return list.LayoutScrollbar(gtx, state, bar, tc.anchor, items, colorRowFn)
			}
			bench.BenchFrame(b, w, bench.WithSize(image.Pt(viewW, viewH)))
		})
	}
}
