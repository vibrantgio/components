package keyed_test

import (
	"testing"

	"github.com/vibrantgio/components/keyed"
)

type Item struct {
	ID   string
	Text string
}

type RowState struct {
	EditText string
	Checked  bool
}

// frame gives each item's state in list order, as one frame's layout of
// the list asks for it.
func frame(d *keyed.Deferred[string, *RowState], list []Item) []*RowState {
	states := make([]*RowState, len(list))
	for i, item := range list {
		states[i] = d.For(item.ID)
	}
	return states
}

func newDeferred() *keyed.Deferred[string, *RowState] {
	return keyed.Defer(func(_ string) *RowState { return &RowState{} })
}

func TestReorderPreservesState(t *testing.T) {
	d := newDeferred()

	got := frame(d, []Item{{ID: "A"}, {ID: "B"}, {ID: "C"}})
	got[0].EditText = "edited A"
	got[1].Checked = true

	got2 := frame(d, []Item{{ID: "C"}, {ID: "A"}, {ID: "B"}})

	if got2[0].EditText != "" || got2[0].Checked {
		t.Errorf("C: expected zero state, got EditText=%q Checked=%v", got2[0].EditText, got2[0].Checked)
	}
	if got2[1].EditText != "edited A" {
		t.Errorf("A: expected EditText=%q, got %q", "edited A", got2[1].EditText)
	}
	if !got2[2].Checked {
		t.Error("B: expected Checked=true after reorder")
	}
}

func TestInsertionPreservesExistingState(t *testing.T) {
	d := newDeferred()

	got := frame(d, []Item{{ID: "A"}, {ID: "B"}})
	got[0].EditText = "edited A"
	got[1].Checked = true

	got2 := frame(d, []Item{{ID: "A"}, {ID: "C"}, {ID: "B"}})

	if got2[0].EditText != "edited A" {
		t.Errorf("A: expected EditText=%q, got %q", "edited A", got2[0].EditText)
	}
	if got2[1].EditText != "" || got2[1].Checked {
		t.Errorf("C: expected zero state, got EditText=%q Checked=%v", got2[1].EditText, got2[1].Checked)
	}
	if !got2[2].Checked {
		t.Error("B: expected Checked=true after insertion of C")
	}
}

// TestDeletionAndSweep checks that a deleted key keeps its value until
// Sweep, and comes back with a fresh value after Sweep.
func TestDeletionAndSweep(t *testing.T) {
	d := newDeferred()

	got := frame(d, []Item{{ID: "A"}, {ID: "B"}, {ID: "C"}})
	got[0].EditText = "edited A"
	got[1].Checked = true
	got[2].EditText = "edited C"

	got2 := frame(d, []Item{{ID: "A"}, {ID: "C"}})
	if got2[0].EditText != "edited A" {
		t.Errorf("A: expected EditText=%q after deletion of B, got %q", "edited A", got2[0].EditText)
	}
	if got2[1].EditText != "edited C" {
		t.Errorf("C: expected EditText=%q after deletion of B, got %q", "edited C", got2[1].EditText)
	}

	got3 := frame(d, []Item{{ID: "A"}, {ID: "B"}, {ID: "C"}})
	if !got3[1].Checked {
		t.Error("B: expected Checked=true on re-add before Sweep")
	}

	frame(d, []Item{{ID: "A"}, {ID: "C"}})
	d.Sweep([]string{"A", "C"})
	if d.Len() != 2 {
		t.Errorf("after Sweep([A,C]): expected Len=2, got %d", d.Len())
	}

	got5 := frame(d, []Item{{ID: "A"}, {ID: "B"}, {ID: "C"}})
	if got5[1].Checked {
		t.Error("B: expected Checked=false after Sweep")
	}
	if got5[1].EditText != "" {
		t.Errorf("B: expected EditText=\"\" after Sweep, got %q", got5[1].EditText)
	}
}
