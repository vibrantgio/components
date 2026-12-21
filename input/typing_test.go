package input_test

import (
	"io"
	"strings"
	"testing"

	"github.com/reactivego/rx"

	"gioui.org/f32"
	"gioui.org/io/event"
	gioinput "gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/io/transfer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"

	"github.com/vibrantgio/components/icon"
	"github.com/vibrantgio/components/input"
	"github.com/vibrantgio/theme/theme"
	"github.com/vibrantgio/theme/tokens"
)

type typingHooks struct {
	seed     string
	focusTag func(event.Tag)
	onTyping func(layout.Context, input.Typing)
	onChange func(layout.Context, string)
	submit   bool
	// set receives the search field's SetText.
	set func(func(string))
}

var typingKinds = []struct {
	name  string
	field func(t *testing.T, h typingHooks) layout.Widget
}{
	{"borderless", func(t *testing.T, h typingHooks) layout.Widget {
		return liveBorderless(t, input.BorderlessTextFieldProps{
			Seed: h.seed, FocusTag: h.focusTag, OnTyping: h.onTyping,
			OnChange: h.onChange, Submit: h.submit,
		})
	}},
	{"bordered", func(t *testing.T, h typingHooks) layout.Widget {
		return liveTextField(t, input.TextFieldProps{
			Seed: h.seed, FocusTag: h.focusTag, OnTyping: h.onTyping,
			OnChange: h.onChange, Submit: h.submit,
		})
	}},
	{"search", func(t *testing.T, h typingHooks) layout.Widget {
		return materialize(t, input.SearchField(rx.Of(theme.Default()), input.SearchFieldProps{
			Seed: h.seed, FocusTag: h.focusTag, OnTyping: h.onTyping,
			OnChange: h.onChange, SetText: h.set, Shaper: defaultShaper(t),
		}))
	}},
}

type typingRig struct {
	t      *testing.T
	field  layout.Widget
	editor *widget.Editor
	r      *gioinput.Router
	ops    *op.Ops
	// left records each key that the field gave the window's Undo: true
	// for Redo. none is true when the window's Undo reports that it found
	// no change, and window is false when the rig sets no window Undo.
	left   []bool
	none   bool
	window bool
	// reports counts the OnTyping calls.
	state   input.Typing
	reports int
	changes int
	// set is the search field's SetText.
	set func(string)
}

func newTypingRig(t *testing.T, build func(*testing.T, typingHooks) layout.Widget, seed string, submit bool) *typingRig {
	t.Helper()
	rig := &typingRig{t: t, r: new(gioinput.Router), ops: new(op.Ops), window: true}
	var tag event.Tag
	rig.field = build(t, typingHooks{
		seed:     seed,
		focusTag: func(tg event.Tag) { tag = tg },
		onTyping: func(_ layout.Context, s input.Typing) {
			rig.state = s
			rig.reports++
		},
		onChange: func(layout.Context, string) { rig.changes++ },
		submit:   submit,
		set:      func(s func(string)) { rig.set = s },
	})
	rig.editor = tag.(*widget.Editor)
	rig.frame()
	rig.r.Source().Execute(key.FocusCmd{Tag: tag})
	rig.frame()
	rig.changes = 0
	return rig
}

func (rig *typingRig) frame() {
	driveTextFieldFrame(func(gtx layout.Context) layout.Dimensions {
		if rig.window {
			gtx = input.WithWindowUndo(gtx, func(_ layout.Context, redo bool) bool {
				rig.left = append(rig.left, redo)
				return !rig.none
			})
		}
		return rig.field(gtx)
	}, rig.ops, rig.r, borderlessSize)
}

func (rig *typingRig) undo() { rig.chord(key.ModShortcut) }
func (rig *typingRig) redo() { rig.chord(key.ModShortcut | key.ModShift) }

func (rig *typingRig) chord(mods key.Modifiers) {
	rig.r.Queue(key.Event{Name: "Z", Modifiers: mods, State: key.Press})
	rig.frame()
}

func (rig *typingRig) typeAtEnd(s string) {
	rig.moveTo(rig.editor.Len())
	n := rig.editor.Len()
	rig.r.Queue(key.EditEvent{Range: key.Range{Start: n, End: n}, Text: s})
	rig.frame()
}

func (rig *typingRig) moveTo(at int) {
	rig.r.Queue(key.SelectionEvent{Start: at, End: at})
	rig.frame()
}

// Each character is a replace of the selection and a selection after the
// character, as the platform's text input gives them.
func (rig *typingRig) typeKeys(s string) {
	for _, r := range s {
		start, end := rig.editor.Selection()
		start = min(start, end)
		rig.r.Queue(
			key.EditEvent{Range: key.Range{Start: start, End: end}, Text: string(r)},
			key.SelectionEvent{Start: start + 1, End: start + 1},
		)
		rig.frame()
	}
}

