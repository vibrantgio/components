package textsize

import (
	"image"
	"time"

	"gioui.org/app"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"

	"github.com/reactivego/rx"

	"github.com/vibrantgio/mvu"
	"github.com/vibrantgio/mvu/desktop"
	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/system"
	"github.com/vibrantgio/theme/theme"
	"github.com/vibrantgio/theme/tokens"
	"github.com/vibrantgio/theme/typeset"
)

// SettingsTitle is the title of the Settings window. TextEdit's and
// Dictionary's settings files hold the same title.
const SettingsTitle = "Settings"

// SettingsRowLabel is the text of the label beside the slider in Settings.
const SettingsRowLabel = "Text size"

// The Settings window's layout, in dp. Provenance: DERIVED, in
// `organisation/reference/macos/controls.md` under "What the Settings
// window holds". No capture holds a platform Settings window.
const (
	// settingsWidth is the width of the window's content.
	settingsWidth = 400
	// settingsMargin is the space between the window's edges and the group.
	settingsMargin = 20
	// settingsCorner is the corner of the group's box.
	settingsCorner = 8
	// settingsInset is the space between the box's sides and the label
	// beside the slider, and between the box's sides and the slider.
	settingsInset = 12
	// settingsRowHeight is the height of the text size row.
	settingsRowHeight = 40
	// settingsSliderWidth is the width of the slider with its symbols.
	settingsSliderWidth = 240
	// sliderHeight is the platform slider's height, as
	// "What the platform's slider draws offscreen" records it.
	sliderHeight = 16
)

// SettingsSize is the size of the Settings window's content, in dp. The
// window is as large as its one group needs, and the user does not resize
// it.
var SettingsSize = image.Pt(settingsWidth, 2*settingsMargin+settingsRowHeight)

// settingsWindow is the application's one Settings window.
type settingsWindow struct {
	one    *mvu.OneWindow
	slider *Slider
}

// settingsTheme is the theme the Settings window is drawn from. A test
// replaces it with a static theme.
var settingsTheme = func() rx.Observable[theme.Theme] { return system.LiveTheme(time.Second) }

// renderSettings draws the Settings window w until the user closes it. A
// test replaces it to open no native window.
var renderSettings = func(w *mvu.Window, layer rx.Observable[layout.Widget]) error {
	return w.Render(layer).Wait()
}

// SettingsItem returns the application menu's Settings item: "Settings…"
// with Cmd-comma. The item opens the application's one Settings window,
// or brings it to the front when it is open. The window shows the slider
// with its symbols, and a label beside the slider. The slider and the
// View menu's items change the one text size, and [State.Keep] keeps it.
// The item posts a [Message], and [State.Update] opens the window. The
// application adds the item to its menu bar, gives the Message to Update
// with the one case of [Message], and merges [State.Messages] into its
// loop. The slider's Messages reach the update through that stream. The
// application writes no other code for the window:
//
//	menu := desktop.NewMenuBar(w, append(append(own, size.MenuItems()...), size.SettingsItem())...)
//	models, runner := mvu.Loop(rx.Merge(w.Messages(), menu.Messages(), size.Messages()), init, update)
//
// The window is a window of its own, never a sheet on the main window. Its
// title is [SettingsTitle] and its content is [SettingsSize]: the user
// does not resize it. The library does not keep its place between
// launches: the window opens where the platform puts a new window. Two
// calls return items that open the same window.
func (s *State) SettingsItem() desktop.MenuItem {
	return desktop.SettingsItem(Message{action: openSettings})
}

// settingsWindow returns the State's one Settings window, and makes it on
// the first call.
func (s *State) settingsWindow() *settingsWindow {
	if s.settings == nil {
		sw := &settingsWindow{slider: NewSlider()}
		w, h := unit.Dp(SettingsSize.X), unit.Dp(SettingsSize.Y)
		sw.one = mvu.NewOneWindow(func(win *mvu.Window) error {
			// The window's frame loop waits when its one-Message channel
			// is full. This subscription reads the channel always, and a
			// write to post never waits for the application's loop. The
			// stream keeps only the newest Message, and Update ignores a
			// replayed one, only while each Message is a slider's: so the
			// forward passes on no other Message.
			sub := win.Messages().Subscribe(rx.GoroutineContext(), func(m mvu.Message, _ error, done bool) {
				if msg, ok := m.(Message); ok && !done && msg.action == setTextSize && msg.from != 0 {
					s.post.Next(msg)
				}
			})
			defer sub.Unsubscribe()
			return renderSettings(win, sw.layer(s.values))
		}, app.Title(SettingsTitle), app.Size(w, h), app.MinSize(w, h), app.MaxSize(w, h))
		s.settings = sw
	}
	return s.settings
}

// layer is the window's one layer: the window's content in the platform's
// colours at the latest Value of values. The window draws again each time
// the appearance or the text size changes. Each window calls layer once and
// gets a shaper of its own, because each window lays out on its own
// goroutine and Gio's shaper is not safe on two goroutines.
func (sw *settingsWindow) layer(values rx.Observable[Value]) rx.Observable[layout.Widget] {
	typ := new(tokens.Shapers).Of(tokens.DefaultTypography)
	colors := rx.SwitchMap(settingsTheme(), func(t theme.Theme) rx.Observable[tokens.PlatformColors] {
		return t.Platform
	})
	return rx.Map(rx.CombineLatest2(colors, values), func(c rx.Tuple2[tokens.PlatformColors, Value]) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return layoutSettings(gtx, typ.Shaper(), sw.slider, c.First, c.Second)
		}
	})
}

// layoutSettings draws the Settings window's content in the colour set p,
// its text with sh: the window's fill, one group's box, and in the box
// the label beside the slider at the start and the slider at the end. Nothing in
// it follows the text size: the knob's place shows the text size of v, or the
// text size of the slider's Message that the update has not taken.
func layoutSettings(gtx layout.Context, sh *text.Shaper, sl *Slider, p tokens.PlatformColors, v Value) layout.Dimensions {
	size := gtx.Constraints.Max
	paint.FillShape(gtx.Ops, p.WindowBackground, clip.Rect{Max: size}.Op())

	margin := gtx.Dp(settingsMargin)
	box := image.Rectangle{
		Min: image.Pt(margin, margin),
		Max: image.Pt(size.X-margin, margin+gtx.Dp(settingsRowHeight)),
	}
	paint.FillShape(gtx.Ops, p.CardFill, clip.UniformRRect(box, gtx.Dp(settingsCorner)).Op(gtx.Ops))

	defer op.Offset(box.Min).Push(gtx.Ops).Pop()
	row := typeset.WithFill(gtx, p.CardFill)
	row.Constraints = layout.Exact(box.Size())
	inset := layout.Inset{Left: settingsInset, Right: settingsInset}
	inset.Layout(row, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle, Spacing: layout.SpaceBetween}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = image.Point{}
				body := tokens.DefaultTypography.Body
				return typeset.Text(gtx, sh, SettingsRowLabel, body, vgcolor.Flatten(p.Label, p.CardFill), 1)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(settingsSliderWidth), gtx.Dp(sliderHeight)))
				return sl.Layout(gtx, SliderStyle{Platform: p, Surface: p.CardFill, Shaper: sh}, v)
			}),
		)
	})
	return layout.Dimensions{Size: size}
}
