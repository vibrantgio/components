package keyed

// V is typically a pointer type, so a change that a frame makes to a value
// is there in the next frame.
//
// A Deferred keeps the value of a key that left the list, and gives it
// again when the key comes back. So an editor's text and a checkbox's
// state stay after a deletion by mistake. The store then grows for as long
// as the Deferred lives; call Sweep to release the values of keys that are
// gone.
//
// A Deferred is frame state and has no lock. The window's goroutine owns it:
// For, Sweep and Len run during that window's layout. The values it gives are
// the state of the components that the same layout draws, and a lock on the
// store would not make them safe on a second goroutine. So each window has its
// own Deferred.
type Deferred[K comparable, V any] struct {
	store   map[K]V
	factory func(K) V
}

// factory is called at most once per unique key.
func Defer[K comparable, V any](factory func(K) V) *Deferred[K, V] {
	return &Deferred[K, V]{
		store:   make(map[K]V),
		factory: factory,
	}
}

// Call For in a layout.Widget, never in an rx.Map or another closure that a
// stream runs, because a stream runs it on its own goroutine.
func (d *Deferred[K, V]) For(key K) V {
	if v, ok := d.store[key]; ok {
		return v
	}
	v := d.factory(key)
	d.store[key] = v
	return v
}

// Call Sweep in the layout of the list, never in the application's update,
// because the update runs on the loop's goroutine.
func (d *Deferred[K, V]) Sweep(activeKeys []K) {
	live := make(map[K]struct{}, len(activeKeys))
	for _, k := range activeKeys {
		live[k] = struct{}{}
	}
	for k := range d.store {
		if _, ok := live[k]; !ok {
			delete(d.store, k)
		}
	}
}

func (d *Deferred[K, V]) Len() int {
	return len(d.store)
}