func (rig *typingRig) press(name key.Name, mods key.Modifiers) {
	rig.r.Queue(key.Event{Name: name, Modifiers: mods, State: key.Press})
	rig.frame()
}

func (rig *typingRig) paste(s string) {
	rig.press("V", key.ModShortcut)
	rig.r.Queue(transfer.DataEvent{Type: "application/text", Open: func() io.ReadCloser {
		return io.NopCloser(strings.NewReader(s))
	}})
	rig.frame()
}

func (rig *typingRig) focus(on bool) {
	var tag event.Tag
	if on {
		tag = rig.editor
	}
	rig.r.Source().Execute(key.FocusCmd{Tag: tag})
	rig.frame()
}

func (rig *typingRig) deleteAll() {
	rig.r.Queue(key.EditEvent{Range: key.Range{Start: 0, End: rig.editor.Len()}, Text: ""})
	rig.frame()
}

func (rig *typingRig) want(text string, state input.Typing, left ...bool) {
	rig.t.Helper()
	if got := rig.editor.Text(); got != text {
		rig.t.Errorf("the field holds %q, want %q", got, text)
	}
	if rig.state != state {
		rig.t.Errorf("the field reports %+v, want %+v", rig.state, state)
	}
	if len(rig.left) != len(left) {
		rig.t.Fatalf("the field left %v to the window, want %v", rig.left, left)
	}
	for i := range left {
		if rig.left[i] != left[i] {
			rig.t.Errorf("the field left %v to the window, want %v", rig.left, left)
		}
	}
}

var (
	noTyping   = input.Typing{}
	undoOnly   = input.Typing{Undo: true, RedoEnded: true}
	undoRedo   = input.Typing{Undo: true, Redo: true}
	redoOnly   = input.Typing{Redo: true}
	undoNoRedo = input.Typing{Undo: true}
)

func TestAFieldWithoutTypingLeavesUndoToTheWindow(t *testing.T) {
	for _, kind := range typingKinds {
		for _, seed := range []string{"Draft the notes", ""} {
			t.Run(kind.name+"/"+seed, func(t *testing.T) {
				rig := newTypingRig(t, kind.field, seed, false)
				rig.undo()
				rig.redo()
				rig.want(seed, noTyping, false, true)
				if rig.reports != 0 {
					t.Errorf("a field without typing reported its typing %d times", rig.reports)
				}
			})
		}
	}
}

func TestAFieldUnderNoWindowUndoChangesNothing(t *testing.T) {
	for _, kind := range typingKinds {
		t.Run(kind.name, func(t *testing.T) {
			rig := newTypingRig(t, kind.field, "Draft", false)
			rig.window = false
			rig.undo()
			rig.redo()
			rig.want("Draft", noTyping)
			rig.typeAtEnd(" the")
			rig.undo()
			rig.undo()
			rig.redo()
			rig.want("Draft the", undoNoRedo)
		})
	}
}

func TestAnUndoWithNoChangeLeavesRedoAsItWas(t *testing.T) {
	for _, kind := range typingKinds {
		t.Run(kind.name, func(t *testing.T) {
			rig := newTypingRig(t, kind.field, "Draft", false)
			rig.none = true
			rig.typeAtEnd(" the")
			rig.undo()
			rig.want("Draft", redoOnly)
			rig.undo()
			rig.want("Draft", redoOnly, false)
			rig.redo()
			rig.want("Draft the", undoNoRedo, false)
		})
	}
}

func TestAFieldMadeEmptyTakesUndo(t *testing.T) {
	for _, kind := range typingKinds {
		t.Run(kind.name, func(t *testing.T) {
			rig := newTypingRig(t, kind.field, "Draft", false)
			rig.deleteAll()
			rig.want("", undoOnly)
			rig.undo()
			rig.want("Draft", redoOnly)
			if rig.changes != 2 {
				t.Errorf("the deletion and the undo reported %d changes, want 2", rig.changes)
			}
		})
	}
}

func TestRedoFollowsTheOrderOfTheUndos(t *testing.T) {
	for _, kind := range typingKinds {
		t.Run(kind.name, func(t *testing.T) {
			rig := newTypingRig(t, kind.field, "", false)
			rig.typeAtEnd("ab")
			rig.typeAtEnd("cd")
			rig.want("abcd", undoOnly)
			rig.undo()
			rig.want("ab", undoRedo)
			if start, end := rig.editor.Selection(); start != 2 || end != 2 {
				t.Errorf("the undo selects %d to %d, want the caret where the removed text was", start, end)
			}
			rig.redo()
			rig.want("abcd", undoNoRedo)
			rig.undo()
			rig.typeAtEnd("x")
			rig.want("abx", undoOnly)
			rig.redo()
			rig.want("abx", undoOnly)
			rig.undo()
			rig.want("ab", undoRedo)
			rig.redo()
			rig.want("abx", undoNoRedo)
		})
	}
}

