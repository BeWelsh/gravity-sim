package main

import (
	"math"
	"math/rand/v2"
)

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

// AI- Generated function used to create a system of 1k bodies in a disk-like formation
func GenerateBodies() []Body {
	bodies := make([]Body, 1000)

	// Central massive body
	bodies[0] = Body{
		Mass:     100000,
		Position: Vector{0, 0},
		Velocity: Vector{0, 0},
	}

	// Generate remaining 999 bodies in a disk with orbital velocities
	for i := 1; i < 1000; i++ {
		// Random angle
		angle := rand.Float64() * 2 * math.Pi

		// Distance from center: biased toward inner region for denser core
		// Range roughly 50 to 800
		dist := 50 + math.Pow(rand.Float64(), 0.5)*750

		// Position
		x := dist * math.Cos(angle)
		y := dist * math.Sin(angle)

		// Orbital velocity for roughly circular orbit: v = sqrt(GM/r)
		// Add some randomness for eccentricity
		orbitalSpeed := math.Sqrt(G*100000/dist) * (0.8 + rand.Float64()*0.4)

		// Velocity perpendicular to radius (tangential)
		vx := -orbitalSpeed * math.Sin(angle)
		vy := orbitalSpeed * math.Cos(angle)

		// Mass: mostly small, occasional medium
		mass := 1.0 + rand.Float64()*9
		if rand.Float64() < 0.05 {
			mass = 10 + rand.Float64()*40
		}

		bodies[i] = Body{
			Mass:     mass,
			Position: Vector{x, y},
			Velocity: Vector{vx, vy},
		}
	}

	return bodies
}
