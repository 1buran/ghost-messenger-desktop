package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"strconv"
)

const badgeRadius = 8

var (
	badgeRed   = color.RGBA{R: 0xdc, G: 0x26, B: 0x26, A: 0xff}
	badgeWhite = color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
)

// badgeDigits is a 3x5 bitmap font for the tray counter.
var badgeDigits = map[byte][5]string{
	'0': {"111", "101", "101", "101", "111"},
	'1': {"010", "110", "010", "010", "111"},
	'2': {"111", "001", "111", "100", "111"},
	'3': {"111", "001", "111", "001", "111"},
	'4': {"101", "101", "111", "001", "001"},
	'5': {"111", "100", "111", "001", "111"},
	'6': {"111", "100", "111", "101", "111"},
	'7': {"111", "001", "010", "010", "010"},
	'8': {"111", "101", "111", "101", "111"},
	'9': {"111", "101", "111", "001", "111"},
	'+': {"000", "010", "111", "010", "000"},
}

// badgeIcon returns the tray icon with an unread counter overlaid in the
// top-right corner. Counts above 99 show 99+.
func badgeIcon(base []byte, count int) ([]byte, error) {
	src, err := png.Decode(bytes.NewReader(base))
	if err != nil {
		return nil, fmt.Errorf("failed to decode tray icon: %w", err)
	}
	bounds := src.Bounds()
	img := image.NewRGBA(bounds)
	draw.Draw(img, bounds, src, bounds.Min, draw.Src)
	if count <= 0 {
		return encodePNG(img)
	}

	label := strconv.Itoa(count)
	if count > 99 {
		label = "99+"
	}
	cx := bounds.Max.X - badgeRadius - 1
	cy := bounds.Min.Y + badgeRadius + 1
	for y := cy - badgeRadius; y <= cy+badgeRadius; y++ {
		for x := cx - badgeRadius; x <= cx+badgeRadius; x++ {
			dx, dy := x-cx, y-cy
			if dx*dx+dy*dy <= badgeRadius*badgeRadius {
				img.SetRGBA(x, y, badgeRed)
			}
		}
	}

	scale := 2
	if len(label) > 2 {
		scale = 1
	}
	glyphW := 3 * scale
	glyphH := 5 * scale
	width := len(label)*glyphW + (len(label) - 1)
	startX := cx - width/2
	startY := cy - glyphH/2
	for i := range len(label) {
		glyph, ok := badgeDigits[label[i]]
		if !ok {
			continue
		}
		ox := startX + i*(glyphW+1)
		for row := range 5 {
			for col := range 3 {
				if glyph[row][col] != '1' {
					continue
				}
				for sy := range scale {
					for sx := range scale {
						x := ox + col*scale + sx
						y := startY + row*scale + sy
						dx, dy := x-cx, y-cy
						if dx*dx+dy*dy <= badgeRadius*badgeRadius {
							img.SetRGBA(x, y, badgeWhite)
						}
					}
				}
			}
		}
	}
	return encodePNG(img)
}

func encodePNG(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, fmt.Errorf("failed to encode tray icon: %w", err)
	}
	return buf.Bytes(), nil
}
