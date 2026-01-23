package main

type Node struct {
	Origin       Vector // The Bottom left corner
	Width        float64
	Mass         float64
	CenterOfMass Vector // Center of mass
	Body         *Body
	Quadrants    [4]*Node
}

func (n Node) IsLeaf() bool {
	return n.Quadrants == [4]*Node{} // checks if the Quadrants is an empty list (all quadrants nil)
}

func (n Node) IsInBounds(p Vector) bool {
	return p.X >= n.Origin.X && p.X < n.Origin.X+n.Width &&
		p.Y >= n.Origin.Y && p.Y < n.Origin.Y+n.Width
}
