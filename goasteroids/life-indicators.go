package goasteroids

import (
	"go-asteroid/assets"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/colorm"
)

type LifeIndicator struct {
	position Vector
	rotation float64
	sprite   *ebiten.Image
}

func NewLifeIndicator(pos Vector) *LifeIndicator {
	sprite := assets.LifeIndicator

	return &LifeIndicator{
		position: pos,
		sprite:   sprite,
	}
}

func (l *LifeIndicator) Update() {

}

func (l *LifeIndicator) Draw(screen *ebiten.Image) {
	halfW, halfH := GetHalfBounds(l.sprite.Bounds())

	op := &colorm.DrawImageOptions{}
	op.GeoM.Translate(halfW, halfH)
	cm := colorm.ColorM{}
	cm.Scale(1.0, 1.0, 1.0, 0.2)

	op.GeoM.Translate(l.position.X, l.position.Y)

	colorm.DrawImage(screen, l.sprite, cm, op)
}
