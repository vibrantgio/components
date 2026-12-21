package icon

import "github.com/vibrantgio/svg"

type Kind uint8

const (
	KindSVG Kind = iota
	KindIVG
)

// An Icon stores icon data, not a painter: button.Props.Icon wants a painter
// with the signature func(gtx, sizePx, col), so rasterise through
// ivg/raster/gio or svg/driver/gio yourself.
type Icon struct {
	kind    Kind
	svgIcon *svg.Icon
	ivgData []byte
}

func FromSVG(i *svg.Icon) Icon {
	return Icon{kind: KindSVG, svgIcon: i}
}

func FromIVG(data []byte) Icon {
	return Icon{kind: KindIVG, ivgData: data}
}

func (i Icon) Kind() Kind { return i.kind }

// Only valid when Kind() == KindSVG: for another kind it returns the zero
// value rather than reporting an error.
func (i Icon) SVG() *svg.Icon { return i.svgIcon }

// Only valid when Kind() == KindIVG: for another kind it returns the zero
// value rather than reporting an error.
func (i Icon) IVG() []byte { return i.ivgData }

// Registry is a plain map with no locking, so register during start-up and
// read from the frame goroutine afterwards.
type Registry struct {
	m map[string]Icon
}

func New() *Registry {
	return &Registry{m: make(map[string]Icon)}
}

func (r *Registry) Register(name string, icon Icon) {
	r.m[name] = icon
}

func (r *Registry) Icon(name string) (Icon, bool) {
	icon, ok := r.m[name]
	return icon, ok
}
