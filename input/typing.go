package input

import (
	"io"
	"unicode/utf8"

	"gioui.org/io/key"
	"gioui.org/io/transfer"
	"gioui.org/layout"
	"gioui.org/widget"
)

type Typing struct {
	// When false, the field gives Undo to the window.
	Undo bool
	Redo bool
	// True when the user typed after the last Undo: Redo then makes nothing
	// again, in the field or in the window, until an Undo reverses a change.
	RedoEnded bool
}

// The field keeps its own steps, because widget.Editor records each text the
// program puts in it as a change and does not tell whether it holds a change
// to reverse.
type typing struct {
	text string
	// undo holds the text before each change Undo can reverse, the last
	// change last. redo holds the text after each reversed change, the
	// last reversed change last.
	undo, redo []string
	// left counts the Undo keys that reversed a change of the window after
	// the field's typing was all reversed. Redo gives that many keys to the
	// window first, because Redo makes changes again in the opposite order
	// of the undos.
	left  int
	ended bool
	// run is true while the last undo step is a run of typed characters
	// that the next typed character joins. at is the insertion point after
	// the run.
	run bool
	at  int
	// start and end are the editor's selection before the next change.
	start, end int
	reported   Typing
}

func newTyping(text string) *typing { return &typing{text: text} }

// Call it with the text given to the editor's SetText, for a text the program
// puts in the field and for a field that loses the keyboard.
func (t *typing) reset(text string) {
	t.text, t.undo, t.redo, t.left, t.ended, t.run = text, nil, nil, 0, false, false
}

// The editor reads every press of Cmd-Z and Shift-Cmd-Z (Ctrl-Z and
// Shift-Ctrl-Z away from macOS) while it holds the keyboard, so keys reads
// them before the editor does. Call keys before the frame's first
// editor.Update: a key that puts a step back makes the editor report a change
// in that Update.
func (t *typing) keys(gtx layout.Context, editor *widget.Editor) {
	if !gtx.Focused(editor) && (len(t.undo) > 0 || len(t.redo) > 0 || t.left > 0 || t.ended || t.run) {
		t.reset(editor.Text())
	}
	t.start, t.end = selection(editor)
	if t.start != t.end || t.start != t.at {
		t.run = false
	}
	t.paste(gtx, editor)
	for {
		e, ok := gtx.Event(key.Filter{Focus: editor, Name: "Z", Required: key.ModShortcut, Optional: key.ModShift})
		if !ok {
			return
		}
		ke, ok := e.(key.Event)
		if !ok || ke.State != key.Press {
			continue
		}
		if ke.Modifiers.Contain(key.ModShift) {
			t.redoKey(gtx, editor)
		} else {
			t.undoKey(gtx, editor)
		}
	}
}

func (t *typing) undoKey(gtx layout.Context, editor *widget.Editor) {
	switch {
	case len(t.undo) > 0:
		t.step(editor, &t.undo, &t.redo)
	case windowUndo(gtx, false):
		t.ended = false
		if len(t.redo) > 0 {
			t.left++
		}
	}
}

func (t *typing) redoKey(gtx layout.Context, editor *widget.Editor) {
	switch {
	case t.ended:
	case t.left > 0 && windowUndo(gtx, true):
		t.left--
	case len(t.redo) > 0:
		// The window holds no change to make again before the field's.
		t.left = 0
		t.step(editor, &t.redo, &t.undo)
	case t.left == 0:
		windowUndo(gtx, true)
	default:
		t.left = 0
	}
}

// The editor reports the change in its next Update. A paste looks like typed
// characters in the editor's text, so the field takes it before the editor
// does.
func (t *typing) paste(gtx layout.Context, editor *widget.Editor) {
	for {
		e, ok := gtx.Event(transfer.TargetFilter{Target: editor, Type: "application/text"})
		if !ok {
			return
		}
		de, ok := e.(transfer.DataEvent)
		if !ok {
			continue
		}
		r := de.Open()
		content, err := io.ReadAll(r)
		r.Close()
		if err != nil {
			continue
		}
		editor.Insert(string(content))
		t.alone(editor)
	}
}

