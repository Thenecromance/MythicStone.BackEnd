package imageservice

import (
	"image"
	"image/draw"
	"image/png"
	"os"
)

func mergeImages(img1, img2 image.Image) image.Image {

	bounds := img1.Bounds()
	canvas := image.NewRGBA(bounds)
	draw.Draw(canvas, bounds, img1, image.Point{}, draw.Src)
	draw.Draw(canvas, bounds, img2, image.Point{}, draw.Over)
	return canvas
}
func CreatePlayerImage(name, realm string, height, width int) {

	r := NewRating(width, height)
	r.drawRating(2210.0, 2559.64722)

	info := NewInfo(width, height)
	info.Color(255, 255, 255, 255)

	output, _ := os.Create("output.png")
	canvas := mergeImages(r.canvas, info.canvas)
	png.Encode(output, canvas)
}
