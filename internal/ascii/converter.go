package ascii

import (
	"net/http"
	"log"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	_ "golang.org/x/image/draw"
	"image/color"
)

func Converter(img image.Image) [][]string {
	height := img.Bounds().Dy()
	width := img.Bounds().Dx()

	brightness := make([][]float64, height)
	for i := range brightness {
		brightness[i] = make([]float64, width)
	}

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			pixelColor := img.At(x, y) 

			r, g, b, _ := pixelColor.RGBA()

			brightness[y][x] = (0.299*float64(r) + 0.587*float64(g) + 0.114*float64(b)) / 655.35
		}
	}

	result := make([][]string, height)
	for i := range result {
		result[i] = make([]string, width)
	}

	for y := range brightness {
		for x := range brightness[y] {
			result[y][x] = GetCharForBrightness(brightness[y][x])
		}
	}
	return result
}

func GetImage(FileURL string) (image.Image, error) {
	resp, err := http.Get(FileURL)
	if err != nil {
		log.Println("ошибка скачивания изображения:", err)
		return nil, err
	}
	defer resp.Body.Close()

	img, _, err := image.Decode(resp.Body) //
	/*
	 img - image.Image
	 format - png, jpeg и т.д.
	 err - ошибка
	 */

	return img, err
}

func Resize(img image.Image, targetWidth int) image.Image {
	bounds := img.Bounds()
	w := bounds.Dx()
	h := bounds.Dy()

	if w == 0 || h == 0 || targetWidth <= 0 {
		return img
	}

	// Вычисляем шаг окна (stride) по X и по Y (с учётом коэффициента шрифта 0.55)
	stepX := float64(w) / float64(targetWidth)
	stepY := stepX / 0.55

	targetHeight := int(float64(h) / stepY)
	if targetHeight < 1 {
		targetHeight = 1
	}

	dst := image.NewRGBA(image.Rect(0, 0, targetWidth, targetHeight))

	for row := 0; row < targetHeight; row++ {
		yStart := int(float64(row) * stepY)
		yEnd := int(float64(row+1) * stepY)
		if yEnd > h {
			yEnd = h
		}
		if yEnd <= yStart {
			yEnd = yStart + 1
		}

		for col := 0; col < targetWidth; col++ {
			xStart := int(float64(col) * stepX)
			xEnd := int(float64(col+1) * stepX)
			if xEnd > w {
				xEnd = w
			}
			if xEnd <= xStart {
				xEnd = xStart + 1
			}

			var sumR, sumG, sumB, sumA uint64
			var count uint64

			// Собираем все пиксели внутри окна (ядра пулинга)
			for y := yStart; y < yEnd; y++ {
				for x := xStart; x < xEnd; x++ {
					r, g, b, a := img.At(bounds.Min.X+x, bounds.Min.Y+y).RGBA()
					sumR += uint64(r)
					sumG += uint64(g)
					sumB += uint64(b)
					sumA += uint64(a)
					count++
				}
			}

			// Усредняем и переводим из 16-битного цвета Go (0..65535) в 8-битный (0..255)
			dst.SetRGBA(col, row, color.RGBA{
				R: uint8((sumR / count) >> 8),
				G: uint8((sumG / count) >> 8),
				B: uint8((sumB / count) >> 8),
				A: uint8((sumA / count) >> 8),
			})
		}
	}

	return dst
}


func GetCharForBrightness(brightness float64) string { // 0 - черный, 100 - белый
	switch {
	case brightness > 93:
		return "@"
	case brightness > 86:
		return "#"
	case brightness > 79:
		return "%"
	case brightness > 72:
		return "8"
	case brightness > 65:
		return "0"
	case brightness > 58:
		return "O"
	case brightness > 50:
		return "o"
	case brightness > 42:
		return "+"
	case brightness > 34:
		return "="
	case brightness > 26:
		return "*"
	case brightness > 18:
		return ":"
	case brightness > 11:
		return "-"
	case brightness > 5:
		return "."
	default:
		return " "
	}
}
