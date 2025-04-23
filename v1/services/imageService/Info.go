package imageservice

import (
	"image"
	"image/color"
	"image/draw"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

type Info struct {
	w int
	h int
	image.Rectangle
	face   font.Face
	canvas *image.RGBA
}

func NewInfo(w, h int) *Info {

	ttfFont, _ := opentype.Parse(fontData)

	ratingX := int(float32(w) * RatingWithRatio)
	// ratingY := int(float32(h) * RatingHeightRatio)
	f, _ := opentype.NewFace(ttfFont, &opentype.FaceOptions{
		Size:    30,
		DPI:     72.0,
		Hinting: font.HintingFull,
	})

	return &Info{
		w:         w,
		h:         h,
		Rectangle: image.Rect(ratingX, 0, w, h),
		face:      f,
		canvas:    image.NewRGBA(image.Rect(0, 0, w, h)),
	}
}

func (i *Info) Color(R, G, B, A int) {
	col := color.RGBA{
		R: uint8(R),
		G: uint8(G),
		B: uint8(B),
		A: uint8(A),
	}
	draw.Draw(i.canvas, i.Rectangle, &image.Uniform{col}, image.Point{}, draw.Src)
}

func (i *Info) text(text string /* fontSize float64,  */, c color.Color, x, y int) fixed.Int26_6 {

	drawer := &font.Drawer{
		Dst:  i.canvas,
		Src:  image.NewUniform(c),
		Face: i.face,
		Dot:  fixed.Point26_6{X: fixed.I(x), Y: fixed.I(y)},
	}

	drawer.DrawString(text)

	return font.MeasureString(i.face, text)
}
