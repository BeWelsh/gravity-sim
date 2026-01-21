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
)

type Game struct {
	bodies     []Body
	forces     []Vector
	trailLayer *ebiten.Image
}

func NewGame() *Game {
	return &Game{
		bodies: bodies,
		forces: make([]Vector, len(bodies)),
	}
}

func (g *Game) Update() error {
	updateForcesAndBodies(g.forces, g.bodies, dt)
	g.forces = make([]Vector, len(bodies))
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	for _, b := range g.bodies {
		vector.FillCircle(screen, float32(b.Position.X+screenWidth/2), float32(b.Position.Y+screenHeight/2), float32(math.Sqrt(b.Mass)), color.White, false)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}
