package main

type Body struct {
	Mass     float64
	Position Vector
	Velocity Vector
}

func (b1 Body) Equals(b2 Body) bool {
	return b1.Mass == b2.Mass &&
		b1.Position.NearlyEquals(b2.Position, epsilon) &&
		b1.Velocity.NearlyEquals(b2.Velocity, epsilon)
}

// Returns the force applied on b1 by b2 as a 2d vector
func (b1 Body) GravitationalForce(b2 Body) Vector {
	distance := b2.Position.Subtract(b1.Position)
	distanceNorm := distance.Normalize()
	r := distance.Magnitude()
	softening := 1.0

	// Guard for touching entities
	if r < 0.0001 {
		return Vector{0, 0}
	}

	return distanceNorm.Scale(G * ((b1.Mass * b2.Mass) / (r*r + softening*softening)))
}

// Update position and velocity of a body from net force
func (b *Body) UpdateBodyKinematics(force Vector, dt float64) {
	acc := force.Scale(1.0 / b.Mass)

	// x = x0 + vi*t + (1/2)at^2
	var deltaPos = b.Velocity.Scale(dt).Add(acc.Scale(0.5 * dt * dt))
	b.Position = b.Position.Add(deltaPos)

	// Vf = Vi + at
	b.Velocity = b.Velocity.Add(acc.Scale(dt))
}

// Momentum calculation for internal testing
func (b Body) Momentum() Vector {
	return b.Velocity.Scale(b.Mass)
}
