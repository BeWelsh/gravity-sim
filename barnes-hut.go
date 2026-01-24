package main

import (
	"math"
)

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

func (n1 *Node) Equals(n2 *Node) bool {
	// Check if in nil child
	if n1 == nil && n2 == nil {
		return true
	}
	if n1 == nil || n2 == nil {
		return false
	}

	if !n1.Origin.NearlyEquals(n2.Origin, epsilon) ||
		n1.Width != n2.Width ||
		n1.Mass != n2.Mass ||
		!n1.CenterOfMass.NearlyEquals(n2.CenterOfMass, epsilon) {
		return false
	}

	if n1.Body == nil && n2.Body == nil {
		// if both bodies are nil, don't return true, but skip body equals() check
	} else if n1.Body == nil || n2.Body == nil {
		return false
	} else if !n1.Body.Equals(*n2.Body) {
		return false
	}

	if n1.IsLeaf() && n2.IsLeaf() {
		return true
	} else if !n1.IsLeaf() && !n2.IsLeaf() {
		// Loop through children, recursively checking equality
		for i := range n1.Quadrants {
			if !n1.Quadrants[i].Equals(n2.Quadrants[i]) {
				return false
			}
		}
		return true
	}

	return false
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
		{Origin: Vector{n.Origin.X, n.Origin.Y + newWidth}, Width: newWidth},            // NW
		{Origin: Vector{n.Origin.X + newWidth, n.Origin.Y + newWidth}, Width: newWidth}, // NE
		{Origin: n.Origin, Width: newWidth},                                             // SW
		{Origin: Vector{n.Origin.X + newWidth, n.Origin.Y}, Width: newWidth},            // SE
	}
}

// To construct the Barnes-Hut tree, insert the bodies one after another.
func Construct(bodies []Body) Node {
	var bottomLeft = 32000.0
	var topRight = -32000.0

	for _, b := range bodies {
		bottomLeft = min(b.Position.X, b.Position.Y, bottomLeft)
		topRight = max(b.Position.X, b.Position.Y, topRight)
	}

	// Ensure it doesnt go outside bounds (-32000, -32000), (32000, 32000)
	bottomLeft = max(bottomLeft, -32000)
	topRight = min(topRight, 32000)

	width := topRight - bottomLeft
	width = math.Max(width, 800)   // minimum bound
	width = math.Min(width, 64000) // maximum bound

	// Center the origin
	center := (bottomLeft + topRight) / 2
	origin := Vector{center - width/2, center - width/2}

	n := Node{
		Origin: origin,
		Width:  width,
	}

	for _, b := range bodies {
		n.Insert(b)
	}

	return n
}

func (n *Node) Insert(b Body) {
	// If node x is an internal node, update the center-of-mass and total mass of x.
	// Recursively insert the body b in the appropriate quadrant.
	if !n.IsLeaf() {
		n.UpdateCenterOfMass(b)
		for _, q := range n.Quadrants {
			if q.Contains(b.Position) {
				q.Insert(b)
			}
		}
		return
	}

	// If node x does not contain a body, put the new body b here.
	if n.Body == nil {
		n.Body = &b
		n.UpdateCenterOfMass(b)
		return
	}

	// If node x is an external node, say containing a body named c, then there are two
	// bodies b and c in the same region. Subdivide the region further by creating four children.
	// Then, recursively insert both b and c into the appropriate quadrant(s).
	// Since b and c may still end up in the same quadrant, there may be several subdivisions during a single insertion.
	// Finally, update the center-of-mass and total mass of x.
	c := n.Body
	n.UpdateCenterOfMass(b)
	// if the bodies are in the same place (or the quadrant is too small), simply combine them
	if n.Width < minWidth || b.Position == c.Position {
		c.Mass += b.Mass
		c.Position = n.CenterOfMass
		return
	}
	n.CreateQuadrants()
	n.Body = nil

	for _, q := range n.Quadrants {
		if q.Contains(b.Position) {
			q.Insert(b)
		}
		if q.Contains(c.Position) {
			q.Insert(*c)
		}
	}
}

// If the current node is an external node (and it is not body b), calculate the force exerted by the current node on b,
// and add this amount to b’s net force.
//
//  Otherwise, calculate the ratio s/d. If s/d < θ, treat this internal node as a single body,
// and calculate the force it exerts on body b, and add this amount to b’s net force.

// Otherwise, run the procedure recursively on each of the current node’s children.
func (n Node) BarnesHut(b Body) Vector {
	if n.Body != nil && (n.Body.Equals(b) || n.CenterOfMass.Equals(b.Position)) {
		return Vector{}
	}

	if n.IsLeaf() {
		if n.Body == nil {
			return Vector{}
		}
		return b.GravitationalForce(*n.Body)
	}

	dist := n.CenterOfMass.Subtract(b.Position).Magnitude()

	if n.Width/dist < theta {
		return b.GravitationalForce(Body{Mass: n.Mass, Position: n.CenterOfMass})
	} else {
		f := Vector{}
		for _, c := range n.Quadrants {
			if c != nil {
				f = f.Add(c.BarnesHut(b))
			}
		}
		return f
	}
}
