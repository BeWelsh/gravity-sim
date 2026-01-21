package main

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Game struct{}

func (g *Game) Update() error {
	updateForcesAndBodies(forces, bodies, dt)
	forces = make([]Vector, len(bodies))
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {

	for i := 0; i < len(bodies); i++ {
		vector.FillCircle(screen, float32(bodies[i].Position.X), float32(bodies[i].Position.X), float32(bodies[i].Mass*10), color.Opaque, true)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return 1800, 1600
}
