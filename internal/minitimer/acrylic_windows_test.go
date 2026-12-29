//go:build windows

package minitimer

import (
	"fmt"
	"image/color"
	"testing"

	"tuick-tack/internal/tui/canvas"
)

func TestAcrylicFramePixels(t *testing.T) {
	for _, dpi := range []int{96, 120, 144} {
		t.Run(fmt.Sprint(dpi), func(t *testing.T) {
			layout := layoutForCells(CellForDPI(dpi), Cols, 2)
			grid := canvas.New(Cols, Rows)
			grid.Set(0, 0, ' ', canvas.Bg(color.RGBA{A: 255}))
			grid.Set(1, 0, ' ', canvas.Full(color.RGBA{R: 220, A: 255}, color.RGBA{B: 255, A: 255}))
			pixels := make([]uint32, layout.Width*layout.Height)
			const border = 0xff112233
			drawAcrylicPixels(pixels, layout, grid, border)

			rgn := acrylicWindowRegion(layout)
			if rgn == 0 {
				t.Fatal("could not create the rounded region")
			}
			defer procDeleteObject.Call(rgn)
			inRegion := gdi32.NewProc("PtInRegion")
			for y := 0; y < layout.Height; y++ {
				for _, x := range []int{0, 1, 2, layout.Width - 3, layout.Width - 2, layout.Width - 1} {
					inside, _, _ := inRegion.Call(rgn, uintptr(x), uintptr(y))
					if inside == 0 && pixels[y*layout.Width+x] != 0 {
						t.Errorf("painted outside rounded region at (%d, %d)", x, y)
					}
				}
			}
			samples := []struct {
				x, y int
				want uint32
			}{
				{0, 0, 0},
				{layout.Width - 1, layout.Height - 1, 0},
				{layout.Width / 2, 0, border},
				{0, layout.Height / 2, border},
				{layout.ContentX(), layout.ContentY(), 0xff000000},
				{layout.ContentX() + layout.Cell, layout.ContentY(), 0xffdc0000},
				{layout.ContentX() + 2*layout.Cell, layout.ContentY(), 0},
			}
			for _, sample := range samples {
				if got := pixels[sample.y*layout.Width+sample.x]; got != sample.want {
					t.Errorf("pixel (%d, %d) = %#08x, want %#08x", sample.x, sample.y, got, sample.want)
				}
			}
		})
	}
}
