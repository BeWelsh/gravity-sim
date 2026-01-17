package main

import "testing"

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
