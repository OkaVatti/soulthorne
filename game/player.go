// attractor-fall/game/player.go
package game

import (
	"image/color"
	_ "image/png" // import for side effects
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

// PlayerStats holds the core stats for the player.
type PlayerStats struct {
	Health, MaxHealth   float64
	Mana, MaxMana       float64
	Stamina, MaxStamina float64
}

// Player represents the player character.
type Player struct {
	Physics       *PhysicsComponent
	Stats         PlayerStats
	Input         *Input
	Image         *ebiten.Image
	Width, Height int

	// Movement State
	isCrouching   bool
	canDoubleJump bool
	isDashing     bool
	dashTimer     int
	dashCooldown  int
	dashDirection int // -1 for left, 1 for right
}

// NewPlayer creates a new player object.
func NewPlayer(input *Input) (*Player, error) {
	img, _, err := ebitenutil.NewImageFromFile("assets/images/placeholder_player.png")
	if err != nil {
		log.Printf("Failed to load player image, using fallback: %v", err)
		img = ebiten.NewImage(32, 64)
		img.Fill(color.White)
	}
	w, h := img.Size()

	return &Player{
		Physics: NewPhysicsComponent(100, 500, 0.5),
		Input:   input,
		Stats: PlayerStats{
			Health: 100, MaxHealth: 100,
			Mana: 50, MaxMana: 50,
			Stamina: 80, MaxStamina: 80,
		},
		Image:         img,
		Width:         w,
		Height:        h,
		canDoubleJump: true,
	}, nil
}

// Update handles player logic each frame.
func (p *Player) Update() {
	// Regenerate stamina
	if p.Stats.Stamina < p.Stats.MaxStamina {
		p.Stats.Stamina += 0.25
	}

	p.handleMovement()
	p.Physics.Update()
}

func (p *Player) handleMovement() {
	// Reset state if on ground
	if p.Physics.OnGround {
		p.canDoubleJump = true
		if p.dashCooldown > 0 {
			p.dashCooldown--
		}
	}

	// Dashing logic
	if p.isDashing {
		p.dashTimer--
		if p.dashTimer <= 0 {
			p.isDashing = false
			p.Physics.Velocity.X = float64(p.dashDirection) * 3 // carry some momentum
			p.Physics.Velocity.Y = 0
		} else {
			p.Physics.Velocity.X = float64(p.dashDirection) * 20.0 // Dash speed
			p.Physics.Velocity.Y = 0                               // Air dash is horizontal
		}
		// Skip other movement while dashing
		return
	}

	// Horizontal Movement
	moveSpeed := 3.0
	if p.Input.IsMoveLeftPressed() {
		p.Physics.Velocity.X = -moveSpeed
	} else if p.Input.IsMoveRightPressed() {
		p.Physics.Velocity.X = moveSpeed
	}

	// Jumping
	if p.Input.IsJumpJustPressed() {
		if p.Physics.OnGround {
			p.Physics.Velocity.Y = -12 // Initial jump velocity
			p.Physics.OnGround = false
		} else if p.canDoubleJump {
			p.Physics.Velocity.Y = -10 // Double jump velocity
			p.canDoubleJump = false
		}
	}

	// Dashing
	if p.Input.IsDashJustPressed() && p.Stats.Stamina >= 25 && p.dashCooldown == 0 {
		p.Stats.Stamina -= 25
		p.isDashing = true
		p.dashTimer = 8     // Dash duration in frames
		p.dashCooldown = 30 // Cooldown before next dash
		if p.Input.IsMoveLeftPressed() {
			p.dashDirection = -1
		} else if p.Input.IsMoveRightPressed() {
			p.dashDirection = 1
		} else {
			// Default to facing direction (not implemented yet, default to right)
			p.dashDirection = 1
		}
	}

	// Crouching (visual state only for now)
	p.isCrouching = p.Input.IsCrouchPressed() && p.Physics.OnGround
}

// Draw renders the player to the screen.
func (p *Player) Draw(screen *ebiten.Image) {
	op := &ebiten.DrawImageOptions{}

	// Adjust height when crouching
	if p.isCrouching {
		op.GeoM.Scale(1, 0.5)
		op.GeoM.Translate(0, float64(p.Height)/2)
	}

	op.GeoM.Translate(p.Physics.Position.X, p.Physics.Position.Y)
	screen.DrawImage(p.Image, op)
}
