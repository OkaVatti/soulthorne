// attractor-fall/game/game.go
package game

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Game holds all game state.
type Game struct {
	player        *Player
	input         *Input
	screenWidth   int
	screenHeight  int
	lorenzPath    []Point2D // To store the path for a sample spell
	showSpellPath bool
}

// NewGame is the constructor for the Game object.
func NewGame(screenWidth, screenHeight int) (*Game, error) {
	input := NewInput()
	player, err := NewPlayer(input)
	if err != nil {
		return nil, err
	}

	g := &Game{
		player:       player,
		input:        input,
		screenWidth:  screenWidth,
		screenHeight: screenHeight,
	}

	// Pre-generate a Lorenz path for demonstration
	g.lorenzPath = StandardLorenzSpellShape()

	return g, nil
}

// Update is called every frame (60 times per second).
func (g *Game) Update() error {
	g.player.Update()

	// Toggle spell path visibility for demonstration
	if ebiten.IsKeyPressed(ebiten.KeyC) {
		g.showSpellPath = true
	} else {
		g.showSpellPath = false
	}
	return nil
}

// Draw is called every frame to render the game screen.
func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{R: 25, G: 20, B: 30, A: 255}) // Dark Gothic background

	// Draw the player
	g.player.Draw(screen)

	// Draw a placeholder ground
	vector.DrawFilledRect(screen, 0, 664, float32(g.screenWidth), float32(g.screenHeight-664), color.RGBA{50, 45, 60, 255}, false)

	// Draw the UI
	g.drawUI(screen)

	// Draw the chaotic spell path when key is held
	if g.showSpellPath {
		g.drawChaosSpell(screen)
	}
}

// Layout returns the logical screen size.
func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return g.screenWidth, g.screenHeight
}

// drawUI renders player stats and other info.
func (g *Game) drawUI(screen *ebiten.Image) {
	// Health bar
	ebitenutil.DebugPrintAt(screen, "HP", 10, 10)
	vector.DrawFilledRect(screen, 40, 10, float32(g.player.Stats.Health*2), 20, color.RGBA{200, 30, 30, 255}, false)
	vector.StrokeRect(screen, 40, 10, float32(g.player.Stats.MaxHealth*2), 20, 1, color.White, false)

	// Mana bar
	ebitenutil.DebugPrintAt(screen, "MP", 10, 35)
	vector.DrawFilledRect(screen, 40, 35, float32(g.player.Stats.Mana*2), 20, color.RGBA{30, 100, 200, 255}, false)
	vector.StrokeRect(screen, 40, 35, float32(g.player.Stats.MaxMana*2), 20, 1, color.White, false)

	// Stamina bar
	ebitenutil.DebugPrintAt(screen, "SP", 10, 60)
	vector.DrawFilledRect(screen, 40, 60, float32(g.player.Stats.Stamina*1.5), 20, color.RGBA{30, 200, 100, 255}, false)
	vector.StrokeRect(screen, 40, 60, float32(g.player.Stats.MaxStamina*1.5), 20, 1, color.White, false)

	// Instructions
	msg := "Controls: A/D (Move), Space (Jump/Double Jump), LShift (Dash), S (Crouch)\nHold 'C' to visualize a Lorenz Attractor spell path"
	ebitenutil.DebugPrintAt(screen, msg, 10, g.screenHeight-40)
}

// drawChaosSpell visualizes the path of a chaos-based spell.
func (g *Game) drawChaosSpell(screen *ebiten.Image) {
	if len(g.lorenzPath) < 2 {
		return
	}

	// Spell origin point relative to player
	originX := g.player.Physics.Position.X + float64(g.player.Width)/2
	originY := g.player.Physics.Position.Y + float64(g.player.Height)/2

	scale := 4.0 // Scale the visual size of the attractor

	for i := 0; i < len(g.lorenzPath)-1; i++ {
		p1 := g.lorenzPath[i]
		p2 := g.lorenzPath[i+1]

		// Draw a line segment for the path
		x1 := float32(originX + p1.X*scale)
		y1 := float32(originY + p1.Y*scale)
		x2 := float32(originX + p2.X*scale)
		y2 := float32(originY + p2.Y*scale)

		// The color can change based on the spell's element
		spellColor := color.RGBA{255, 0, 150, 255} // A chaotic magenta
		vector.StrokeLine(screen, x1, y1, x2, y2, 2.0, spellColor, true)
	}
}
