package main

import (
	"math"
	"testing"
)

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
	b1 = Body{Mass: 10, Position: Vector{0, 0}, Velocity: Vector{0, 0}}
	b2 = Body{Mass: 5, Position: Vector{3, 4}, Velocity: Vector{0, 0}}
	b3 = Body{Mass: 3.3, Position: Vector{3, 4}, Velocity: Vector{1.2, 0}}
)

func TestGravitationalForceCalc(t *testing.T) {
	result := b1.GravitationalForce(b2)

	if math.Round(result.X*100)/100 != 11.76 || math.Round(result.Y*100)/100 != 15.68 {
		t.Errorf("Gravitational Force failed: got %v, want {11.76, 15.68}", result)
	}
}

func TestMomentum(t *testing.T) {
	result := b3.Momentum()

	if math.Round(result.X*100)/100 != 3.96 || math.Round(result.Y*100)/100 != 0 {
		t.Errorf("Momentum check failed: got %v, want {11.76, 15.68}", result)
	}
}

func TestUpdateKinematics(t *testing.T) {
	cases := []struct {
		name    string
		body    Body
		force   Vector
		wantPos Vector
		wantVel Vector
	}{
		{
			name:    "zero force, drifting body",
			body:    Body{Mass: 1, Position: Vector{0, 0}, Velocity: Vector{1, 0}},
			force:   Vector{0, 0},
			wantPos: Vector{1, 0}, // after dt=1
			wantVel: Vector{1, 0},
		},
		{
			name:    "acceleration from rest",
			body:    Body{Mass: 4, Position: Vector{9, 870}, Velocity: Vector{0, 0}},
			force:   Vector{4, -88},
			wantPos: Vector{9.5, 859},
			wantVel: Vector{1, -22},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.body.UpdateBodyKinematics(tc.force, 1)

			if !tc.body.Position.Equals(tc.wantPos) {
				t.Errorf("Kinematic Body Update failed (position): got %v, want %v", tc.body.Position, tc.wantPos)
			}
			if !tc.body.Velocity.Equals(tc.wantVel) {
				t.Errorf("Kinematic Body Update failed (velocity): got %v, want %v", tc.body.Velocity, tc.wantVel)
			}
		})
	}
}
