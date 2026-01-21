package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	screenWidth  = 800
	screenHeight = 600

	frameOX     = 0
	frameOY     = 32
	frameWidth  = 32
	frameHeight = 32
	frameCount  = 8
)

type Game struct{}

func (g *Game) Update() error {
	updateForcesAndBodies(forces, bodies, dt)
	forces = make([]Vector, len(bodies))
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {

	for i := 0; i < len(bodies); i++ {
		vector.FillCircle(screen, float32(bodies[i].Position.X+screenWidth/2), float32(bodies[i].Position.Y+screenHeight/2), float32(math.Sqrt(bodies[i].Mass)), color.White, true)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}
