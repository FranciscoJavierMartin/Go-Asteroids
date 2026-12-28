package goasteroids

import (
	"go-asteroid/assets"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

const exhaustSpawnOffset = -50.0

type Exhaust struct {
	position Vector
	rotation float64
	sprite   *ebiten.Image
}

func NewExhaust(pos Vector, rotation float64) *Exhaust {
	sprite := assets.ExhaustSprite

	halfW, halfH := GetHalfBounds(sprite.Bounds())

	pos.X -= halfW
	pos.Y -= halfH

	return &Exhaust{
		position: pos,
		rotation: rotation,
		sprite:   sprite,
	}
}

func (e *Exhaust) Draw(screen *ebiten.Image) {
	halfW, halfH := GetHalfBounds(e.sprite.Bounds())

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-halfW, -halfH)
	op.GeoM.Rotate(e.rotation)
	op.GeoM.Translate(halfW, halfH)
	op.GeoM.Translate(e.position.X, e.position.Y)

	screen.DrawImage(e.sprite, op)
}

func (e *Exhaust) Update() {
	speed := maxAcceleration / float64(ebiten.TPS())
	e.position.X += math.Sin(e.rotation) * speed
	e.position.Y += math.Cos(e.rotation) * speed
}
