package goasteroids

import (
	"image/color"

	"go-asteroid/assets"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// Single source of truth for the control list, shown on the title screen
// and in the pause modal so the two can never drift apart.
var controlLines = []string{
	"ARROWS: ROTATE / THRUST / REVERSE",
	"SPACE: FIRE   S: SHIELD   H: HYPERSPACE",
	"ENTER: PAUSE   Q: QUIT",
}

// drawControls draws the centered control list starting at y, one line every 25px.
func drawControls(screen *ebiten.Image, y float64) {
	for _, line := range controlLines {
		op := &text.DrawOptions{
			LayoutOptions: text.LayoutOptions{
				PrimaryAlign: text.AlignCenter,
			},
		}
		op.ColorScale.ScaleWithColor(color.White)
		op.GeoM.Translate(ScreenWidth/2, y)
		text.Draw(screen, line, &text.GoTextFace{
			Source: assets.ScoreFont,
			Size:   16,
		}, op)
		y += 25
	}
}
