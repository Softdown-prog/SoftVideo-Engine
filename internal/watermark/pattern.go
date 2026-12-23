// Package watermark implements the versioned SoftVideo spatial signature.
package watermark

import (
	"crypto/hmac"
	"crypto/sha256"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
)

const (
	Version      = "softvideo-spatial-v1"
	Grid         = 32
	MinDimension = 64
	Alpha        = 255
	KeyEnv       = "SOFTVIDEO_WATERMARK_KEY"
)

func sign(x, y int, key string) int {
	h := hmac.New(sha256.New, []byte(key))
	fmt.Fprintf(h, "%s/%d/%d", Version, x/2, y/2)
	s := 1
	if h.Sum(nil)[0]&1 == 0 {
		s = -1
	}
	if (x+y)%2 != 0 {
		s = -s
	}
	return s
}

// WriteMask writes a full-frame, balanced grayscale pattern. No personal
// data or key is included in the media. Coordinates are normalized to the frame.
func WriteMask(path string, width, height int, key string) error {
	if width < MinDimension || height < MinDimension {
		return fmt.Errorf("dimensions below %d", MinDimension)
	}
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	var pattern [Grid][Grid]uint8
	for y := 0; y < Grid; y++ {
		for x := 0; x < Grid; x++ {
			if sign(x, y, key) > 0 {
				pattern[y][x] = 255
			}
		}
	}
	for y := 0; y < height; y++ {
		gy := y * Grid / height
		for x := 0; x < width; x++ {
			gx := x * Grid / width
			v := pattern[gy][gx]
			img.SetNRGBA(x, y, color.NRGBA{R: v, G: v, B: v, A: Alpha})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	err = png.Encode(f, img)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	return closeErr
}
