package main

// same directory = same package

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	G        = 9.8 // Acceleration of gravity
	dt       = .016
	epsilon  = 1e-6
	minWidth = 1.0 // minimum width of a quadtree node
	theta    = 0.5 // s/d for barnes-hut
)

var bodies = GenerateBodies()

func main() {
	ebiten.SetWindowSize(800, 600)
	ebiten.SetWindowTitle("Gravitational Bodies")
	if err := ebiten.RunGame(NewGame()); err != nil {
		log.Fatal(err)
	}
}
