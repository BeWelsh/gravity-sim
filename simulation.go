package main

import (
	"fmt"
)

var bodies = []Body{
	{Mass: 100, Position: Vector{0, 0}, Velocity: Vector{0, 0}},
	{Mass: 2, Position: Vector{10, 100}, Velocity: Vector{0, 0}},
	{Mass: 3, Position: Vector{100, 280}, Velocity: Vector{10, 0}},
}
var forces = make([]Vector, len(bodies))

func simulateLoop() {
	const simLength = 10.0
	// run time steps
	for elapsed := 0.0; elapsed < simLength; elapsed += dt {
		updateForcesAndBodies(forces, bodies, dt)
		//render
		for i, b := range bodies {
			fmt.Printf("Body %d: (%.2f, %.2f)\n", i, b.Position.X, b.Position.Y)
		}

		forces = make([]Vector, len(bodies))
	}
}

func updateForcesAndBodies(forces []Vector, bodies []Body, dt float64) {
	for i := 0; i < len(bodies); i++ {
		for j := i + 1; j < len(bodies); j++ {
			// Grav force of bodies[j] on bodies[i]
			var f Vector = bodies[i].GravitationalForce(bodies[j])
			forces[i] = forces[i].Add(f)

			// Force of bodies[i] on bodies[j] is the negation
			forces[j] = forces[j].Add(f.Scale(-1))
		}

		// By the time we reach this point, all forces concerning bodies[i] have been counted for
		bodies[i].UpdateBodyKinematics(forces[i], dt)
	}
}

func totalMomentum(bodies []Body) Vector {
	momentum := Vector{}

	for i := range bodies {
		momentum = momentum.Add(bodies[i].Momentum())
	}

	return momentum
}
