package domain

type optState uint8

const (
	optUnset optState = iota
	optNull
	optSet
)

// Optional 区分键不存在、显式 null 与有值三种状态。
type Optional[T any] struct {
	state optState
	value T
}

func (o Optional[T]) IsSet() bool  { return o.state != optUnset }
func (o Optional[T]) IsNull() bool { return o.state == optNull }

func (o Optional[T]) Value() (T, bool) {
	if o.state != optSet {
		var zero T
		return zero, false
	}
	return o.value, true
}

func (o *Optional[T]) Set(v T) {
	o.state = optSet
	o.value = v
}

func (o *Optional[T]) SetNull() {
	o.state = optNull
	var zero T
	o.value = zero
}

func (o *Optional[T]) Unset() {
	o.state = optUnset
	var zero T
	o.value = zero
}

func NewOptional[T any](v T) Optional[T] {
	var o Optional[T]
	o.Set(v)
	return o
}
