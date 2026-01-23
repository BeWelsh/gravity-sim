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

func (n Node) Contains(p Vector) bool {
	return p.X >= n.Origin.X && p.X < n.Origin.X+n.Width &&
		p.Y >= n.Origin.Y && p.Y < n.Origin.Y+n.Width
}

func (n *Node) UpdateCenterOfMass(b Body) {
	// m = m1 + m2
	newMass := n.Mass + b.Mass

	// x = (x1*m1 + x2*m2) / m
	// y = (y1*m1 + y2*m2) / m
	n.CenterOfMass = Vector{
		(b.Position.X*b.Mass + n.CenterOfMass.X*n.Mass) / newMass,
		(b.Position.Y*b.Mass + n.CenterOfMass.Y*n.Mass) / newMass,
	}

	n.Mass = newMass
}
