// attractor-fall/game/chaos.go
package game

// LorenzParams defines the constants for the Lorenz system.
type LorenzParams struct {
	Sigma, Rho, Beta float64
}

// Point2D represents a 2D coordinate.
type Point2D struct {
	X, Y float64
}

// GenerateLorenzPath generates a series of 2D points based on the Lorenz attractor.
// It simulates the system for 'steps' and projects the 3D result onto a 2D plane.
func GenerateLorenzPath(startX, startY, startZ float64, params LorenzParams, dt float64, steps int) []Point2D {
	path := make([]Point2D, steps)
	x, y, z := startX, startY, startZ

	for i := 0; i < steps; i++ {
		// Lorenz attractor differential equations
		dx := params.Sigma * (y - x)
		dy := x*(params.Rho-z) - y
		dz := x*y - params.Beta*z

		// Update coordinates
		x += dx * dt
		y += dy * dt
		z += dz * dt

		// Project 3D coordinates to 2D screen space (Orthographic projection)
		// We can scale and offset these values to fit the screen or a specific spell area.
		// Here, we're using the X and Y coordinates for our 2D plane.
		path[i] = Point2D{X: x, Y: y}
	}
	return path
}

// Example usage to create a "standard" Lorenz spell shape
func StandardLorenzSpellShape() []Point2D {
	params := LorenzParams{
		Sigma: 10.0,
		Rho:   28.0,
		Beta:  8.0 / 3.0,
	}
	// dt is the time step, smaller is more accurate but computationally more expensive.
	dt := 0.01
	steps := 200 // The number of points in the spell's path
	return GenerateLorenzPath(0.1, 0, 0, params, dt, steps)
}