func TestRedoGoesToTheWindowFirstAfterAnUndoOfTheWindow(t *testing.T) {
	for _, kind := range typingKinds {
		t.Run(kind.name, func(t *testing.T) {
			rig := newTypingRig(t, kind.field, "Draft", false)
			rig.typeAtEnd(" the")
			rig.undo()
			rig.want("Draft", redoOnly)
			rig.undo()
			rig.want("Draft", noTyping, false)
			rig.redo()
			rig.want("Draft", redoOnly, false, true)
			rig.redo()
			rig.want("Draft the", undoNoRedo, false, true)
			rig.redo()
			rig.want("Draft the", undoNoRedo, false, true, true)
		})
	}
}

func TestASubmitLeavesNoTyping(t *testing.T) {
	for _, kind := range typingKinds[1:2] {
		t.Run(kind.name, func(t *testing.T) {
			rig := newTypingRig(t, kind.field, "", true)
			rig.typeAtEnd("Send this")
			rig.typeAtEnd("\n")
			rig.want("", noTyping)
			rig.undo()
			rig.want("", noTyping, false)
		})
	}
}

func TestTheSearchFieldsProgramTextIsNoTyping(t *testing.T) {
	rig := newTypingRig(t, typingKinds[2].field, "", false)
	rig.typeAtEnd("notes")
	rig.set("meeting")
	rig.frame()
	rig.want("meeting", noTyping)
	rig.r.Queue(key.Event{Name: key.NameEscape, State: key.Press})
	rig.frame()
	rig.want("", undoOnly)
	rig.undo()
	rig.want("meeting", redoOnly)
	rig.undo()
	rig.want("meeting", noTyping, false)
}

func TestARunOfTypingIsOneChange(t *testing.T) {
	for _, kind := range typingKinds {
		for _, seed := range []string{"", "Draft "} {
			t.Run(kind.name+"/"+seed, func(t *testing.T) {
				rig := newTypingRig(t, kind.field, seed, false)
				rig.moveTo(len(seed))
				rig.typeKeys("abcd")
				rig.want(seed+"abcd", undoOnly)
				rig.undo()
				rig.want(seed, redoOnly)
				rig.redo()
				rig.want(seed+"abcd", undoNoRedo)
			})
		}
	}
}

func TestAMoveOfTheInsertionPointStartsANewChange(t *testing.T) {
	for _, kind := range typingKinds {
		t.Run(kind.name, func(t *testing.T) {
			rig := newTypingRig(t, kind.field, "", false)
			rig.typeKeys("ab")
			rig.press(key.NameLeftArrow, 0)
			rig.typeKeys("x")
			rig.press(key.NameLeftArrow, 0)
			rig.press(key.NameRightArrow, 0)
			rig.typeKeys("yz")
			rig.want("axyzb", undoOnly)
			rig.undo()
			rig.want("axb", undoRedo)
			rig.undo()
			rig.want("ab", undoRedo)
			rig.undo()
			rig.want("", redoOnly)
		})
	}
}

func TestAPasteAndACutAreOneChangeEach(t *testing.T) {
	for _, kind := range typingKinds {
		t.Run(kind.name, func(t *testing.T) {
			rig := newTypingRig(t, kind.field, "", false)
			rig.typeKeys("ab")
			rig.paste("PQ")
			rig.typeKeys("cd")
			rig.want("abPQcd", undoOnly)
			rig.r.Queue(key.SelectionEvent{Start: 2, End: 4})
			rig.press("X", key.ModShortcut)
			rig.typeKeys("e")
			rig.want("abecd", undoOnly)
			for _, want := range []string{"abcd", "abPQcd", "abPQ", "ab"} {
				rig.undo()
				if got := rig.editor.Text(); got != want {
					t.Fatalf("Undo leaves %q, want %q", got, want)
				}
			}
			rig.undo()
			rig.want("", redoOnly)
		})
	}
}

// The input method replaces its marked text before the insertion point, and
// the commit is one more replace.
func TestAComposedCharacterJoinsTheRun(t *testing.T) {
	for _, kind := range typingKinds {
		t.Run(kind.name, func(t *testing.T) {
			rig := newTypingRig(t, kind.field, "", false)
			rig.typeKeys("ab")
			for _, text := range []string{"´", "é"} {
				rig.r.Queue(
					key.EditEvent{Range: key.Range{Start: 2, End: 2 + len([]rune(rig.editor.Text())) - 2}, Text: text},
					key.SelectionEvent{Start: 3, End: 3},
				)
				rig.frame()
			}
			rig.typeKeys("c")
			rig.want("abéc", undoOnly)
			rig.undo()
			rig.want("", redoOnly)
		})
	}
}

