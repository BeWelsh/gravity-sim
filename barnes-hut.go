package main

type Node struct {
	Origin       Vector // The Bottom left corner
	Width        float64
	Mass         float64
	CenterOfMass Vector // Center of mass
	Body         *Body
	Quadrants    [4]*Node
}

// func(n Node) IsLeaf() bool {
//
// }

// func (n Node) IsInBounds(b Body) bool {

// }
