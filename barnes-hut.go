package main

import "fmt"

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
		fmt.Printf("The nodes in question are: %v, %v", n1.Origin, n2.Origin)

		fmt.Println(!n1.Origin.NearlyEquals(n2.Origin, epsilon))
		fmt.Println(n1.Width != n2.Width)
		fmt.Println(n1.Mass != n2.Mass)
		fmt.Printf("MAsses: n1: %v n2: %v", n1.Mass, n2.Mass)
		fmt.Println(n1.CenterOfMass.NearlyEquals(n2.CenterOfMass, epsilon))
		fmt.Print("I knew it would go wrong here")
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
	n := Node{
		Origin: Vector{0, 0},
		Width:  screenWidth,
	}

	for _, b := range bodies {
		n.Insert(b)
	}

	return n
}

func (n *Node) Insert(b Body) {
	var noBody = false
	// If node x does not contain a body, put the new body b here.
	if n.Body == nil {
		n.Body = &b
		noBody = true
		n.UpdateCenterOfMass(b)
	}

	// If node x is an internal node, update the center-of-mass and total mass of x.
	// Recursively insert the body b in the appropriate quadrant.
	if !n.IsLeaf() {
		n.UpdateCenterOfMass(b)
		for _, q := range n.Quadrants {
			if q.Contains(b.Position) {
				q.Insert(b)
				n.Body = nil
			}
		}
		return
	}

	// If node x is an external node, say containing a body named c, then there are two
	// bodies b and c in the same region. Subdivide the region further by creating four children.
	// Then, recursively insert both b and c into the appropriate quadrant(s).
	// Since b and c may still end up in the same quadrant, there may be several subdivisions during a single insertion.
	// Finally, update the center-of-mass and total mass of x.
	if !noBody {
		n.CreateQuadrants()
		c := n.Body
		n.Body = nil

		for _, q := range n.Quadrants {
			if q.Contains(b.Position) {
				q.Insert(b)
			}
			if q.Contains(c.Position) {
				q.Insert(*c)
			}
		}

		n.UpdateCenterOfMass(b)
		n.UpdateCenterOfMass(*c)
	}
}

// AI written helper method for printing quadtrees
func (n *Node) Print() {
	n.printHelper("", true)
}

func (n *Node) printHelper(prefix string, isLast bool) {
	if n == nil {
		return
	}

	connector := "├── "
	if isLast {
		connector = "└── "
	}

	bounds := fmt.Sprintf("[%.0f,%.0f to %.0f,%.0f]",
		n.Origin.X, n.Origin.Y,
		n.Origin.X+n.Width, n.Origin.Y+n.Width)

	if n.Body != nil {
		fmt.Printf("%s%s%s Body(mass=%.1f, pos=(%.1f,%.1f))\n",
			prefix, connector, bounds,
			n.Body.Mass, n.Body.Position.X, n.Body.Position.Y)
	} else if n.Mass > 0 {
		fmt.Printf("%s%s%s CoM=(%.1f,%.1f) mass=%.1f\n",
			prefix, connector, bounds,
			n.CenterOfMass.X, n.CenterOfMass.Y, n.Mass)
	} else {
		fmt.Printf("%s%s%s empty\n", prefix, connector, bounds)
	}

	childPrefix := prefix
	if isLast {
		childPrefix += "    "
	} else {
		childPrefix += "│   "
	}

	labels := []string{"NW", "NE", "SW", "SE"}
	lastIdx := -1
	for i := 3; i >= 0; i-- {
		if n.Quadrants[i] != nil {
			lastIdx = i
			break
		}
	}

	for i, child := range n.Quadrants {
		if child != nil {
			fmt.Printf("%s%s: ", childPrefix, labels[i])
			child.printHelper(childPrefix, i == lastIdx)
		}
	}
}
