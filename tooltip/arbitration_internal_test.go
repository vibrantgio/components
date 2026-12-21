package tooltip

import "testing"

func TestArbiterClaimHidesIncumbent(t *testing.T) {
	var a, b tooltipState

	arb := NewArbiter()
	arb.claim(&a)
	if !arb.isTop(&a) {
		t.Fatalf("first claim did not take top")
	}

	arb.claim(&b)
	if arb.isTop(&a) || !arb.isTop(&b) {
		t.Fatalf("after b's claim: isTop(a) = %v, isTop(b) = %v; want false, true", arb.isTop(&a), arb.isTop(&b))
	}

	arb.claim(&b)
	if !arb.isTop(&b) {
		t.Fatalf("re-claim by the holder lost top")
	}
}

func TestArbiterReleaseOnlyByHolder(t *testing.T) {
	var a, b tooltipState
	arb := NewArbiter()
	arb.claim(&a)
	arb.claim(&b)

	arb.release(&a)
	if !arb.isTop(&b) {
		t.Fatal("a's release evicted b, which had already taken top")
	}
	arb.release(&b)
	if arb.isTop(&b) || arb.top != nil {
		t.Fatalf("b's release left top = %v; want nil", arb.top)
	}
}

func TestNilArbiterArbitratesAlone(t *testing.T) {
	first, second := newState(Props{}), newState(Props{})
	if first.arb == nil || second.arb == nil {
		t.Fatal("a nil Props.Arbiter left the state with no arbiter at all")
	}
	if first.arb == second.arb {
		t.Errorf("two nil-Arbiter states share an arbiter (%p); each must get its own", first.arb)
	}

	own := NewArbiter()
	if st := newState(Props{Arbiter: own}); st.arb != own {
		t.Errorf("explicit Arbiter was not used; got %p, want %p", st.arb, own)
	}
}
