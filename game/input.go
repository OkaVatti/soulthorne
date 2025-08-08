// attractor-fall/game/input.go
package game

import "github.com/hajimehoshi/ebiten/v2"

// Input handles all user input.
type Input struct {
	MoveLeft  ebiten.Key
	MoveRight ebiten.Key
	Jump      ebiten.Key
	Crouch    ebiten.Key
	Dash      ebiten.Key
}

// NewInput creates a default input handler.
func NewInput() *Input {
	return &Input{
		MoveLeft:  ebiten.KeyA,
		MoveRight: ebiten.KeyD,
		Jump:      ebiten.KeySpace,
		Crouch:    ebiten.KeyS,
		Dash:      ebiten.KeyShiftLeft,
	}
}

// IsMoveLeftPressed checks if the left movement key is pressed.
func (i *Input) IsMoveLeftPressed() bool {
	return ebiten.IsKeyPressed(i.MoveLeft)
}

// IsMoveRightPressed checks if the right movement key is pressed.
func (i *Input) IsMoveRightPressed() bool {
	return ebiten.IsKeyPressed(i.MoveRight)
}

// IsJumpJustPressed checks if the jump key was just pressed.
func (i *Input) IsJumpJustPressed() bool {
	return ebiten.IsKeyPressed(i.Jump)
}

// IsCrouchPressed checks if the crouch key is pressed.
func (i *Input) IsCrouchPressed() bool {
	return ebiten.IsKeyPressed(i.Crouch)
}

// IsDashJustPressed checks if the dash key was just pressed.
func (i *Input) IsDashJustPressed() bool {
	// Using KeyShiftLeft directly, can be changed to i.Dash
	return ebiten.IsKeyPressed(ebiten.KeyShiftLeft)
}
