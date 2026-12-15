// Package photo prepares user profile photos for progressive unblurring across
// Lv 1–4. Re-encoding to fresh JPEGs strips all EXIF metadata, and pre-blurred
// variants ensure a sharp photo is never served before Lv 4.
package photo

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	_ "image/png"
)

const (
	MaxBytes = 2 << 20 // 2 MB upload cap
	Size     = 256     // square avatar dimension in pixels
)

var (
	ErrTooLarge = errors.New("photo too large")
	ErrInvalid  = errors.New("unsupported or invalid photo")
)

// Variants holds the sharp (Lv 4) and pre-blurred (Lv 1–3) JPEG thumbnails.
type Variants struct {
	Sharp []byte
	Lv1   []byte
	Lv2   []byte
	Lv3   []byte
}

// Process decodes a JPEG or PNG, center-crops and scales it to Size×Size,
// strips EXIF by re-encoding, and builds server-side blurred variants for Lv 1–3.
func Process(raw []byte) (Variants, error) {
	if len(raw) == 0 || len(raw) > MaxBytes {
		if len(raw) > MaxBytes {
			return Variants{}, ErrTooLarge
		}
		return Variants{}, ErrInvalid
	}
	src, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return Variants{}, ErrInvalid
	}
	b := src.Bounds()
	if b.Dx() < 16 || b.Dy() < 16 || b.Dx() > 8000 || b.Dy() > 8000 {
		return Variants{}, ErrInvalid
	}

	base := cropScale(src, Size)
	sharp, err := encodeJPEG(base, 84)
	if err != nil {
		return Variants{}, err
	}
	lv3, err := encodeJPEG(boxBlur(base, 6, 3), 80)
	if err != nil {
		return Variants{}, err
	}
	lv2, err := encodeJPEG(boxBlur(base, 14, 3), 80)
	if err != nil {
		return Variants{}, err
	}
	lv1, err := encodeJPEG(boxBlur(base, 26, 3), 78)
	if err != nil {
		return Variants{}, err
	}

	return Variants{Sharp: sharp, Lv1: lv1, Lv2: lv2, Lv3: lv3}, nil
}

// cropScale center-crops src to a square and bilinearly scales to dst×dst.
func cropScale(src image.Image, dst int) *image.RGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	side := min(w, h)
	ox, oy := b.Min.X+(w-side)/2, b.Min.Y+(h-side)/2

	out := image.NewRGBA(image.Rect(0, 0, dst, dst))
	scale := float64(side) / float64(dst)
	for y := range dst {
		fy := float64(y)*scale + 0.5*scale - 0.5
		if fy < 0 {
			fy = 0
		}
		y0 := int(fy)
		y1 := min(y0+1, side-1)
		wy := fy - float64(y0)
		for x := range dst {
			fx := float64(x)*scale + 0.5*scale - 0.5
			if fx < 0 {
				fx = 0
			}
			x0 := int(fx)
			x1 := min(x0+1, side-1)
			wx := fx - float64(x0)

			c00 := rgbaAt(src, ox+x0, oy+y0)
			c10 := rgbaAt(src, ox+x1, oy+y0)
			c01 := rgbaAt(src, ox+x0, oy+y1)
			c11 := rgbaAt(src, ox+x1, oy+y1)
			off := out.PixOffset(x, y)
			for ch := range 3 {
				top := c00[ch]*(1-wx) + c10[ch]*wx
				bot := c01[ch]*(1-wx) + c11[ch]*wx
				out.Pix[off+ch] = uint8(top*(1-wy) + bot*wy + 0.5)
			}
			out.Pix[off+3] = 255
		}
	}
	return out
}

func rgbaAt(src image.Image, x, y int) [3]float64 {
	r, g, b, _ := src.At(x, y).RGBA()
	return [3]float64{float64(r >> 8), float64(g >> 8), float64(b >> 8)}
}

// boxBlur approximates a Gaussian blur via repeated separable horizontal +
// vertical box passes with edge clamping.
func boxBlur(src *image.RGBA, radius, passes int) *image.RGBA {
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	cur := image.NewRGBA(image.Rect(0, 0, w, h))
	copy(cur.Pix, src.Pix)
	tmp := image.NewRGBA(image.Rect(0, 0, w, h))
	win := 2*radius + 1

	for range passes {
		// Horizontal pass: cur -> tmp
		for y := range h {
			var sr, sg, sb int
			for dx := -radius; dx <= radius; dx++ {
				o := cur.PixOffset(clamp(dx, 0, w-1), y)
				sr += int(cur.Pix[o])
				sg += int(cur.Pix[o+1])
				sb += int(cur.Pix[o+2])
			}
			for x := range w {
				o := tmp.PixOffset(x, y)
				tmp.Pix[o], tmp.Pix[o+1], tmp.Pix[o+2], tmp.Pix[o+3] = uint8(sr/win), uint8(sg/win), uint8(sb/win), 255
				add := cur.PixOffset(clamp(x+radius+1, 0, w-1), y)
				rem := cur.PixOffset(clamp(x-radius, 0, w-1), y)
				sr += int(cur.Pix[add]) - int(cur.Pix[rem])
				sg += int(cur.Pix[add+1]) - int(cur.Pix[rem+1])
				sb += int(cur.Pix[add+2]) - int(cur.Pix[rem+2])
			}
		}
		// Vertical pass: tmp -> cur
		for x := range w {
			var sr, sg, sb int
			for dy := -radius; dy <= radius; dy++ {
				o := tmp.PixOffset(x, clamp(dy, 0, h-1))
				sr += int(tmp.Pix[o])
				sg += int(tmp.Pix[o+1])
				sb += int(tmp.Pix[o+2])
			}
			for y := range h {
				o := cur.PixOffset(x, y)
				cur.Pix[o], cur.Pix[o+1], cur.Pix[o+2], cur.Pix[o+3] = uint8(sr/win), uint8(sg/win), uint8(sb/win), 255
				add := tmp.PixOffset(x, clamp(y+radius+1, 0, h-1))
				rem := tmp.PixOffset(x, clamp(y-radius, 0, h-1))
				sr += int(tmp.Pix[add]) - int(tmp.Pix[rem])
				sg += int(tmp.Pix[add+1]) - int(tmp.Pix[rem+1])
				sb += int(tmp.Pix[add+2]) - int(tmp.Pix[rem+2])
			}
		}
	}
	return cur
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func encodeJPEG(img image.Image, quality int) ([]byte, error) {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
