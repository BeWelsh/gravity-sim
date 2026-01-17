package main

type Body struct {
	Mass     float64
	Position Vector
	Velocity Vector
}

// Force is represented simply as a vector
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
