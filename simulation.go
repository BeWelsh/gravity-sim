package main

var bodies = []Body{
	{Mass: 1, Position: Vector{0, 0}, Velocity: Vector{0, 0}},
	{Mass: 2, Position: Vector{0, 1}, Velocity: Vector{0, 1}},
	{Mass: 3, Position: Vector{1, 0}, Velocity: Vector{1, 0}},
}
var forces = make([]Vector, len(bodies))

var elapsed = 0.0

func simulateLoop() {
	// run time steps
	for elapsed < 100 {
		updateForcesAndBodies(forces, bodies, dt)
		//render
		forces = make([]Vector, len(bodies))
		elapsed += dt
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
