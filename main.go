package main

// same directory = same package

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	G  = 9.8 // Acceleration of gravity
	dt = .016
)

func main() {
	//simulateLoop()
	ebiten.SetWindowSize(800, 600)
	ebiten.SetWindowTitle("Gravitational Bodies")
	if err := ebiten.RunGame(&Game{}); err != nil {
		log.Fatal(err)
	}
}
