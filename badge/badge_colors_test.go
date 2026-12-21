package badge_test

import (
	"image/color"
	"testing"

	"github.com/vibrantgio/components/badge"
	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/tokens"
)

// Nothing here is derived, so what a test can hold is which platform
// name landed where, and that the five stay five.

// A badge that took the wrong system colour, systemYellow for Warning
// where the platform paints systemOrange, passes every geometry test in
// this package.
func TestEveryStatusIsThePlatformsColourForIt(t *testing.T) {
	for _, sc := range goldenSchemes {
		for _, tc := range []struct {
			status badge.Status
			name   string
			want   color.NRGBA
		}{
			{badge.Success, "SystemGreen", sc.p.SystemGreen},
			{badge.Warning, "SystemOrange", sc.p.SystemOrange},
			{badge.Error, "SystemRed", sc.p.SystemRed},
			{badge.Info, "SystemBlue", sc.p.SystemBlue},
			{badge.Neutral, "SystemGray", sc.p.SystemGray},
		} {
			if got := badge.Fill(sc.p, tc.status); got != tc.want {
				t.Errorf("%s: Fill(%v) = %v, want %s %v", sc.name, tc.status, got, tc.name, tc.want)
			}
		}
	}
}

func TestAFilledBadgeReadsInTheForegroundThePlatformPairsWithAFill(t *testing.T) {
	for _, sc := range goldenSchemes {
		want := sc.p.AlternateSelectedControlText
		if got := badge.Foreground(sc.p); got != want {
			t.Errorf("%s: Foreground = %v, want AlternateSelectedControlText %v", sc.name, got, want)
		}
	}
}

func TestABareSignIsTheSystemColourItself(t *testing.T) {
	for _, sc := range goldenSchemes {
		for _, st := range goldenStatuses {
			want := badge.Fill(sc.p, st.status)
			if st.status == badge.Neutral {
				want = vgcolor.Flatten(sc.p.SecondaryLabel, sc.p.WindowBackground)
			}
			if got := badge.BareForeground(sc.p, st.status, sc.p.WindowBackground); got != want {
				t.Errorf("%s %s: BareForeground = %v, want %v", sc.name, st.txt, got, want)
			}
		}
	}
}

// Hue is the one channel that separates the five once the shape is the
// same, so a collision here is two statuses a reader cannot tell apart.
func TestTheFiveStayFive(t *testing.T) {
	for _, sc := range goldenSchemes {
		for _, get := range []struct {
			name string
			fn   func(tokens.PlatformColors, badge.Status) color.NRGBA
		}{
			{"Fill", badge.Fill},
			{"BareForeground", func(p tokens.PlatformColors, st badge.Status) color.NRGBA {
				return badge.BareForeground(p, st, p.WindowBackground)
			}},
		} {
			seen := map[color.NRGBA]string{}
			for _, st := range goldenStatuses {
				c := get.fn(sc.p, st.status)
				if prev, dup := seen[c]; dup {
					t.Errorf("%s %s: %s and %s are both %v", sc.name, get.name, prev, st.txt, c)
				}
				seen[c] = st.txt
			}
		}
	}
}
