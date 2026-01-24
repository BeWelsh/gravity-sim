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

func TestVectorNealyEquals(t *testing.T) {
	result := v1.NearlyEquals(Vector{3.0000001, 4.0000001}, epsilon)

	if !result {
		t.Errorf("Nealy Equals failed (returned false): vectors %v, and %v are within %f", v1, Vector{3.01, 4.01}, epsilon)
	}

	result2 := v1.NearlyEquals(Vector{3.01, 4.01}, epsilon)

	if result2 {
		t.Errorf("Nealy Equals failed(returned true): vectors %v, and %v are not within %f", v1, Vector{3.01, 4.01}, epsilon)
	}
}

// BODIES TEST
var (
	b1 = Body{Mass: 10, Position: Vector{0, 0}, Velocity: Vector{0, 0}}
	b2 = Body{Mass: 5, Position: Vector{3, 4}, Velocity: Vector{0, 0}}
	b3 = Body{Mass: 3.3, Position: Vector{3, 4}, Velocity: Vector{1.2, 0}}

	equalsb1 = Body{Mass: 10, Position: Vector{0, 0}, Velocity: Vector{0, 0}}
)

func TestBodyEquals(t *testing.T) {
	if b1.Equals(b2) {
		t.Errorf("Body Equals() failed, Expected false, got true for bodies b1: %v, b2: %v", b1, b2)
	}

	if !b1.Equals(equalsb1) {
		t.Errorf("Body Equals() failed, Expected true, got true for bodies b1: %v, b2: %v", b1, equalsb1)
	}
}

