package assets

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	_ "image/png"
	"io/fs"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio/vorbis"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

//go:embed *
var assets embed.FS

// Fonts
var TitleFont = mustLoadFontFont("fonts/title.ttf")
var ScoreFont = mustLoadFontFont("fonts/score.ttf")
var LevelFont = mustLoadFontFont("fonts/score.ttf")

// Sprites
var PlayerSprite = mustLoadImage("images/player.png")
var MeteorSprites = mustLoadImages("images/meteors/*.png")
var MeteorSpritesSmall = mustLoadImages("images/meteors-small/*.png")
var LaserSprite = mustLoadImage("images/laser.png")
var ExplosionSprite = mustLoadImage("images/explosion.png")
var ExplosionSmallSprite = mustLoadImage("images/explosion-small.png")
var Explosion = createExplosion()
var ExhaustSprite = mustLoadImage("images/fire.png")
var LifeIndicator = mustLoadImage("images/life-indicator.png")
var ShieldSprite = mustLoadImage("images/shield.png")
var ShieldIndicator = mustLoadImage("images/shield-indicator.png")
var HyperspaceIndicator = mustLoadImage("images/hyperspace.png")
var AlienSprites = mustLoadImages("images/aliens/*.png")
var AlienLaserSprite = mustLoadImage("images/red-laser.png")

// Audio
var ThrustSound = mustLoadOggVorbis("audio/thrust.ogg")
var LaserOneSound = mustLoadOggVorbis("audio/fire.ogg")
var LaserTwoSound = mustLoadOggVorbis("audio/fire.ogg")
var LaserThreeSound = mustLoadOggVorbis("audio/fire.ogg")
var ExplosionSound = mustLoadOggVorbis("audio/explosion.ogg")
var BeatOneSound = mustLoadOggVorbis("audio/beat1.ogg")
var BeatTwoSound = mustLoadOggVorbis("audio/beat2.ogg")
var ShieldSound = mustLoadOggVorbis("audio/shield.ogg")
var AlienSound = mustLoadOggVorbis("audio/alien-sound.ogg")
var AlienLaserSound = mustLoadOggVorbis("audio/alien-laser.ogg")

func mustLoadOggVorbis(name string) *vorbis.Stream {
	f, err := assets.ReadFile(name)

	if err != nil {
		panic(err)
	}

	stream, err := vorbis.DecodeWithoutResampling(bytes.NewReader(f))

	if err != nil {
		panic(err)
	}

	return stream
}

func createExplosion() []*ebiten.Image {
	var frames []*ebiten.Image

	for i := 0; i <= 11; i++ {
		frame := mustLoadImage(fmt.Sprintf("images/explosion/%d.png", i+1))
		frames = append(frames, frame)
	}

	return frames
}

func mustLoadImages(path string) []*ebiten.Image {
	matches, err := fs.Glob(assets, path)

	if err != nil {
		panic(err)
	}

	images := make([]*ebiten.Image, len(matches))

	for i, match := range matches {
		images[i] = mustLoadImage(match)
	}

	return images
}

func mustLoadFontFont(name string) *text.GoTextFaceSource {
	f, err := assets.ReadFile(name)

	if err != nil {
		panic(err)
	}

	r := bytes.NewReader(f)

	ts, err := text.NewGoTextFaceSource(r)

	if err != nil {
		panic(err)
	}

	return ts
}

func mustLoadImage(name string) *ebiten.Image {
	f, err := assets.Open(name)

	if err != nil {
		panic(err)
	}

	defer f.Close()

	img, _, err := image.Decode(f)

	if err != nil {
		panic(err)
	}

	return ebiten.NewImageFromImage(img)

}
