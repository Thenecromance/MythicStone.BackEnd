package imageservice

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"os"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

var (
	fontData []byte
)

func init() {
	fontData, _ = os.ReadFile("./font/msyh.ttf") // 微软雅黑字体

}

type Rating struct {
	width           int // whole frame width
	height          int // whole frame height
	image.Rectangle     // for background useage

	face   font.Face
	canvas *image.RGBA
}

func NewRating(w, h int) *Rating {

	ttfFont, _ := opentype.Parse(fontData)

	f, _ := opentype.NewFace(ttfFont, &opentype.FaceOptions{
		Size:    27,
		DPI:     72.0,
		Hinting: font.HintingFull,
	})

	ratingX := int(float32(w) * RatingWithRatio)
	ratingY := int(float32(h) * RatingHeightRatio)
	return &Rating{
		width:     w,
		height:    h,
		face:      f,
		Rectangle: image.Rect(0, 0, ratingX, ratingY),
		canvas:    image.NewRGBA(image.Rect(0, 0, w, h)),
	}

}

func (r *Rating) Color(R, G, B, A int, x, y int) {
	col := color.RGBA{
		R: uint8(R),
		G: uint8(G),
		B: uint8(B),
		A: uint8(A),
	}

	draw.Draw(r.canvas, r.Rectangle, &image.Uniform{col}, image.Point{}, draw.Src)
}

// 绘制文字到指定位置
func (r *Rating) text(text string /* fontSize float64,  */, c color.Color, x, y int) fixed.Int26_6 {

	drawer := &font.Drawer{
		Dst:  r.canvas,
		Src:  image.NewUniform(c),
		Face: r.face,
		Dot:  fixed.Point26_6{X: fixed.I(x), Y: fixed.I(y)},
	}

	drawer.DrawString(text)

	return font.MeasureString(r.face, text)
}

func (r *Rating) KeyValue(key string, keyColor color.RGBA, value string, valueColor color.Color, x, y int) {

	keyLength := font.MeasureString(r.face, key).Round()

	r.text(key, keyColor, x, y)
	r.text(value, valueColor, 35+keyLength, y)
}

func (r *Rating) drawRating(current, best float64) {
	// Draw the rating bar

	r.Color(150, 150, 150, 255, r.height, r.width)
	// Draw the rating text

	top := r.height/2 - 10

	curText := fmt.Sprintf("%.2f", current)
	r.KeyValue("角色分数：", color.RGBA{255, 255, 255, 255}, curText, color.RGBA{255, 255, 0, 255}, 10, top)

	space := 50
	bestText := fmt.Sprintf("%.2f", best)
	r.KeyValue("最佳分数：", color.RGBA{255, 255, 255, 255}, bestText, color.RGBA{255, 255, 0, 255}, 10, top+space)

}
