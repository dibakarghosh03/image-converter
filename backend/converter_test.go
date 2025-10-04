package main

import (
	"bytes"
	"image"
	"image/color"
	_ "image/jpeg"
	"image/png"
	"io"
	"testing"

	"github.com/chai2010/webp"
)

// makeSamplePNG creates a small in-memory PNG for tests.
func makeSamplePNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 10, 10))

	for x := 0; x < 10; x++ {
		for y := 0; y < 10; y++ {
			if (x+y)%2 == 0 {
				img.Set(x, y, color.RGBA{R: 200, G: 50, B: 50, A: 255})
			} else {
				img.Set(x, y, color.RGBA{R: 50, G: 200, B: 50, A: 255})
			}
		}
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode sample png: %v", err)
	}
	return buf.Bytes()
}

// decodeToEnsureNonEmpty ensures output is a valid image (decodable).
func decodeToEnsureNonEmpty(t *testing.T, format string, r io.Reader) {
	t.Helper()

	var err error
	if format == "webp" {
		_, err = webp.Decode(r)
	} else {
		_, _, err = image.Decode(r)
	}

	if err != nil {
		t.Fatalf("decode output (%s) is invalid: %v", format, err)
	}
}

func TestConvert_ToPNGAndJPG(t *testing.T) {
	src := makeSamplePNG(t)
	targets := []string{"png", "jpeg", "webp"}

	for _, tgt := range targets {
		t.Run(tgt, func(t *testing.T) {
			var out bytes.Buffer
			// Convert should be implemented in the next step.
			if err := Convert(bytes.NewReader(src), &out, tgt, QualityHigh); err != nil {
				t.Fatalf("convert to %s failed: %v", tgt, err)
			}
			if out.Len() == 0 {
				t.Fatalf("empty output for %s", tgt)
			}
			decodeToEnsureNonEmpty(t, tgt, bytes.NewReader(out.Bytes()))
		})
	}
}
