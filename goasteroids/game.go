package goasteroids

import (
	"go-asteroid/assets"
	"image/color"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Game struct {
	sceneManager   *SceneManager
	input          Input
	quitPromptOpen bool
}

type Input struct{}

func (i *Input) Update() {}

func (g *Game) Update() error {
	if g.sceneManager == nil {
		g.sceneManager = &SceneManager{}
		meteors := make(map[int]*Meteor)
		g.sceneManager.GoToScene(&TitleScene{
			meteors: meteors,
			stars:   GenerateStars(numberOfStars),
		})
	}

	// Global quit confirmation, works on every scene. While the modal is open
	// the scene below stays frozen and the dismissing key press is consumed
	// here so it never leaks into the scene.
	justPressed := inpututil.AppendJustPressedKeys(nil)

	if g.quitPromptOpen {
		if len(justPressed) > 0 {
			if slices.Contains(justPressed, ebiten.KeyQ) {
				return ebiten.Termination
			}
			g.quitPromptOpen = false
		}
		return nil
	}

	if slices.Contains(justPressed, ebiten.KeyQ) {
		g.quitPromptOpen = true
		// Thrust is the only looping sound; pause it like the pause modal does.
		// It restarts on its own once the scene resumes updating.
		if gs, ok := g.sceneManager.current.(*GameScene); ok {
			gs.thrustPlayer.Pause()
		}
		return nil
	}

	g.input.Update()

	if err := g.sceneManager.Update(&g.input); err != nil {
		return err
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.sceneManager.Draw(screen)

	if g.quitPromptOpen {
		g.drawQuitModal(screen)
	}
}

// drawQuitModal mirrors the pause modal: dimmed overlay, thin white vector
// border, title font heading, score font prompt.
func (g *Game) drawQuitModal(screen *ebiten.Image) {
	// Dim the frozen scene behind the modal.
	vector.FillRect(screen, 0, 0, ScreenWidth, ScreenHeight, color.RGBA{A: 153}, false)

	const (
		boxWidth  = 420.0
		boxHeight = 180.0
		x         = (ScreenWidth - boxWidth) / 2
		y         = (ScreenHeight - boxHeight) / 2
	)

	drawModalBorder(screen, x, y, boxWidth, boxHeight)

	op := &text.DrawOptions{
		LayoutOptions: text.LayoutOptions{
			PrimaryAlign: text.AlignCenter,
		},
	}
	op.ColorScale.ScaleWithColor(color.White)
	op.GeoM.Translate(ScreenWidth/2, y+50)
	text.Draw(screen, "QUIT GAME?", &text.GoTextFace{
		Source: assets.TitleFont,
		Size:   48,
	}, op)

	for i, line := range []string{"PRESS Q AGAIN TO QUIT", "ANY OTHER KEY TO RESUME"} {
		op = &text.DrawOptions{
			LayoutOptions: text.LayoutOptions{
				PrimaryAlign: text.AlignCenter,
			},
		}
		op.ColorScale.ScaleWithColor(color.White)
		op.GeoM.Translate(ScreenWidth/2, y+115+float64(i)*25)
		text.Draw(screen, line, &text.GoTextFace{
			Source: assets.ScoreFont,
			Size:   16,
		}, op)
	}
}

func (g *Game) Layout(_, _ int) (screenWidth, screenHeight int) {
	return ScreenWidth, ScreenHeight
}
