package photo

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
)

func sampleImage() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 120, 80))
	for y := range 80 {
		for x := range 120 {
			if (x/10+y/10)%2 == 0 {
				img.SetRGBA(x, y, color.RGBA{220, 40, 60, 255})
			} else {
				img.SetRGBA(x, y, color.RGBA{20, 190, 180, 255})
			}
		}
	}
	return img
}

func variance(t *testing.T, data []byte) float64 {
	t.Helper()
	img, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("decode jpeg: %v", err)
	}
	if img.Bounds().Dx() != Size || img.Bounds().Dy() != Size {
		t.Fatalf("got %dx%d, want %dx%d", img.Bounds().Dx(), img.Bounds().Dy(), Size, Size)
	}
	var sum, sum2 float64
	n := float64(Size * Size)
	for y := range Size {
		for x := range Size {
			r, _, _, _ := img.At(x, y).RGBA()
			v := float64(r >> 8)
			sum += v
			sum2 += v * v
		}
	}
	mean := sum / n
	return sum2/n - mean*mean
}

func TestProcessResizesBlursAndStripsMetadata(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, sampleImage()); err != nil {
		t.Fatal(err)
	}
	v, err := Process(buf.Bytes())
	if err != nil {
		t.Fatalf("Process failed: %v", err)
	}

	vSharp := variance(t, v.Sharp)
	v3 := variance(t, v.Lv3)
	v2 := variance(t, v.Lv2)
	v1 := variance(t, v.Lv1)
	if !(vSharp > v3 && v3 > v2 && v2 > v1) {
		t.Fatalf("expected decreasing variance sharp > lv3 > lv2 > lv1, got %.1f > %.1f > %.1f > %.1f", vSharp, v3, v2, v1)
	}
	if bytes.Contains(v.Sharp, []byte("Exif")) {
		t.Fatalf("output should not carry EXIF")
	}
}

func TestProcessRejectsInvalidAndTooLarge(t *testing.T) {
	if _, err := Process([]byte("not an image")); err != ErrInvalid {
		t.Fatalf("garbage got %v", err)
	}
	if _, err := Process(make([]byte, MaxBytes+1)); err != ErrTooLarge {
		t.Fatalf("oversized got %v", err)
	}
}
