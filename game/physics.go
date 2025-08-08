// attractor-fall/game/physics.go
package game

// Vector represents a 2D vector for position, velocity, etc.
type Vector struct {
	X, Y float64
}

// PhysicsComponent handles movement physics for an entity.
type PhysicsComponent struct {
	Position Vector
	Velocity Vector
	Gravity  float64
	OnGround bool
}

// NewPhysicsComponent creates a new physics handler.
func NewPhysicsComponent(x, y, gravity float64) *PhysicsComponent {
	return &PhysicsComponent{
		Position: Vector{X: x, Y: y},
		Velocity: Vector{X: 0, Y: 0},
		Gravity:  gravity,
		OnGround: false,
	}
}

// Update applies gravity and updates the position based on velocity.
func (p *PhysicsComponent) Update() {
	// Apply gravity
	p.Velocity.Y += p.Gravity

	// Update position
	p.Position.X += p.Velocity.X
	p.Position.Y += p.Velocity.Y

	// Simple ground collision for demonstration
	// In a real game, this would involve checking against level geometry.
	if p.Position.Y > 600 { // Assuming ground is at Y=600
		p.Position.Y = 600
		p.Velocity.Y = 0
		p.OnGround = true
	} else {
		p.OnGround = false
	}

	// Dampen horizontal velocity (friction)
	p.Velocity.X *= 0.90
}
