package main

type Body struct {
	Mass     float64
	Position Vector
	Velocity Vector
}

// Returns the force applied on b1 by b2 as a 2d vector
func (b1 Body) GravitationalForce(b2 Body) Vector {
	distance := b2.Position.Subtract(b1.Position)
	distanceNorm := distance.Normalize()
	r := distance.Magnitude()

	// Guard for touching entities
	if r < 0.0001 {
		return Vector{0, 0}
	}

	return distanceNorm.Scale(G * ((b1.Mass * b2.Mass) / (r * r)))
}

func (b Body) Accelerate(force Vector) Vector {
	return force.Scale(1.0 / b.Mass)
}
