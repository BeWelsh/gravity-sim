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

func (n *Node) CreateQuadrants() {
	newWidth := n.Width / 2
	n.Quadrants = [4]*Node{
		{Vector{n.Origin.X + newWidth, n.Origin.Y + newWidth}, newWidth, 0.0, Vector{}, nil, [4]*Node{}}, // NE
		{Vector{n.Origin.X, n.Origin.Y + newWidth}, newWidth, 0.0, Vector{}, nil, [4]*Node{}},            // NW
		{Vector{n.Origin.X + newWidth, n.Origin.Y}, newWidth, 0.0, Vector{}, nil, [4]*Node{}},            // SE
		{n.Origin, newWidth, 0.0, Vector{}, nil, [4]*Node{}},                                             // SW

	}
}

// // To construct the Barnes-Hut tree, insert the bodies one after another.
// func (n *Node) Construct(bodies []Body) {
// 	for _, b := range bodies {
// 		n.Insert(b)
// 	}
// }

// func (n *Node) Insert(b Body) {
// 	// If node x does not contain a body, put the new body b here.
// 	if n.Body == nil {
// 		b = *n.Body
// 		return
// 	}

// 	// If node x is an internal node, update the center-of-mass and total mass of x.
// 	// Recursively insert the body b in the appropriate quadrant.
// 	if !n.IsLeaf() {
// 		n.UpdateCenterOfMass(b)
// 		for _, q := range n.Quadrants {
// 			if q.Contains(b.Position) {
// 				q.Insert(b)
// 			}
// 		}
// 		return
// 	}

// 	// If node x is an external node, say containing a body named c, then there are two
// 	// bodies b and c in the same region. Subdivide the region further by creating four children.
// 	// Then, recursively insert both b and c into the appropriate quadrant(s).
// 	// Since b and c may still end up in the same quadrant, there may be several subdivisions during a single insertion.
// 	// Finally, update the center-of-mass and total mass of x.
// }
