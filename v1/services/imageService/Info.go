package imageservice

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

type ColoredText struct {
	text  string
	color color.Color
}

type Info struct {
	w      int
	h      int
	fixedX int
	fixedY int
	image.Rectangle
	face   font.Face
	canvas *image.RGBA
}

func NewInfo(w, h int) *Info {

	ttfFont, _ := opentype.Parse(fontData)

	fixedX := int(float32(w) * RatingWithRatio)
	fixedY := int(float32(h) * RatingHeightRatio)
	f, _ := opentype.NewFace(ttfFont, &opentype.FaceOptions{
		Size:    30,
		DPI:     72.0,
		Hinting: font.HintingFull,
	})

	return &Info{
		w:         w,
		h:         h,
		fixedX:    fixedX,
		fixedY:    fixedY,
		Rectangle: image.Rect(fixedX, 0, w, h),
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
		Dot:  fixed.Point26_6{X: fixed.I(i.fixedX + x), Y: fixed.I(y)},
	}

	drawer.DrawString(text)

	return font.MeasureString(i.face, text)
}

func (i *Info) NameAndRealm(name, realm ColoredText) {
	w := i.text(name.text, name.color, 10, 30)

	width := w.Round() / 2
	i.text(realm.text, realm.color, width, 65)

}
func (i *Info) Class(className, specName string) {
	w := i.text("职业：", color.Black, 10, 110)
	i.text(className, color.Black, w.Round()+15, 110)

	w = i.text("专精：", color.Black, 10, 145)
	i.text(specName, color.Black, w.Round()+15, 145)

}
func (i *Info) EquipMentLevel(lvl float32) {
	// temp hard code
	lvlStr := fmt.Sprintf("%.2f", lvl)

	w := i.text("装等：", color.Black, 10, 180)

	i.text(lvlStr, color.Black, w.Round()+15, 180)

}
