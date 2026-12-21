package initial

// The zero value is unset. Value is not safe for concurrent use: all calls
// must occur on the same goroutine.
type Value[T any] struct {
	v  T
	ok bool
}

func (v *Value[T]) IsSet() bool { return v.ok }

func (v *Value[T]) Set(val T) { v.v = val; v.ok = true }

// It panics if the value has not been set.
func (v *Value[T]) Get() T {
	if !v.ok {
		panic("initial.Value: Get called before Set")
	}
	return v.v
}

// fn is called at most once.
func (v *Value[T]) GetOrSet(fn func() T) T {
	if !v.ok {
		v.v = fn()
		v.ok = true
	}
	return v.v
}
