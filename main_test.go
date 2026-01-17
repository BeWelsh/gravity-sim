package main

import "testing"
import "math"

var (
	v1 = Vector{3, 4}
	v2 = Vector{1, 2}
)

func TestVectorAdd(t *testing.T) {
	result := v1.Add(v2)

	if result.X != 4 || result.Y != 6 {
		t.Errorf("Add failed: got %v, want {4, 6}", result)
	}
}

func TestVectorSubtract(t *testing.T) {
	result := v1.Subtract(v2)

	if result.X != 2 || result.Y != 2 {
		t.Errorf("Subtract failed: got %v, want {2, 2}", result)
	}
}

func TestVectorScale(t *testing.T) {
	result := v1.Scale(9)

	if result.X != 27 || result.Y != 36 {
		t.Errorf("Scale failed: got %v, want {27, 36}", result)
	}
}

func TestVectorMagnitude(t *testing.T) {
	result := v1.Magnitude()

	if result != 5 {
		t.Errorf("Magnitude failed: got %v, want 5", result)
	}
}

func TestVectorNormalize(t *testing.T) {
	result := v1.Normalize()

	if result.X != 3.0/5.0 || result.Y != 4.0/5.0 {
		t.Errorf("Normalize failed: got %v, want {.6, .8}", result)
	}
}

// BODIES TEST
var (
	b1    = Body{Mass: 10, Position: Vector{0, 0}, Velocity: Vector{0, 0}}
	b2    = Body{Mass: 5, Position: Vector{3, 4}, Velocity: Vector{0, 0}}
	force = Vector{2, 5}
)

func TestGravitationalForceCalc(t *testing.T) {
	result := b1.GravitationalForce(b2)

	if math.Round(result.X*100)/100 != 11.76 || math.Round(result.Y*100)/100 != 15.68 {
		t.Errorf("Gravitational Force failed: got %v, want {11.76, 15.68}", result)
	}
}

func TestAccelerationCalc(t *testing.T) {
	result := b1.Accelerate(force)

	if math.Round(result.X*100)/100 != .2 || math.Round(result.Y*100)/100 != .5 {
		t.Errorf("Acceleration failed: got %v, want {0.2, 0.5}", result)
	}
}