// An Undo of a step is not a new change, so it lets Redo act again.
func (t *typing) step(editor *widget.Editor, from, to *[]string) {
	next := (*from)[len(*from)-1]
	*from = (*from)[:len(*from)-1]
	*to = append(*to, t.text)
	restore(editor, t.text, next)
	t.text = next
	t.ended, t.run = false, false
}

func (t *typing) changed(editor *widget.Editor) { t.record(editor, true) }

func (t *typing) alone(editor *widget.Editor) { t.record(editor, false) }

// A change is typed when it keeps the text after the selection before it,
// and leaves the insertion point after the text it put in. A forward Delete
// key is typed too: it removes text after the insertion point and does not
// move the insertion point. DERIVED: a Delete key and a forward Delete key in
// a run join the run by one rule, and a committed composition joins the run.
// No typing capture measures how the platform groups them.
//
// DERIVED: typing over a selection starts a new change. DERIVED: a Delete of
// a selection is one change, as a cut is.
func (t *typing) record(editor *widget.Editor, typedOK bool) {
	text := editor.Text()
	lo, hi := t.start, t.end
	t.start, t.end = selection(editor)
	if text == t.text {
		return
	}
	typed := typedOK && t.start == t.end &&
		((lo == hi || t.end > lo) && keepsAfter(t.text, text, hi, t.end) ||
			lo == hi && t.end == lo && deletesAfter(t.text, text, lo))
	if !typed || !t.run || lo != hi || lo != t.at {
		t.undo = append(t.undo, t.text)
	}
	t.redo, t.left, t.ended = t.redo[:0], 0, true
	t.text, t.run, t.at = text, typed, t.end
	if n := len(t.undo); t.undo[n-1] == text {
		// A run that puts the text back as it was before the run is no
		// change. DERIVED: the run leaves no step for Undo. No typing capture
		// measures whether the platform keeps one.
		t.undo, t.run = t.undo[:n-1], false
		t.ended = t.ended && len(t.undo) > 0
	}
}

// keepsAfter is true when text ends with the runes of was from rune offset
// hi on, and those runes start at rune offset at in text.
func keepsAfter(was, text string, hi, at int) bool {
	w, n := []rune(was), []rune(text)
	if hi > len(w) {
		return false
	}
	rest := w[hi:]
	return at == len(n)-len(rest) && at >= 0 && string(n[at:]) == string(rest)
}

// deletesAfter is true when text is was with runes removed from rune
// offset at on, and the runes before at are the same in both.
func deletesAfter(was, text string, at int) bool {
	w, n := []rune(was), []rune(text)
	if at < 0 || at > len(n) || len(n) >= len(w) {
		return false
	}
	return string(n[:at]) == string(w[:at]) && string(n[at:]) == string(w[len(w)-len(n)+at:])
}

// selection is the editor's selection as rune offsets, the lower offset
// first.
func selection(editor *widget.Editor) (start, end int) {
	start, end = editor.Selection()
	if start > end {
		start, end = end, start
	}
	return start, end
}

func (t *typing) state() Typing {
	return Typing{
		Undo:      len(t.undo) > 0,
		Redo:      !t.ended && t.left == 0 && len(t.redo) > 0,
		RedoEnded: t.ended,
	}
}

func (t *typing) report(gtx layout.Context, on func(gtx layout.Context, typing Typing)) {
	s := t.state()
	if s == t.reported {
		return
	}
	t.reported = s
	if on != nil {
		on(gtx, s)
	}
}

// It selects the run of text that differs from from, as widget.Editor
// selects the text its own undo puts back.
func restore(editor *widget.Editor, from, text string) {
	pre := 0
	for pre < len(from) && pre < len(text) && from[pre] == text[pre] {
		pre++
	}
	for pre > 0 && pre < len(text) && !utf8.RuneStart(text[pre]) {
		pre--
	}
	suf := 0
	for suf < len(from)-pre && suf < len(text)-pre && from[len(from)-1-suf] == text[len(text)-1-suf] {
		suf++
	}
	for suf > 0 && !utf8.RuneStart(text[len(text)-suf]) {
		suf--
	}
	start := utf8.RuneCountInString(text[:pre])
	end := utf8.RuneCountInString(text[:len(text)-suf])
	editor.SetText(text)
	editor.SetCaret(end, start)
}
