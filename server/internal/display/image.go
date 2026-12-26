package display

import (
	"image"
	"image/color"

	"golang.org/x/image/draw"
)

// ContainFit scales src to fit entirely inside width x height, centred on a
// board-dark canvas. Unlike a cover crop, no part of the source image is
// lost: off-aspect sources letterbox instead.
func ContainFit(src image.Image, width, height int) image.Image {
	if src == nil {
		return nil
	}

	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(
		dst,
		dst.Bounds(),
		image.NewUniform(color.RGBA{R: 13, G: 15, B: 20, A: 255}),
		image.Point{},
		draw.Src,
	)

	srcBounds := src.Bounds()
	srcW := srcBounds.Dx()
	srcH := srcBounds.Dy()

	if srcW <= 0 || srcH <= 0 {
		return dst
	}

	scale := float64(width) / float64(srcW)
	if float64(height)/float64(srcH) < scale {
		scale = float64(height) / float64(srcH)
	}

	dstW := int(float64(srcW)*scale + 0.5)
	dstH := int(float64(srcH)*scale + 0.5)

	if dstW < 1 {
		dstW = 1
	}
	if dstH < 1 {
		dstH = 1
	}

	dstRect := image.Rect(
		(width-dstW)/2,
		(height-dstH)/2,
		(width-dstW)/2+dstW,
		(height-dstH)/2+dstH,
	)

	draw.ApproxBiLinear.Scale(dst, dstRect, src, srcBounds, draw.Over, nil)

	return dst
}
