package main

// same directory = same package

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	G        = 6000 // Acceleration of gravity
	dt       = .016
	epsilon  = 1e-6
	minWidth = 1.0 // minimum width of a quadtree node
	theta    = 0.5 // s/d for barnes-hut
)

var bodies = []Body{
	{Mass: 100, Position: Vector{0, 0}, Velocity: Vector{0, 0}},
	{Mass: 14, Position: Vector{10, 100}, Velocity: Vector{100, 0}},
	{Mass: 64, Position: Vector{100, 280}, Velocity: Vector{20, -10}},
}

func main() {
	ebiten.SetWindowSize(800, 600)
	ebiten.SetWindowTitle("Gravitational Bodies")
	if err := ebiten.RunGame(NewGame()); err != nil {
		log.Fatal(err)
	}
}
