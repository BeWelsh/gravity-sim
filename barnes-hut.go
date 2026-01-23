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

func (n Node) IsInBounds(b Body) bool {
	return b.Position.X >= n.Origin.X && b.Position.X < n.Origin.X+n.Width &&
		b.Position.Y >= n.Origin.Y && b.Position.Y < n.Origin.Y+n.Width
}
