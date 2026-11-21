package qr

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	_ "image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"

	qrcode "github.com/skip2/go-qrcode"
)

func DecodeDataURL(raw string) ([]byte, error) {
	trimmed := strings.TrimSpace(raw)
	if idx := strings.Index(trimmed, "base64,"); idx >= 0 {
		trimmed = trimmed[idx+len("base64,"):]
	}
	return base64.StdEncoding.DecodeString(trimmed)
}

func SavePNG(path string, pngBytes []byte) error {
	dir := filepath.Dir(path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return os.WriteFile(path, pngBytes, 0o600)
}

func EncodeTextPNG(content string, size int) ([]byte, error) {
	if size <= 0 {
		size = 256
	}
	return qrcode.Encode(content, qrcode.Medium, size)
}

func RenderTextTerminal(w io.Writer, content string) error {
	q, err := qrcode.New(content, qrcode.Low)
	if err != nil {
		return err
	}
	_, err = io.WriteString(w, q.ToSmallString(false))
	return err
}

func RenderPNGTerminal(w io.Writer, imgBytes []byte) error {
	img, _, err := image.Decode(bytes.NewReader(imgBytes))
	if err != nil {
		return err
	}
	grid := extractQRModules(img)
	if len(grid) == 0 {
		return nil
	}
	var b strings.Builder
	b.WriteByte('\n')
	rows := len(grid)
	cols := len(grid[0])
	for y := 0; y < rows; y += 2 {
		b.WriteString("  ")
		for x := 0; x < cols; x++ {
			topDark := grid[y][x]
			botDark := false
			if y+1 < rows {
				botDark = grid[y+1][x]
			}
			switch {
			case topDark && botDark:
				b.WriteRune(' ')
			case topDark && !botDark:
				b.WriteRune('▄')
			case !topDark && botDark:
				b.WriteRune('▀')
			default:
				b.WriteRune('█')
			}
		}
		b.WriteByte('\n')
	}
	b.WriteByte('\n')
	_, err = io.WriteString(w, b.String())
	return err
}

func isDark(c color.Color) bool {
	r, g, b, a := c.RGBA()
	if a < 0x8000 {
		return false
	}
	lum := (299*r + 587*g + 114*b) / 1000
	return lum < 0x8000
}

func extractQRModules(img image.Image) [][]bool {
	bounds := img.Bounds()
	w := bounds.Dx()
	h := bounds.Dy()
	if w == 0 || h == 0 {
		return nil
	}
	minX, minY, maxX, maxY := w, h, -1, -1
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if isDark(img.At(bounds.Min.X+x, bounds.Min.Y+y)) {
				if x < minX {
					minX = x
				}
				if y < minY {
					minY = y
				}
				if x > maxX {
					maxX = x
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	if maxX < minX || maxY < minY {
		return nil
	}
	boxW := maxX - minX + 1
	runLen := 0
	scanY := minY
	for x := minX; x <= maxX; x++ {
		if isDark(img.At(bounds.Min.X+x, bounds.Min.Y+scanY)) {
			runLen++
		} else if runLen > 0 {
			break
		}
	}
	modulePx := 1
	if runLen >= 7 {
		modulePx = int(float64(runLen)/7.0 + 0.5)
		if modulePx < 1 {
			modulePx = 1
		}
	}
	modules := int(float64(boxW)/float64(modulePx) + 0.5)
	if modules < 21 || modules > 177 {
		modules = 41
	}
	step := float64(boxW) / float64(modules)
	quiet := 2
	total := modules + quiet*2
	grid := make([][]bool, total)
	for i := range grid {
		grid[i] = make([]bool, total)
	}
	for my := 0; my < modules; my++ {
		py := bounds.Min.Y + minY + int((float64(my)+0.5)*step)
		if py >= bounds.Max.Y {
			py = bounds.Max.Y - 1
		}
		for mx := 0; mx < modules; mx++ {
			px := bounds.Min.X + minX + int((float64(mx)+0.5)*step)
			if px >= bounds.Max.X {
				px = bounds.Max.X - 1
			}
			grid[my+quiet][mx+quiet] = isDark(img.At(px, py))
		}
	}
	return grid
}

func NormalizePNG(imgBytes []byte) ([]byte, error) {
	img, format, err := image.Decode(bytes.NewReader(imgBytes))
	if err != nil {
		return imgBytes, err
	}
	if format == "png" {
		return imgBytes, nil
	}
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