func TestADeleteKeyJoinsTheRun(t *testing.T) {
	for _, kind := range typingKinds {
		t.Run(kind.name, func(t *testing.T) {
			rig := newTypingRig(t, kind.field, "", false)
			rig.typeKeys("a")
			rig.press(key.NameDeleteBackward, 0)
			rig.want("", noTyping)
			rig.undo()
			rig.redo()
			rig.want("", noTyping, false, true)
			rig.left = nil
			rig.typeKeys("abc")
			rig.press(key.NameDeleteBackward, 0)
			rig.typeKeys("d")
			rig.want("abd", undoOnly)
			rig.undo()
			rig.want("", redoOnly)
			rig.redo()
			rig.moveTo(3)
			rig.typeKeys("e")
			rig.press(key.NameDeleteBackward, 0)
			rig.want("abd", undoOnly)
			rig.undo()
			rig.want("", redoOnly)
		})
	}
}

func TestAForwardDeleteKeyJoinsTheRun(t *testing.T) {
	for _, kind := range typingKinds {
		t.Run(kind.name, func(t *testing.T) {
			rig := newTypingRig(t, kind.field, "Draft", false)
			rig.moveTo(0)
			rig.typeKeys("x")
			rig.press(key.NameDeleteForward, 0)
			rig.press(key.NameDeleteForward, 0)
			rig.typeKeys("y")
			rig.want("xyaft", undoOnly)
			rig.press(key.NameDeleteForward, 0)
			rig.press(key.NameRightArrow, 0)
			rig.press(key.NameLeftArrow, 0)
			rig.press(key.NameDeleteForward, 0)
			rig.want("xyt", undoOnly)
			rig.undo()
			rig.want("xyft", undoRedo)
			rig.undo()
			rig.want("Draft", redoOnly)
			rig.redo()
			rig.redo()
			rig.want("xyt", undoNoRedo)
			rig.moveTo(2)
			rig.typeKeys("t")
			rig.press(key.NameDeleteBackward, 0)
			rig.typeKeys("t")
			rig.press(key.NameDeleteForward, 0)
			rig.want("xyt", undoOnly)
			rig.undo()
			rig.want("xyft", undoRedo)
		})
	}
}

func TestAFieldThatLosesTheKeyboardDropsItsTyping(t *testing.T) {
	for _, kind := range typingKinds {
		t.Run(kind.name, func(t *testing.T) {
			rig := newTypingRig(t, kind.field, "", false)
			rig.typeKeys("abc")
			rig.want("abc", undoOnly)
			rig.focus(false)
			rig.want("abc", noTyping)
			rig.focus(true)
			rig.redo()
			rig.undo()
			rig.want("abc", noTyping, true, false)
			rig.typeKeys("d")
			rig.undo()
			rig.want("abc", redoOnly, true, false)
			rig.focus(false)
			rig.focus(true)
			rig.redo()
			rig.want("abc", noTyping, true, false, true)
		})
	}
}

func TestTheSearchFieldsEscapeIsOneChange(t *testing.T) {
	rig := newTypingRig(t, typingKinds[2].field, "", false)
	rig.typeKeys("ab")
	rig.press(key.NameEscape, 0)
	rig.want("", undoOnly)
	rig.undo()
	rig.want("ab", undoRedo)
	rig.undo()
	rig.want("", redoOnly)
}

func TestTheSearchFieldsClearMarkIsOneChange(t *testing.T) {
	rig := newTypingRig(t, typingKinds[2].field, "", false)
	rig.typeKeys("ab")
	dims := driveTextFieldFrame(rig.field, rig.ops, rig.r, borderlessSize)
	pos := f32.Pt(float32(dims.Size.X)-clearTrail-float32(icon.Size(tokens.Comfortable))/2,
		float32(dims.Size.Y)/2)
	rig.r.Queue(
		pointer.Event{Kind: pointer.Press, Position: pos, Buttons: pointer.ButtonPrimary, Source: pointer.Mouse},
		pointer.Event{Kind: pointer.Release, Position: pos, Buttons: pointer.ButtonPrimary, Source: pointer.Mouse},
	)
	rig.frame()
	rig.frame()
	rig.want("", undoOnly)
	if !rig.r.Source().Focused(rig.editor) {
		t.Fatal("the clear mark took the keyboard from the field")
	}
	rig.undo()
	rig.want("ab", undoRedo)
	rig.undo()
	rig.want("", redoOnly)
}