func TestGravitationalForceCalc(t *testing.T) {
	result := b1.GravitationalForce(b2)

	if math.Round(result.X*100)/100 != 11.76*(G/9.8) || math.Round(result.Y*100)/100 != 15.68*(G/9.8) {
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

// SIMULATION TESTING
func TestSimLoopWithNetMomentum(t *testing.T) {
	// Sim setup
	bodies = []Body{b1, b2, b3}
	var forces = make([]Vector, len(bodies))

	// Initial net momentum
	p1 := totalMomentum(bodies)

	// run N steps
	for i := 0; i < 1000; i++ {
		updateForcesAndBodies(forces, bodies, 1)
		forces = make([]Vector, len(bodies))
	}

	// after simulation (should be same as initial)
	p2 := totalMomentum(bodies)

	if !p1.NearlyEquals(p2, 1e-9) {
		t.Errorf("Net Momentum check failed: initial= %v, final = %v", p1, p2)
	}
}

// QUADTREE TESTING
var (
	n1 = Node{
		Origin:       Vector{0, 0},
		Width:        400.0,
		Mass:         10.0,
		CenterOfMass: Vector{0, 0},
		Body:         &b1,
	}
	n2 = Node{
		Origin:       Vector{0, 0},
		Width:        800.0,
		Mass:         10.0,
		CenterOfMass: Vector{0, 0},
		Body:         &b1,
		Quadrants:    [4]*Node{nil, nil, nil, &n1},
	}

	n3 = Node{
		Origin:       Vector{0, 0},
		Width:        400.0,
		Mass:         10.0,
		CenterOfMass: Vector{1.1, 0},
		Body:         &b1,
	}
	n4 = Node{
		Origin:       Vector{0, 0},
		Width:        800.0,
		Mass:         10.0,
		CenterOfMass: Vector{0, 0},
		Body:         &b1,
		Quadrants:    [4]*Node{nil, nil, nil, &n3},
	}

	bugTestTree1 = &Node{
		Origin:       Vector{0, 0},
		Width:        100,
		Mass:         25,
		CenterOfMass: Vector{50, 50},
		Body:         nil,
		Quadrants: [4]*Node{
			{
				Origin:       Vector{50, 50},
				Width:        50,
				Mass:         10,
				CenterOfMass: Vector{60, 60},
				Body:         &Body{Mass: 10, Position: Vector{60, 60}},
				Quadrants:    [4]*Node{nil, nil, nil, nil},
			},
			{
				Origin:       Vector{0, 50},
				Width:        50,
				Mass:         15,
				CenterOfMass: Vector{25, 75},
				Body:         &Body{Mass: 15, Position: Vector{25, 75}},
				Quadrants:    [4]*Node{nil, nil, nil, nil},
			},
			nil,
			nil,
		},
	}

	bugTestTree3 = &Node{
		Origin:       Vector{0, 0},
		Width:        100,
		Mass:         25,
		CenterOfMass: Vector{50, 50},
		Body:         nil,
		Quadrants: [4]*Node{
			{
				Origin:       Vector{50, 50},
				Width:        50,
				Mass:         999, // different
				CenterOfMass: Vector{60, 60},
				Body:         &Body{Mass: 999, Position: Vector{60, 60}},
				Quadrants:    [4]*Node{nil, nil, nil, nil},
			},
			nil,
			nil,
			nil,
		},
	}
)

func TestIsLeaf(t *testing.T) {
	if !n1.IsLeaf() {
		t.Errorf("Leaf Check Failed: has no children but returned False")
	}

	if n2.IsLeaf() {
		t.Errorf("Leaf Check Failed: has children but returned True")
	}
}

func TestContains(t *testing.T) {
	p1 := Vector{0, 0}
	p2 := Vector{800, 799}
	p3 := Vector{399, 400}
	p4 := Vector{399, 399}
	// Bottom bounds inclusive
	if !n2.Contains(p1) {
		t.Errorf("Contains Check Failed: Position %v within bounds [Origin: %v, Width: %f]", p1, n1.Origin, n1.Width)
	}

	// Upper bounds exclusive
	if n2.Contains(p2) {
		t.Errorf("Contains Check Failed: Position %v not within bounds [Origin: %v, Width: %f]", p2, n1.Origin, n1.Width)
	}
	if n1.Contains(p3) {
		t.Errorf("Contains Check Failed: Position %v not within bounds [Origin: %v, Width: %f]", p3, n1.Origin, n1.Width)
	}

	if !n1.Contains(p4) {
		t.Errorf("Contains Check Failed: Position %v within bounds [Origin: %v, Width: %f]", p4, n1.Origin, n1.Width)
	}
}

func TestUpdateCenterOfMass(t *testing.T) {
	n2.UpdateCenterOfMass(b2)
	if !n2.CenterOfMass.NearlyEquals(Vector{1, 4.0 / 3.0}, epsilon) {
		t.Errorf("Center of mass update failed: Expected {1, 1.333...}, Got %v", n2.CenterOfMass)
	}

	n2.UpdateCenterOfMass(b3)
	if !n2.CenterOfMass.NearlyEquals(Vector{1.36, 1.81}, .01) {
		t.Errorf("Center of mass update failed: Expected {1.36, 1.81}, Got %v", n2.CenterOfMass)
	}
}

func TestCreateQuadrants(t *testing.T) {
	n1.CreateQuadrants()

	if !n1.Quadrants[0].Origin.NearlyEquals(Vector{0, 200}, 0.0001) {
		t.Errorf("Origin of NW quadrant incorrect: Expected {0, 200}, Got: %v", n1.Quadrants[0].Origin)
	}
	if !n1.Quadrants[1].Origin.NearlyEquals(Vector{200, 200}, 0.0001) {
		t.Errorf("Origin of NE quadrant incorrect: Expected {200, 200}, Got: %v", n1.Quadrants[1].Origin)
	}
	if !n1.Quadrants[2].Origin.NearlyEquals(Vector{0, 0}, 0.0001) {
		t.Errorf("Origin of SW quadrant incorrect: Expected {0, 0}, Got: %v", n1.Quadrants[2].Origin)
	}
	if !n1.Quadrants[3].Origin.NearlyEquals(Vector{200, 0}, 0.0001) {
		t.Errorf("Origin of SE quadrant incorrect: Expected {200, 0}, Got: %v", n1.Quadrants[3].Origin)
	}

	// Check if new width is assigned (old width/2)
	if n1.Quadrants[0].Width != 200.0 {
		t.Errorf("Width of NW quadrant incorrect: Expected 200.0, Got: %f", n1.Quadrants[0].Width)
	}
}

func TestTreeEquals(t *testing.T) {
	if !n2.Equals(&n2) {
		t.Errorf("Comparison of two identical QuadTrees failed (returned false): Node1: %v, Node2: %v", n2, n2)
	}

	if n2.Equals(&n1) {
		t.Errorf("Comparison of two different QuadTrees failed (returned true): Node1: %v, Node2: %v", n2, n1)
	}

	if n2.Equals(&n4) {
		t.Errorf("Comparison of two different QuadTrees failed (returned true): Node1: %v, Node2: %v", n2, n4)
	}

	if bugTestTree1.Equals(bugTestTree3) {
		t.Errorf("Comparison of two identical QuadTrees failed (bodies = nil): Node1: %v, Node2: %v", bugTestTree1, bugTestTree3)
	}
}

// BARNES-HUT QUADTREE
var barnesBodies = []Body{
	{Mass: 10, Position: Vector{145, 655}},
	{Mass: 15, Position: Vector{105, 710}},
	{Mass: 20, Position: Vector{595, 615}},
	{Mass: 25, Position: Vector{655, 545}},
	{Mass: 18, Position: Vector{625, 635}},
	{Mass: 30, Position: Vector{295, 185}},
	{Mass: 12, Position: Vector{315, 165}},
}

var barnesTree = &Node{
	Origin:       Vector{0, 0},
	Width:        800,
	Mass:         130,
	CenterOfMass: Vector{424.4615385, 477.5769231},
	Body:         nil,
	Quadrants: [4]*Node{
		{
			Origin:       Vector{0, 400},
			Width:        400,
			Mass:         25,
			CenterOfMass: Vector{121, 688},
			Body:         nil,
			Quadrants: [4]*Node{
				{
					Origin:       Vector{0, 600},
					Width:        200,
					Mass:         25,
					CenterOfMass: Vector{121, 688},
					Body:         nil,
					Quadrants: [4]*Node{
						{Origin: Vector{0, 700}, Width: 100},
						{
							Origin:       Vector{100, 700},
							Width:        100,
							Mass:         15,
							CenterOfMass: Vector{105, 710},
							Body:         &Body{Mass: 15, Position: Vector{105, 710}},
							Quadrants:    [4]*Node{nil, nil, nil, nil},
						},
						{Origin: Vector{0, 600}, Width: 100},
						{
							Origin:       Vector{100, 600},
							Width:        100,
							Mass:         10,
							CenterOfMass: Vector{145, 655},
							Body:         &Body{Mass: 10, Position: Vector{145, 655}},
							Quadrants:    [4]*Node{nil, nil, nil, nil},
						},
					},
				},
				{Origin: Vector{200, 600}, Width: 200},
				{Origin: Vector{0, 400}, Width: 200},
				{Origin: Vector{200, 400}, Width: 200},
			},
		},
		{
			Origin:       Vector{400, 400},
			Width:        400,
			Mass:         63,
			CenterOfMass: Vector{627.3809524, 592.9365079},
			Body:         nil,
			Quadrants: [4]*Node{
				{
					Origin:       Vector{400, 600},
					Width:        200,
					Mass:         20,
					CenterOfMass: Vector{595, 615},
					Body:         &Body{Mass: 20, Position: Vector{595, 615}},
					Quadrants:    [4]*Node{nil, nil, nil, nil},
				},
				{
					Origin:       Vector{600, 600},
					Width:        200,
					Mass:         18,
					CenterOfMass: Vector{625, 635},
					Body:         &Body{Mass: 18, Position: Vector{625, 635}},
					Quadrants:    [4]*Node{nil, nil, nil, nil},
				},
				{Origin: Vector{400, 400}, Width: 200},
				{
					Origin:       Vector{600, 400},
					Width:        200,
					Mass:         25,
					CenterOfMass: Vector{655, 545},
					Body:         &Body{Mass: 25, Position: Vector{655, 545}},
					Quadrants:    [4]*Node{nil, nil, nil, nil},
				},
			},
		},
		{
			Origin:       Vector{0, 0},
			Width:        400,
			Mass:         42,
			CenterOfMass: Vector{300.7142857, 179.2857143},
			Body:         nil,
			Quadrants: [4]*Node{
				{Origin: Vector{0, 200}, Width: 200},
				{Origin: Vector{200, 200}, Width: 200},
				{Origin: Vector{0, 0}, Width: 200},
				{
					Origin:       Vector{200, 0},
					Width:        200,
					Mass:         42,
					CenterOfMass: Vector{300.7142857, 179.2857143},
					Body:         nil,
					Quadrants: [4]*Node{
						{
							Origin:       Vector{200, 100},
							Width:        100,
							Mass:         30,
							CenterOfMass: Vector{295, 185},
							Body:         &Body{Mass: 30, Position: Vector{295, 185}},
							Quadrants:    [4]*Node{nil, nil, nil, nil},
						},
						{
							Origin:       Vector{300, 100},
							Width:        100,
							Mass:         12,
							CenterOfMass: Vector{315, 165},
							Body:         &Body{Mass: 12, Position: Vector{315, 165}},
							Quadrants:    [4]*Node{nil, nil, nil, nil},
						},
						{Origin: Vector{200, 0}, Width: 100},
						{Origin: Vector{300, 0}, Width: 100},
					},
				},
			},
		},
		{Origin: Vector{400, 0}, Width: 400},
	},
}

var n Node = Construct(barnesBodies)

func TestConstruct(t *testing.T) {
	if !n.Equals(barnesTree) {
		t.Error("Constructing a Quadtree with Barnes-Hut failed")
	}
}

func TestBarnesHutForce(t *testing.T) {
	b := barnesBodies[0]
	force := Vector{}
	for i := 0; i < len(barnesBodies)-2; i++ {
		force = force.Add(b.GravitationalForce(barnesBodies[i]))
	}

	force = force.Add(b.GravitationalForce(Body{Mass: 42, Position: Vector{300.7142857, 179.2857143}}))

	var f = n.BarnesHut(b)
	if !force.NearlyEquals(f, epsilon) {
		t.Errorf("Gravitational Force (Barnes-Hut) failed: got %v, want %v", f, force)
	}
}
