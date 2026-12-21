// Package golden is exported rather than internal on purpose: it owns the one
// headless-Gio capture path, so a golden test anywhere imports it rather than
// inlining a copy.
package golden

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gioui.org/gpu/headless"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/vibrantgio/components/composite"
)

// A package that imports this one must not declare a -golden.update of its
// own: two registrations of one flag name in a single binary is a panic in
// flag.Bool at init, before any test runs.
var update = flag.Bool("golden.update", false, "overwrite golden images with current output")

// The golden is testdata/golden/<name>.png in the calling test's package
// directory. That directory is shared by every test file in the package, so a
// name must be unique across the whole package: prefix it with the component.
//
// Without -golden.update a missing golden fails the test, which prevents
// silently passing tests with no stored baseline. A mismatch saves the actual
// output beside the golden as testdata/golden/<name>.actual.png.
func Render(t *testing.T, name string, size image.Point, draw layout.Widget) {
	t.Helper()
	Compare(t, name, Capture(t, size, draw))
}

// It has the update, missing-file and mismatch behaviour of [Render], and it
// does not need a GPU.
func Compare(t *testing.T, name string, img *image.RGBA) {
	t.Helper()
	path := filepath.Join("testdata", "golden", name+".png")

	if *update {
		if err := saveImage(path, img); err != nil {
			t.Fatalf("golden: save %s: %v", path, err)
		}
		return
	}

	stored, err := loadImage(path)
	if os.IsNotExist(err) {
		t.Fatalf("golden: %s not found; run go test -golden.update to create", path)
		return
	}
	if err != nil {
		t.Fatalf("golden: load %s: %v", path, err)
		return
	}

	if err := compare(stored, img); err != nil {
		actualPath := strings.TrimSuffix(path, ".png") + ".actual.png"
		_ = saveImage(actualPath, img)
		t.Fatalf("golden: %q: %v (actual saved to %s)", name, err, actualPath)
	}
}

// The conversion is free: Screenshot writes straight-alpha samples into its
// *image.RGBA, which is exactly what an *image.NRGBA holds, and saveImage
// re-labels them the other way round before encoding. A golden stored by
// either path is the same file.
func CompareNRGBA(t *testing.T, name string, img *image.NRGBA) {
	t.Helper()
	Compare(t, name, &image.RGBA{Pix: img.Pix, Stride: img.Stride, Rect: img.Rect})
}

// The result is nil when img matches. The size check comes first: once the
// bounds differ there is no pixel count to report. compare is apart from
// Render so that both failure conditions can be tested without a *testing.T
// that has to actually fail.
func compare(stored, img *image.RGBA) error {
	if sb, ib := stored.Bounds(), img.Bounds(); sb != ib {
		return fmt.Errorf("size changed: golden is %dx%d, render is %dx%d",
			sb.Dx(), sb.Dy(), ib.Dx(), ib.Dy())
	}
	if n := PixelDiff(stored, img); n > 0 {
		return fmt.Errorf("%d pixel(s) differ", n)
	}
	return nil
}

// The test is skipped if headless rendering is not available on the current
// platform, so it never returns nil.
//
// The metric is pinned at one pixel per dp and per sp. Every conversion in
// gioui.org/unit reads the zero unit.Metric as exactly that, but gio's
// widget.Image multiplies its transform by PxPerDp with no zero guard, so an
// image laid out under the zero metric collapses to nothing.
func Capture(t *testing.T, size image.Point, draw layout.Widget) *image.RGBA {
	t.Helper()
	w, err := headless.NewWindow(size.X, size.Y)
	if err != nil {
		t.Skipf("golden: headless rendering not supported: %v", err)
	}
	defer w.Release()

	var ops op.Ops
	gtx := layout.Context{
		Constraints: layout.Exact(size),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Ops:         &ops,
	}
	// An overlay that covers the frame composites against what is beneath
	// rather than against Gio's blend.
	gtx = composite.WithFrame(gtx)
	draw(gtx)

	if err := w.Frame(&ops); err != nil {
		t.Fatalf("golden: Frame: %v", err)
	}

	img := image.NewRGBA(image.Rectangle{Max: size})
	if err := w.Screenshot(img); err != nil {
		t.Fatalf("golden: Screenshot: %v", err)
	}
	return img
}

// a and b must have equal bounds; it panics if they do not. Callers test the
// count with some variant of n > 0 or n == 0, which a sentinel count answers
// wrongly in one direction or the other with no way to tell it apart from a
// real count. The stored-golden comparison, where a size change is a real
// outcome, compares Bounds itself first.
func PixelDiff(a, b *image.RGBA) int {
	if a.Bounds() != b.Bounds() {
		panic(fmt.Sprintf("golden: PixelDiff: images must have equal bounds, got %v and %v",
			a.Bounds(), b.Bounds()))
	}
	bounds := a.Bounds()
	n := 0
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			aOff := (y-bounds.Min.Y)*a.Stride + (x-bounds.Min.X)*4
			bOff := (y-bounds.Min.Y)*b.Stride + (x-bounds.Min.X)*4
			if a.Pix[aOff] != b.Pix[bOff] ||
				a.Pix[aOff+1] != b.Pix[bOff+1] ||
				a.Pix[aOff+2] != b.Pix[bOff+2] ||
				a.Pix[aOff+3] != b.Pix[bOff+3] {
				n++
			}
		}
	}
	return n
}

// It uses the encoder [Compare] stores goldens with, so that a diagnostic PNG
// and a stored golden are byte-for-byte the same file.
func Save(path string, img *image.RGBA) error { return saveImage(path, img) }

func saveImage(path string, img *image.RGBA) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	// headless.Screenshot fills *image.RGBA with straight-alpha (non-premultiplied)
	// pixel values. Wrapping as *image.NRGBA before encoding tells png.Encode to
	// store the bytes as-is, avoiding a premultiplication pass that would corrupt
	// the stored values for anti-aliased (partially-transparent) edge pixels.
	nrgba := &image.NRGBA{Pix: img.Pix, Stride: img.Stride, Rect: img.Rect}
	return png.Encode(f, nrgba)
}

// The raw pixel bytes are reinterpreted directly, so straight-alpha data
// written by saveImage round-trips without any alpha conversion.
func loadImage(path string) (*image.RGBA, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	decoded, err := png.Decode(f)
	if err != nil {
		return nil, err
	}
	switch v := decoded.(type) {
	case *image.RGBA:
		return v, nil
	case *image.NRGBA:
		// png.Decode returns NRGBA for 8-bit RGBA PNGs.
		// The raw Pix bytes are identical to RGBA layout, so we
		// reinterpret in-place without any alpha conversion.
		return &image.RGBA{Pix: v.Pix, Stride: v.Stride, Rect: v.Rect}, nil
	default:
		bounds := decoded.Bounds()
		rgba := image.NewRGBA(bounds)
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				rgba.Set(x, y, decoded.At(x, y))
			}
		}
		return rgba, nil
	}
}
